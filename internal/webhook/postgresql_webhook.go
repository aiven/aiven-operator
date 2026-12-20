// Copyright (c) 2024 Aiven, Helsinki, Finland. https://aiven.io/

package webhook

import (
	"context"
	"errors"

	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

// log is for logging in this package.
var pglog = logf.Log.WithName("postgresql-resource")

func SetupPostgreSQLWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.PostgreSQL{}).
		WithDefaulter(&PostgreSQLWebhook{}).
		WithValidator(&PostgreSQLWebhook{}).
		Complete()
}

type PostgreSQLWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-postgresql,mutating=true,failurePolicy=fail,groups=aiven.io,resources=postgresqls,verbs=create;update,versions=v1alpha1,name=mpg.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.PostgreSQL] = &PostgreSQLWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *PostgreSQLWebhook) Default(_ context.Context, in *v1alpha1.PostgreSQL) error {
	pglog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-postgresql,mutating=false,failurePolicy=fail,groups=aiven.io,resources=postgresqls,versions=v1alpha1,name=vpg.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.PostgreSQL] = &PostgreSQLWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *PostgreSQLWebhook) ValidateCreate(_ context.Context, in *v1alpha1.PostgreSQL) (admission.Warnings, error) {
	pglog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *PostgreSQLWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.PostgreSQL) (admission.Warnings, error) {
	pglog.Info("validate update", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *PostgreSQLWebhook) ValidateDelete(_ context.Context, in *v1alpha1.PostgreSQL) (admission.Warnings, error) {
	pglog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete PostgreSQL service, termination protection is on")
	}

	return nil, nil
}
