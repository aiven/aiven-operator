// Copyright (c) 2024 Aiven, Helsinki, Finland. https://aiven.io/

package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	avngen "github.com/aiven/go-client-codegen"
	"github.com/aiven/go-client-codegen/handler/service"
	"github.com/avast/retry-go"
	"github.com/go-logr/logr"
	"github.com/samber/lo"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	"github.com/aiven/aiven-operator/api/v1alpha1"
	kafkauserconfig "github.com/aiven/aiven-operator/api/v1alpha1/userconfig/service/kafka"
)

// serviceUserMaxConcurrentReconciles keeps the queue draining faster than the poll interval refills it.
// With a single worker the standing population alone saturates it at a few hundred users.
const serviceUserMaxConcurrentReconciles = 10

// defaultBuiltInUser is created by Aiven with the service and cannot be deleted.
const defaultBuiltInUser = "avnadmin"

// isBuiltInUser reports whether username is the built-in service user.
func isBuiltInUser(username string) bool {
	return username == defaultBuiltInUser
}

func newServiceUserReconciler(c Controller) reconcilerType {
	return newManagedReconciler(
		c,
		func(c Controller, avnGen avngen.Client) AivenController[*v1alpha1.ServiceUser] {
			return &ServiceUserController{
				Client: c.Client,
				avnGen: avnGen,
				rec:    c.Recorder,
			}
		},
		&controller.Options{MaxConcurrentReconciles: serviceUserMaxConcurrentReconciles},
	)
}

//+kubebuilder:rbac:groups=aiven.io,resources=serviceusers,verbs=update;get;list;watch;create;delete
//+kubebuilder:rbac:groups=aiven.io,resources=serviceusers/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=aiven.io,resources=serviceusers/finalizers,verbs=get;create;update

// ServiceUserController reconciles a ServiceUser object
type ServiceUserController struct {
	client.Client
	avnGen avngen.Client
	rec    record.EventRecorder
}

const (
	eventSkippedDeletionAtAiven = "SkippedDeletionAtAiven"
	eventAuthenticationReset    = "AuthenticationReset"
)

// API lag retry knobs for fetchUser, variables so tests can shorten the delays.
var (
	emptyPasswordExtraRetries uint = 2
	emptyPasswordRetryDelay        = 5 * time.Second
	notFoundRetryAttempts     uint = 5
	notFoundRetryDelay             = 1 * time.Second
)

// passwordWaitEscalation is how long after Aiven last stored a password an unreadable one
// stops being treated as API lag and becomes a condition polled at the poll interval.
const passwordWaitEscalation = 5 * time.Minute

const msgPasswordNotReadable = "service user password is not readable from the API; " +
	"set spec.connInfoSecretSource to assign one if it never becomes readable"

// fetchOptions selects which API lag windows fetchUser waits out.
type fetchOptions struct {
	// retryNotFound: the user was just written and may briefly 404.
	retryNotFound bool
	// retryEmptyPassword: the password was just set or never published and may briefly be empty.
	retryEmptyPassword bool
}

func (r *ServiceUserController) Observe(ctx context.Context, user *v1alpha1.ServiceUser) (Observation, error) {
	u, details, err := r.fetchUser(ctx, user, fetchOptions{retryNotFound: hasIsRunningAnnotation(user)})
	if err != nil {
		// ServiceUser 404 means "user doesn't exist yet" and should trigger Create.
		// But service/project 404 is wrapped as errPreconditionNotMet in getServiceIfOperational
		// and must be treated as a soft precondition failure.
		if isNotFound(err) && !errors.Is(err, errPreconditionNotMet) {
			return Observation{ResourceExists: false}, nil
		}
		return Observation{}, err
	}

	user.Status.Type = u.Type

	// Not applied yet, or a source password to push back: nothing live to publish.
	if !hasIsRunningAnnotation(user) || (u.Password == "" && user.Spec.ConnInfoSecretSource != nil) {
		return Observation{ResourceExists: true, ResourceUpToDate: false}, nil
	}

	inSync := IsReadyToUse(user) &&
		accessControlMatches(user.Spec.AccessControl, u.AccessControl) &&
		(user.Spec.Authentication == "" || u.Authentication == "" || user.Spec.Authentication == u.Authentication)
	// An unreadable password is unknown, not live.
	if !inSync && u.Password == "" {
		return Observation{ResourceExists: true, ResourceUpToDate: false}, nil
	}

	return Observation{
		ResourceExists:   true,
		ResourceUpToDate: inSync,
		SecretDetails:    details,
	}, nil
}

func (r *ServiceUserController) Create(ctx context.Context, user *v1alpha1.ServiceUser) (CreateResult, error) {
	password, err := GetPasswordFromSecret(ctx, r.Client, user)
	if err != nil {
		return CreateResult{}, err
	}

	_, err = r.avnGen.ServiceUserCreate(
		ctx,
		user.Spec.Project,
		user.Spec.ServiceName,
		&service.ServiceUserCreateIn{
			Username:       user.GetUsername(),
			AccessControl:  buildServiceUserAccessControlIn(user.Spec.AccessControl),
			Authentication: user.Spec.Authentication,
		},
	)
	switch {
	case isAlreadyExists(err):
		// The next reconcile adopts the user through Observe and Update, which apply the spec before publishing.
		return CreateResult{}, fmt.Errorf("%w: service user %q already exists at Aiven, adopting it", errPreconditionNotMet, user.GetUsername())
	case err != nil:
		return CreateResult{}, fmt.Errorf("creating service user: %w", err)
	}

	if _, err := r.setAivenPasswordIfProvided(ctx, user, password, user.Spec.Authentication); err != nil {
		return CreateResult{}, err
	}

	// Retry to absorb the potential API lag.
	u, details, err := r.fetchUser(ctx, user, fetchOptions{retryNotFound: true, retryEmptyPassword: !user.NoSecret()})
	if err != nil {
		return CreateResult{}, fmt.Errorf("building connection details: %w", err)
	}

	user.Status.Type = u.Type
	markInstanceRunning(user)

	return CreateResult{SecretDetails: details}, nil
}

func (r *ServiceUserController) Update(ctx context.Context, user *v1alpha1.ServiceUser) (UpdateResult, error) {
	password, err := GetPasswordFromSecret(ctx, r.Client, user)
	if err != nil {
		return UpdateResult{}, err
	}

	if err := r.setAccessControlIfProvided(ctx, user); err != nil {
		return UpdateResult{}, err
	}

	authentication := user.Spec.Authentication
	if authentication != "" {
		u, err := r.avnGen.ServiceUserGet(ctx, user.Spec.Project, user.Spec.ServiceName, user.GetUsername(), service.ServiceUserGetIncludeSecrets(true))
		if err != nil {
			return UpdateResult{}, fmt.Errorf("getting service user before updating authentication: %w", err)
		}
		if u.Authentication == "" {
			authentication = ""
		} else if u.Authentication != authentication {
			if password == "" {
				// Authentication changes require a credentials reset. Keep the current password.
				password = u.Password
				if password == "" {
					return UpdateResult{}, errors.New("cannot change service user authentication without a known password: set spec.connInfoSecretSource")
				}
			}
			r.rec.Eventf(user, corev1.EventTypeNormal, eventAuthenticationReset,
				"resetting credentials of user %q to change authentication from %q to %q",
				user.GetUsername(), u.Authentication, authentication)
		}
	}
	wrotePassword, err := r.setAivenPasswordIfProvided(ctx, user, password, authentication)
	if err != nil {
		return UpdateResult{}, err
	}

	// Retry empty-password only when a password was actually updated during this cycle.
	u, details, err := r.fetchUser(ctx, user, fetchOptions{retryNotFound: true, retryEmptyPassword: wrotePassword})
	if err != nil {
		return UpdateResult{}, fmt.Errorf("building connection details: %w", err)
	}

	// A never-published user must not become Running with an empty secret. The requeue does the
	// waiting; past passwordWaitEscalation the wait is assumed to need a human and is polled slowly.
	if !user.NoSecret() && !hasIsRunningAnnotation(user) && u.Password == "" {
		// Aiven sets password_updated_time on row insert and on every stored password.
		since := user.CreationTimestamp.Time
		if u.PasswordUpdatedTime != nil {
			since = *u.PasswordUpdatedTime
		}
		kind := errPreconditionNotMet
		if time.Since(since) > passwordWaitEscalation {
			kind = errPreconditionExternal
		}
		return UpdateResult{}, fmt.Errorf("%w: %s", kind, msgPasswordNotReadable)
	}

	markInstanceRunning(user)

	return UpdateResult{SecretDetails: details}, nil
}

func (r *ServiceUserController) Delete(ctx context.Context, user *v1alpha1.ServiceUser) error {
	// skip deletion for built-in users that cannot be deleted
	if isBuiltInUser(user.GetUsername()) {
		// built-in users like avnadmin cannot be deleted, this is expected behavior
		return nil
	}

	// Kubernetes doesn't enforce uniqueness of the username.
	// If user by mistake has another resource that manages the same Aiven user.
	// Deleting the serviceUser would cut off the credentials that resource published.
	// So we keep the serviceUser and let the surviving resource continue managing it.
	shared, err := r.findDuplicate(ctx, user)
	if err != nil {
		return err
	}
	if shared != nil {
		sharedKey := client.ObjectKeyFromObject(shared).String()
		logr.FromContextOrDiscard(ctx).Info(
			"skipping deletion at Aiven: the same service user is managed by another ServiceUser resource",
			"username", user.GetUsername(),
			"sharedWith", sharedKey,
		)
		r.rec.Eventf(user, corev1.EventTypeWarning, eventSkippedDeletionAtAiven,
			"skipped deleting user %q at Aiven: it is also managed by ServiceUser %s",
			user.GetUsername(), sharedKey)
		return fmt.Errorf("%w: user %q is managed by ServiceUser %s", errDeletionSkipped, user.GetUsername(), sharedKey)
	}

	err = r.avnGen.ServiceUserDelete(ctx, user.Spec.Project, user.Spec.ServiceName, user.GetUsername())
	if err != nil && !isNotFound(err) {
		return fmt.Errorf("deleting service user: %w", err)
	}

	return nil
}

// findDuplicate returns another ServiceUser resource that manages the same Aiven user, or nil if there is none.
func (r *ServiceUserController) findDuplicate(ctx context.Context, user *v1alpha1.ServiceUser) (*v1alpha1.ServiceUser, error) {
	var list v1alpha1.ServiceUserList
	if err := r.List(ctx, &list); err != nil {
		return nil, fmt.Errorf("listing ServiceUser resources: %w", err)
	}

	for i := range list.Items {
		o := &list.Items[i]
		if (o.Namespace == user.Namespace && o.Name == user.Name) || o.DeletionTimestamp != nil {
			continue
		}
		if o.Spec.Project == user.Spec.Project &&
			o.Spec.ServiceName == user.Spec.ServiceName &&
			o.GetUsername() == user.GetUsername() {
			return o, nil
		}
	}

	return nil, nil
}

// setAccessControlIfProvided sets the access control from the spec, if any.
func (r *ServiceUserController) setAccessControlIfProvided(ctx context.Context, user *v1alpha1.ServiceUser) error {
	ac := buildServiceUserAccessControlIn(user.Spec.AccessControl)
	if ac == nil {
		logr.FromContextOrDiscard(ctx).V(1).Info("skipping access control update since it isn't provided in the spec")
		return nil
	}

	if _, err := r.avnGen.ServiceUserCredentialsModify(
		ctx,
		user.Spec.Project,
		user.Spec.ServiceName,
		user.GetUsername(),
		&service.ServiceUserCredentialsModifyIn{
			AccessControl: ac,
			Operation:     service.ServiceUserCredentialsModifyOperationTypeSetAccessControl,
		},
	); err != nil {
		return fmt.Errorf("modifying service user access control: %w", err)
	}

	return nil
}

// setAivenPasswordIfProvided sets the password and optional authentication method.
// Returns true when the password was actually updated.
func (r *ServiceUserController) setAivenPasswordIfProvided(ctx context.Context, user *v1alpha1.ServiceUser, password string, authentication service.AuthenticationType) (bool, error) {
	if password == "" {
		return false, nil
	}

	if _, err := r.avnGen.ServiceUserCredentialsModify(
		ctx,
		user.Spec.Project,
		user.Spec.ServiceName,
		user.GetUsername(),
		&service.ServiceUserCredentialsModifyIn{
			NewPassword:    &password,
			Authentication: authentication,
			Operation:      service.ServiceUserCredentialsModifyOperationTypeResetCredentials,
		},
	); err != nil {
		return false, fmt.Errorf("modifying service user credentials: %w", err)
	}

	return true, nil
}

// fetchUser gets the ServiceUser from Aiven and builds the secret details.
func (r *ServiceUserController) fetchUser(
	ctx context.Context,
	user *v1alpha1.ServiceUser,
	opts fetchOptions,
) (*service.ServiceUserGetOut, SecretDetails, error) {
	svc, err := getServiceIfOperational(ctx, r.avnGen, user.Spec.Project, user.Spec.ServiceName)
	if err != nil {
		return nil, nil, err
	}

	getUser := func() (*service.ServiceUserGetOut, error) {
		attempts := notFoundRetryAttempts
		if !opts.retryNotFound {
			attempts = 1
		}

		var u *service.ServiceUserGetOut
		// Aiven may briefly report a just-written user as missing even though a follow-up get
		// returns it. Treating that 404 as "absent" pushes reconcile down the Create -> 409 path.
		if err := retry.Do(
			func() error {
				u, err = r.avnGen.ServiceUserGet(ctx, user.Spec.Project, user.Spec.ServiceName, user.GetUsername(), service.ServiceUserGetIncludeSecrets(true))
				return err
			},
			retry.Context(ctx),
			retry.RetryIf(isNotFound),
			retry.Attempts(attempts),
			retry.Delay(notFoundRetryDelay),
			retry.LastErrorOnly(true),
		); err != nil {
			return nil, fmt.Errorf("getting service user: %w", err)
		}

		return u, nil
	}

	u, err := getUser()
	if err != nil {
		return nil, nil, err
	}

	if opts.retryEmptyPassword && u.Password == "" {
		errEmptyPassword := errors.New("received empty password from the API")
		err = retry.Do(
			func() error {
				u, err = getUser()
				if err != nil {
					return err
				}
				if u.Password == "" {
					return errEmptyPassword
				}
				return nil
			},
			retry.Context(ctx),
			retry.RetryIf(func(err error) bool {
				return errors.Is(err, errEmptyPassword)
			}),
			retry.Attempts(emptyPasswordExtraRetries),
			retry.Delay(emptyPasswordRetryDelay),
			retry.LastErrorOnly(true),
		)
		// Real API errors propagate. Exhausted empty-password retries return as a precondition.
		switch {
		case errors.Is(err, errEmptyPassword):
			return nil, nil, fmt.Errorf("%w: %s", errPreconditionNotMet, msgPasswordNotReadable)
		case err != nil:
			return nil, nil, err
		}
	}

	caCert, err := r.avnGen.ProjectKmsGetCA(ctx, user.Spec.Project)
	if err != nil {
		return nil, nil, fmt.Errorf("aiven client error %w", err)
	}

	details, err := serviceUserSecretDetails(ctx, svc, u, caCert, getSecretPrefix(user), user.Spec.ConnInfoSecretRoute)
	if err != nil {
		return nil, nil, err
	}

	return u, details, nil
}

// serviceUserSecretDetails builds the secret from the service component on the given route.
func serviceUserSecretDetails(
	ctx context.Context,
	svc *service.ServiceGetOut,
	u *service.ServiceUserGetOut,
	caCert, prefix string,
	route service.RouteType,
) (SecretDetails, error) {
	component, err := resolveHostComponent(svc, route)
	if err != nil {
		return nil, err
	}

	details := SecretDetails{
		prefix + "HOST":        component.Host,
		prefix + "PORT":        fmt.Sprintf("%d", component.Port),
		prefix + "USERNAME":    u.Username,
		prefix + "PASSWORD":    u.Password,
		prefix + "ACCESS_CERT": fromAnyPointer(u.AccessCert),
		prefix + "ACCESS_KEY":  fromAnyPointer(u.AccessKey),
		prefix + "CA_CERT":     caCert,
	}

	if svc.ServiceType != string(serviceTypeKafka) {
		return details, nil
	}

	addKafkaEndpointDetails(details, svc.Components, route, prefix)

	var kafkaConfig struct {
		KafkaAuthenticationMethods *kafkauserconfig.KafkaAuthenticationMethods `json:"kafka_authentication_methods,omitempty"`
		SchemaRegistry             *bool                                       `json:"schema_registry,omitempty"`
	}
	if err := decodeMapInto(svc.UserConfig, &kafkaConfig); err != nil {
		logr.FromContextOrDiscard(ctx).Error(err, "unable to decode Kafka user config, keeping existing optional Kafka endpoint keys")
		return details, nil
	}

	// Temporary workaround until connection secret publishing removes stale keys.
	if kafkaConfig.KafkaAuthenticationMethods != nil &&
		kafkaConfig.KafkaAuthenticationMethods.Sasl != nil &&
		!*kafkaConfig.KafkaAuthenticationMethods.Sasl {
		details[prefix+"SASL_HOST"] = ""
		details[prefix+"SASL_PORT"] = ""
	}

	if kafkaConfig.SchemaRegistry != nil && !*kafkaConfig.SchemaRegistry {
		details[prefix+"SCHEMA_REGISTRY_HOST"] = ""
		details[prefix+"SCHEMA_REGISTRY_PORT"] = ""
	}

	return details, nil
}

func buildServiceUserAccessControlIn(ac *v1alpha1.ServiceUserAccessControl) *service.AccessControlIn {
	if ac == nil {
		return nil
	}

	ptr := func(in []string) *[]string {
		out := make([]string, len(in))
		copy(out, in)
		return &out
	}

	return &service.AccessControlIn{
		ValkeyAclKeys:       ptr(ac.ValkeyACLKeys),
		ValkeyAclCommands:   ptr(ac.ValkeyACLCommands),
		ValkeyAclCategories: ptr(ac.ValkeyACLCategories),
		ValkeyAclChannels:   ptr(ac.ValkeyACLChannels),
		ValkeyAclDatabases:  ptr(ac.ValkeyACLDatabases),
	}
}

func accessControlMatches(desired *v1alpha1.ServiceUserAccessControl, actual *service.AccessControlOut) bool {
	if desired == nil {
		return true
	}

	if actual == nil {
		return len(desired.ValkeyACLKeys) == 0 &&
			len(desired.ValkeyACLCommands) == 0 &&
			len(desired.ValkeyACLCategories) == 0 &&
			len(desired.ValkeyACLChannels) == 0 &&
			len(desired.ValkeyACLDatabases) == 0
	}

	return lo.ElementsMatch(desired.ValkeyACLKeys, actual.ValkeyAclKeys) &&
		slices.Equal(desired.ValkeyACLCommands, actual.ValkeyAclCommands) &&
		slices.Equal(desired.ValkeyACLCategories, actual.ValkeyAclCategories) &&
		lo.ElementsMatch(desired.ValkeyACLChannels, actual.ValkeyAclChannels) &&
		lo.ElementsMatch(desired.ValkeyACLDatabases, actual.ValkeyAclDatabases)
}

// TODO: Consider whether github.com/go-viper/mapstructure is a better fit if map-to-struct decoding grows.
func decodeMapInto(in map[string]any, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, out)
}
