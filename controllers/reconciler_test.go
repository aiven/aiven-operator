package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	avngen "github.com/aiven/go-client-codegen"
	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	crclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/config"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/yaml"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

func mockNewAivenGeneratedClient(m *mock.Mock) func(token, kubeVersion, operatorVersion string) (avngen.Client, error) {
	return func(token, kubeVersion, operatorVersion string) (avngen.Client, error) {
		args := m.MethodCalled("newAivenGeneratedClient", token, kubeVersion, operatorVersion)
		return args.Get(0).(avngen.Client), args.Error(1)
	}
}

func newObjectFromYAML[T any](t *testing.T, y string) *T {
	t.Helper()

	var obj T
	require.NoError(t, yaml.Unmarshal([]byte(y), &obj))

	return &obj
}

// examplesDirPath points to the documented resource examples that the docs site publishes.
const examplesDirPath = "../docs/docs/resources/examples"

// newObjectFromExampleYAML loads a documented resource example so tests exercise the
// exact YAML shipped in the docs, catching drift between the examples and the API types.
func newObjectFromExampleYAML[T any](t *testing.T, exampleName string) *T {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(examplesDirPath, exampleName+".yaml"))
	require.NoError(t, err)

	return newObjectFromYAML[T](t, string(data))
}

// newObjectFromExampleYAMLByKind loads a single document of the given kind from a
// multi-document example file.
func newObjectFromExampleYAMLByKind[T any](t *testing.T, exampleName, kind string) *T {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(examplesDirPath, exampleName+".yaml"))
	require.NoError(t, err)

	for doc := range strings.SplitSeq(string(data), "\n---") {
		doc = strings.TrimSpace(doc)
		if doc == "" {
			continue
		}
		var meta struct {
			Kind string `json:"kind"`
		}
		require.NoError(t, yaml.Unmarshal([]byte(doc), &meta))
		if meta.Kind == kind {
			return newObjectFromYAML[T](t, doc)
		}
	}

	t.Fatalf("no %q document found in example %q", kind, exampleName)
	return nil
}

func normalizedConditions(conds []metav1.Condition) []metav1.Condition {
	out := make([]metav1.Condition, len(conds))
	for i, c := range conds {
		cc := c
		cc.LastTransitionTime = metav1.Time{}
		out[i] = cc
	}
	return out
}

func recorderEvents(recorder *record.FakeRecorder) []string {
	var events []string // nolint: prealloc
	for {
		select {
		case e := <-recorder.Events:
			events = append(events, e)
		default:
			return events
		}
	}
}

func newTestReconciler[T v1alpha1.AivenManagedObject](_ T, client crclient.Client, scheme *runtime.Scheme, recorder *record.FakeRecorder) *Reconciler[T] { //nolint:unparam
	return &Reconciler[T]{
		Controller: Controller{
			Client:       client,
			Scheme:       scheme,
			Recorder:     recorder,
			PollInterval: testPollInterval,
		},
		newSecret: newSecret,
	}
}

// policySupportedController opts a mocked controller into management policies.
type policySupportedController[T v1alpha1.AivenManagedObject] struct {
	AivenController[T]
}

func (policySupportedController[T]) managementPolicySupported() {}

type logRecorderSink struct {
	logs []string
}

func (l *logRecorderSink) Init(logr.RuntimeInfo) {}

func (l *logRecorderSink) Enabled(_ int) bool { return true }

func (l *logRecorderSink) Info(_ int, msg string, _ ...any) {
	l.logs = append(l.logs, msg)
}

func (l *logRecorderSink) Error(_ error, msg string, _ ...any) {
	l.logs = append(l.logs, "ERROR: "+msg)
}

func (l *logRecorderSink) WithValues(_ ...any) logr.LogSink { return l }

func (l *logRecorderSink) WithName(_ string) logr.LogSink { return l }

func newAivenError(status int, msg string) error {
	return avngen.Error{Status: status, Message: msg}
}

const (
	testPollInterval = time.Minute

	// ClickhouseUser
	yamlClickhouseUser = `
apiVersion: aiven.io/v1alpha1
kind: ClickhouseUser
metadata:
  name: test-user
  namespace: default
spec:
  project: test-project
  serviceName: test-service
`

	yamlClickhouseUserWithAuth = `
apiVersion: aiven.io/v1alpha1
kind: ClickhouseUser
metadata:
  name: test-user
  namespace: default
spec:
  project: test-project
  serviceName: test-service
  authSecretRef:
    name: aiven-token
    key: token
`

	// PostgreSQL
	yamlPostgres = `
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: pg-no-ref
  namespace: default
spec:
  project: test-project
  plan: hobby
`

	yamlPostgresWithRef = `
apiVersion: aiven.io/v1alpha1
kind: PostgreSQL
metadata:
  name: pg-with-ref
  namespace: default
spec:
  project: test-project
  plan: hobby
  projectVPCRef:
    name: test-vpc
`

	// ProjectVPC
	yamlProjectVPCNotReady = `
apiVersion: aiven.io/v1alpha1
kind: ProjectVPC
metadata:
  name: test-vpc
  namespace: default
spec:
  project: test-project
  cloudName: aws-eu-west-1
  networkCidr: 10.0.0.0/24
`

	yamlProjectVPCReady = `
apiVersion: aiven.io/v1alpha1
kind: ProjectVPC
metadata:
  name: test-vpc
  namespace: default
  generation: 1
  annotations:
    controllers.aiven.io/generation-was-processed: "1"
    controllers.aiven.io/instance-is-running: "true"
spec:
  project: test-project
  cloudName: aws-eu-west-1
  networkCidr: 10.0.0.0/24
`

	// Secret
	yamlAuthSecret = `
apiVersion: v1
kind: Secret
metadata:
  name: aiven-token
  namespace: default
data:
  token: dGVzdC10b2tlbg== # gitleaks:allow
`
)

func TestReconciler_Reconcile(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("Object not found is ignored", func(t *testing.T) {
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: "test-user", Namespace: "default"},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)
	})

	t.Run("Returns error when Get returns non-not-found error", func(t *testing.T) {
		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Get", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithInterceptorFuncs(
				interceptor.Funcs{
					Get: func(ctx context.Context, c crclient.WithWatch, key crclient.ObjectKey, o crclient.Object, opts ...crclient.GetOption) error {
						args := m.MethodCalled("Get", ctx, c, key, o, opts)
						return args.Error(0)
					},
				}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: "test-user", Namespace: "default"},
		})

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, assert.AnError.Error())
	})

	t.Run("Returns error when resolving refs fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Get", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
			Run(func(args mock.Arguments) {
				*args.Get(3).(*v1alpha1.PostgreSQL) = *obj.DeepCopy()
			}).
			Return(nil).Once()

		scheme := runtime.NewScheme()
		require.NoError(t, clientgoscheme.AddToScheme(scheme))
		// Intentionally do NOT register v1alpha1 types to force Scheme.New to fail.

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, c crclient.WithWatch, key crclient.ObjectKey, o crclient.Object, opts ...crclient.GetOption) error {
					args := m.MethodCalled("Get", ctx, c, key, o, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
		}

		ctx := t.Context()
		nn := types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}

		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: nn})

		require.Equal(t, ctrl.Result{}, res)
		require.Error(t, err)

		gvk := v1alpha1.GroupVersion.WithKind("ProjectVPC")
		require.Contains(t, err.Error(), "unable to resolve references:")
		require.Contains(t, err.Error(), "creating "+gvk.String())

		// The status persist fails too on this scheme; the event carries only the resolve error.
		events := recorderEvents(recorder)
		require.Len(t, events, 1)
		require.True(t, strings.HasPrefix(events[0], "Warning UnableToWaitForPreconditions creating "+gvk.String()), events[0])
	})

	t.Run("Persists error condition when a ref kind is disabled", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.PostgreSQL{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client:       k8sClient,
				Scheme:       scheme,
				Recorder:     recorder,
				EnabledKinds: kindSet{"PostgreSQL": true},
			},
			newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
		}

		nn := types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}
		res, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: nn})

		require.Equal(t, ctrl.Result{}, res)
		require.ErrorIs(t, err, errRefKindDisabled)

		got := &v1alpha1.PostgreSQL{}
		require.NoError(t, k8sClient.Get(t.Context(), nn, got))
		cond := meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError)
		require.NotNil(t, cond)
		require.Equal(t, string(errConditionPreconditions), cond.Reason)
		require.Contains(t, cond.Message, "enable ProjectVPC")
	})

	t.Run("Requests requeue when refs are not ready", func(t *testing.T) {
		scheme := runtime.NewScheme()
		require.NoError(t, clientgoscheme.AddToScheme(scheme))
		require.NoError(t, v1alpha1.AddToScheme(scheme))

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
		}

		ctx := t.Context()
		nn := types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}

		res, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: nn})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

		require.Equal(t, []string{
			"Normal WaitingForPreconditions waiting for referenced resources to be ready",
		}, recorderEvents(recorder))
	})

	t.Run("Refs not ready or failing revokes readiness unless its own connection Secret exists", func(t *testing.T) {
		ownedBy := func(uid types.UID) *corev1.Secret {
			return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
				Name:            "my-pg",
				Namespace:       "default",
				OwnerReferences: []metav1.OwnerReference{{Controller: new(true), UID: uid, Name: "my-pg"}},
			}}
		}
		for name, tc := range map[string]struct {
			secret *corev1.Secret
			ready  bool
		}{
			"secret missing":           {},
			"secret of an older owner": {secret: ownedBy("old-uid")},
			"own secret":               {secret: ownedBy("pg-uid"), ready: true},
		} {
			for cause, resolveFails := range map[string]bool{"not ready": false, "error": true} {
				t.Run(cause+"/"+name, func(t *testing.T) {
					obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
					obj.UID = "pg-uid"
					obj.Generation = 1
					obj.Finalizers = []string{instanceDeletionFinalizer}
					metav1.SetMetaDataAnnotation(&obj.ObjectMeta, processedGenerationAnnotation, "1")
					markInstanceRunning(obj)

					objs := []crclient.Object{obj}
					if tc.secret != nil {
						tc.secret.Name = connectionSecretName(obj)
						tc.secret.Namespace = obj.Namespace
						objs = append(objs, tc.secret)
					}
					k8sClient := fake.NewClientBuilder().
						WithScheme(scheme).
						WithStatusSubresource(&v1alpha1.PostgreSQL{}).
						WithObjects(objs...).
						Build()

					r := &Reconciler[*v1alpha1.PostgreSQL]{
						Controller: Controller{
							Client:   k8sClient,
							Scheme:   scheme,
							Recorder: record.NewFakeRecorder(10),
						},
						newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
					}
					if resolveFails {
						// The referenced ProjectVPC kind is disabled: resolving the ref fails.
						r.EnabledKinds = kindSet{"PostgreSQL": true}
					}

					nn := types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}
					res, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: nn})
					if resolveFails {
						require.Error(t, err)
						require.Equal(t, ctrl.Result{}, res)
					} else {
						require.NoError(t, err)
						require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
					}

					got := &v1alpha1.PostgreSQL{}
					require.NoError(t, k8sClient.Get(t.Context(), nn, got))
					require.Equal(t, tc.ready, IsReadyToUse(got))
					if !tc.ready {
						running := meta.FindStatusCondition(got.Status.Conditions, conditionTypeRunning)
						require.NotNil(t, running)
						require.Equal(t, string(errConditionConnInfoSecret), running.Reason)
					}
				})
			}
		}
	})

	t.Run("Observe error revokes readiness unless its own connection Secret exists", func(t *testing.T) {
		ownedBy := func(uid types.UID) *corev1.Secret {
			return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{
				OwnerReferences: []metav1.OwnerReference{{Controller: new(true), UID: uid, Name: "my-pg"}},
			}}
		}
		for name, tc := range map[string]struct {
			secret *corev1.Secret
			ready  bool
		}{
			"secret missing":           {},
			"secret of an older owner": {secret: ownedBy("old-uid")},
			"own secret":               {secret: ownedBy("pg-uid"), ready: true},
		} {
			t.Run(name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgres)
				obj.UID = "pg-uid"
				obj.Generation = 1
				obj.Finalizers = []string{instanceDeletionFinalizer}
				metav1.SetMetaDataAnnotation(&obj.ObjectMeta, processedGenerationAnnotation, "1")
				markInstanceRunning(obj)

				objs := []crclient.Object{obj}
				if tc.secret != nil {
					tc.secret.Name = connectionSecretName(obj)
					tc.secret.Namespace = obj.Namespace
					objs = append(objs, tc.secret)
				}
				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.PostgreSQL{}).
					WithObjects(objs...).
					Build()

				c := NewMockAivenController[*v1alpha1.PostgreSQL](t)
				c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{}, newAivenError(500, "boom")).Once()

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Once()

				r := &Reconciler[*v1alpha1.PostgreSQL]{
					Controller: Controller{
						Client:          k8sClient,
						Scheme:          scheme,
						Recorder:        record.NewFakeRecorder(10),
						DefaultToken:    "default-token",
						KubeVersion:     "v1.30.0",
						OperatorVersion: "v0.0.0-test",
						PollInterval:    testPollInterval,
					},
					newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
					newController: func(avngen.Client) AivenController[*v1alpha1.PostgreSQL] {
						return c
					},
					newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
				}

				nn := types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}
				res, err := r.Reconcile(t.Context(), ctrl.Request{NamespacedName: nn})
				require.NoError(t, err)
				require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

				got := &v1alpha1.PostgreSQL{}
				require.NoError(t, k8sClient.Get(t.Context(), nn, got))
				require.Equal(t, tc.ready, IsReadyToUse(got))
				if !tc.ready {
					running := meta.FindStatusCondition(got.Status.Conditions, conditionTypeRunning)
					require.NotNil(t, running)
					require.Equal(t, string(errConditionConnInfoSecret), running.Reason)
				}
			})
		}
	})

	t.Run("Protects auth Secret before refs requeue", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		obj.Spec.AuthSecretRef = &v1alpha1.AuthSecretReference{
			Name: "aiven-token",
			Key:  "token",
		}
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj, authSecret).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

		gotSecret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
		require.Equal(t, []string{secretProtectionFinalizer}, gotSecret.Finalizers)
		require.Equal(t, []string{
			"Normal WaitingForPreconditions waiting for referenced resources to be ready",
		}, recorderEvents(recorder))
	})

	t.Run("Protects auth Secret before external calls", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj, authSecret).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{ResourceExists: true, ResourceUpToDate: true}, nil).
			Once()

		newClientCalls := 0

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: func(token, kubeVersion, operatorVersion string) (avngen.Client, error) {
				newClientCalls++
				require.Equal(t, "test-token", token)
				require.Equal(t, "v1.30.0", kubeVersion)
				require.Equal(t, "v0.0.0-test", operatorVersion)

				gotSecret := &corev1.Secret{}
				require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
				require.Equal(t, []string{secretProtectionFinalizer}, gotSecret.Finalizers)

				return avngen.NewMockClient(t), nil
			},
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, 1, newClientCalls)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
		}, recorderEvents(recorder))
	})

	t.Run("Reconcile stops before external calls when persisting auth Secret finalizer fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Patch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj, authSecret).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					return m.MethodCalled("Patch", ctx, c, o, patch, opts).Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, `unable to add finalizer to secret: `+assert.AnError.Error())

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Empty(t, got.Finalizers)

		gotSecret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
		require.Empty(t, gotSecret.Finalizers)
		require.Empty(t, recorderEvents(recorder))
	})

	t.Run("Reconcile stops before external calls when persisting finalizer fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Patch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					return m.MethodCalled("Patch", ctx, c, o, patch, opts).Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, `persisting finalizer: `+assert.AnError.Error())
		require.Empty(t, recorderEvents(recorder))
	})

	t.Run("Propagates error when creating Aiven client", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return((*struct{ avngen.Client })(nil), assert.AnError).
			Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newObj:                  func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, fmt.Sprintf("cannot initialize aiven generated client: %s", assert.AnError.Error()))
		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Contains(t, got.Finalizers, instanceDeletionFinalizer)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
			"Warning UnableToCreateClient " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Calls finalize when object is marked for deletion", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.DeletionTimestamp = new(metav1.Now())
		obj.Finalizers = []string{instanceDeletionFinalizer}

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		ctx := t.Context()
		res, err := r.Reconcile(ctx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.ClickhouseUser{}
		err = k8sClient.Get(ctx, types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got)
		require.True(t, apierrors.IsNotFound(err))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
			"Normal SuccessfullyDeletedAtAiven instance is gone at aiven now",
		}, recorderEvents(recorder))
	})

	t.Run("Bypasses refs before finalizing delete", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		obj.DeletionTimestamp = new(metav1.Now())
		obj.Finalizers = []string{instanceDeletionFinalizer}

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.PostgreSQL](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Once()

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.PostgreSQL] {
				return c
			},
			newObj: func() *v1alpha1.PostgreSQL { return &v1alpha1.PostgreSQL{} },
		}

		ctx := t.Context()
		res, err := r.Reconcile(ctx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.PostgreSQL{}
		err = k8sClient.Get(ctx, types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got)
		require.True(t, apierrors.IsNotFound(err))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
			"Normal SuccessfullyDeletedAtAiven instance is gone at aiven now",
		}, recorderEvents(recorder))
	})

	t.Run("Skips Aiven client init when deleting object without managed finalizer", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.DeletionTimestamp = new(metav1.Now())
		obj.Finalizers = []string{"example.com/other-finalizer"}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)
		require.Empty(t, recorderEvents(recorder))
	})

	t.Run("Skips Aiven client init when deleting object with Orphan policy", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.DeletionTimestamp = new(metav1.Now())
		obj.Finalizers = []string{instanceDeletionFinalizer}
		obj.Annotations = map[string]string{
			deletionPolicyAnnotation: deletionPolicyOrphan,
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		ctx := t.Context()
		res, err := r.Reconcile(ctx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)
		require.Empty(t, recorderEvents(recorder))

		got := &v1alpha1.ClickhouseUser{}
		err = k8sClient.Get(ctx, types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got)
		require.True(t, apierrors.IsNotFound(err))
	})

	t.Run("Uses handleObserveError for observe errors", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{}, fmt.Errorf("%w: some reason", errPreconditionNotMet)).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		ctx := t.Context()
		res, err := r.Reconcile(ctx, ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
			"Normal PreconditionsNotMet preconditions are not met: some reason",
		}, recorderEvents(recorder))
	})

	t.Run("Propagates error when publishing observe secret details fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		// Previously Ready: a failed publish must revoke readiness.
		metav1.SetMetaDataAnnotation(obj.GetObjectMeta(), instanceIsRunningAnnotation, "true")

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once().
			On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").Return(avngen.NewMockClient(t), nil).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Create: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, opts ...crclient.CreateOption) error {
					args := m.MethodCalled("Create", ctx, c, o, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: true,
				SecretDetails:    map[string]string{"FOO": "foo"},
			}, nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj:    func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
			newSecret: newSecret,
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.EqualError(t, err, fmt.Sprintf("unable to sync connection secret: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)

		// Readiness revoked on the persisted object.
		updated := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, updated))
		require.False(t, hasIsRunningAnnotation(updated))
		running := meta.FindStatusCondition(updated.Status.Conditions, conditionTypeRunning)
		require.NotNil(t, running)
		require.Equal(t, metav1.ConditionUnknown, running.Status)
		require.Equal(t, string(errConditionConnInfoSecret), running.Reason)
		errCond := meta.FindStatusCondition(updated.Status.Conditions, ConditionTypeError)
		require.NotNil(t, errCond)
		require.Equal(t, string(errConditionConnInfoSecret), errCond.Reason)
	})

	t.Run("Observe errConnInfoSecret revokes readiness like a failed publish", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		metav1.SetMetaDataAnnotation(obj.GetObjectMeta(), instanceIsRunningAnnotation, "true")

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		// A retryable API status must not downgrade this to a soft requeue.
		cause := fmt.Errorf("%w: cannot retrieve project CA certificate: %w", errConnInfoSecret, newAivenError(500, "kms boom"))
		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{}, cause).Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.ErrorIs(t, err, errConnInfoSecret)
		require.EqualError(t, err, "unable to publish connection details: "+cause.Error())
		require.Equal(t, ctrl.Result{}, res)

		updated := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, updated))
		require.False(t, hasIsRunningAnnotation(updated))
		running := meta.FindStatusCondition(updated.Status.Conditions, conditionTypeRunning)
		require.NotNil(t, running)
		require.Equal(t, metav1.ConditionUnknown, running.Status)
		require.Equal(t, string(errConditionConnInfoSecret), running.Reason)
		// Same reason as a failed publish, not Preconditions.
		errCond := meta.FindStatusCondition(updated.Status.Conditions, ConditionTypeError)
		require.NotNil(t, errCond)
		require.Equal(t, string(errConditionConnInfoSecret), errCond.Reason)

		// Same warning event as a failed publish, and no preconditions warning.
		var events []string
		for len(recorder.Events) > 0 {
			events = append(events, <-recorder.Events)
		}
		require.Len(t, events, 2) // finalizer added + publish warning
		require.Contains(t, events[1], eventCannotPublishConnectionDetails)
		require.NotContains(t, events[1], eventUnableToWaitForPreconditions)
	})

	t.Run("Observe errServiceCreatePoweredOff is a CreateOrUpdate error, not a precondition", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{}, errServiceCreatePoweredOff).Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		// Hard error with backoff, no soft requeue.
		require.ErrorIs(t, err, errServiceCreatePoweredOff)
		require.Equal(t, ctrl.Result{}, res)

		updated := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, updated))
		errCond := meta.FindStatusCondition(updated.Status.Conditions, ConditionTypeError)
		require.NotNil(t, errCond)
		require.Equal(t, string(errConditionCreateOrUpdate), errCond.Reason)

		var events []string
		for len(recorder.Events) > 0 {
			events = append(events, <-recorder.Events)
		}
		require.Len(t, events, 2) // finalizer added + create warning
		require.Contains(t, events[1], eventUnableToCreateOrUpdateAtAiven)
		require.NotContains(t, events[1], eventUnableToWaitForPreconditions)
	})

	t.Run("Calls Create when resource does not exist", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   false,
				ResourceUpToDate: false,
			}, nil).
			Once()
		c.EXPECT().
			Create(mock.Anything, mock.Anything).
			Run(func(context.Context, *v1alpha1.ClickhouseUser) {
				got := &v1alpha1.ClickhouseUser{}
				require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
				require.Contains(t, got.Finalizers, instanceDeletionFinalizer)
			}).
			Return(CreateResult{}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
			"Normal CreateOrUpdatedAtAiven about to create instance at aiven",
			"Normal CreatedOrUpdatedAtAiven instance was created at aiven but may not be running yet",
		}, recorderEvents(recorder))
	})

	t.Run("Calls Update when resource is not up to date", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: false,
			}, nil).
			Once()
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Run(func(context.Context, *v1alpha1.ClickhouseUser) {
				got := &v1alpha1.ClickhouseUser{}
				require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
				require.Contains(t, got.Finalizers, instanceDeletionFinalizer)
			}).
			Return(UpdateResult{}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
			"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
		}, recorderEvents(recorder))
	})

	t.Run("Not found from Update persists an error and the next pass observes", func(t *testing.T) {
		errNotFound := NewNotFound("not found")
		cases := map[string]struct {
			secondPass  func(*MockAivenController[*v1alpha1.ClickhouseUser])
			wantCreate  bool
			wantWarning string
		}{
			"resource gone at Aiven is recreated": {
				secondPass: func(c *MockAivenController[*v1alpha1.ClickhouseUser]) {
					c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{ResourceExists: false}, nil).Once()
					c.EXPECT().Create(mock.Anything, mock.Anything).Return(CreateResult{}, nil).Once()
				},
				wantCreate: true,
			},
			"dependency gone at Observe does not create": {
				secondPass: func(c *MockAivenController[*v1alpha1.ClickhouseUser]) {
					c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{}, errNotFound).Once()
				},
				wantWarning: "Warning UnableToWaitForPreconditions " + errNotFound.Error(),
			},
			"dependency gone at Update does not create": {
				secondPass: func(c *MockAivenController[*v1alpha1.ClickhouseUser]) {
					c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{ResourceExists: true, ResourceUpToDate: false}, nil).Once()
					c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, errNotFound).Once()
				},
				wantWarning: "Warning UnableToWaitForInstanceToBeRunning " + errNotFound.Error(),
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
					WithObjects(obj).
					Build()
				recorder := record.NewFakeRecorder(20)

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{ResourceExists: true, ResourceUpToDate: false}, nil).Once()
				c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, errNotFound).Once()

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Times(2)

				r := &Reconciler[*v1alpha1.ClickhouseUser]{
					Controller: Controller{
						Client:          k8sClient,
						Scheme:          scheme,
						Recorder:        recorder,
						DefaultToken:    "default-token",
						KubeVersion:     "v1.30.0",
						OperatorVersion: "v0.0.0-test",
						PollInterval:    testPollInterval,
					},
					newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
					newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
						return c
					},
					newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
				}
				req := ctrl.Request{NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}}

				_, err := r.Reconcile(t.Context(), req)
				require.ErrorIs(t, err, errNotFound)
				require.Contains(t, recorderEvents(recorder), "Warning UnableToWaitForInstanceToBeRunning "+errNotFound.Error())

				got := &v1alpha1.ClickhouseUser{}
				require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
				cond := meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError)
				require.NotNil(t, cond, "the error condition is persisted")
				require.Equal(t, string(errConditionCreateOrUpdate), cond.Reason)
				require.Equal(t, errNotFound.Error(), cond.Message)

				tc.secondPass(c)
				_, err = r.Reconcile(t.Context(), req)
				if !tc.wantCreate {
					require.Contains(t, recorderEvents(recorder), tc.wantWarning)
					return
				}
				require.NoError(t, err)
				require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
				require.Nil(t, meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError), "Create clears the error")
			})
		}
	})

	t.Run("Skips Update under management-policy CreateOnly and applies it once lifted", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Generation = 2
		obj.Annotations = map[string]string{
			processedGenerationAnnotation: "1",
			managementPolicyAnnotation:    string(managementPolicyCreateOnly),
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		// Three polls: an unprocessed generation, the stamped one, then the restored one after the lift.
		var sawLatestGeneration []bool
		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, u *v1alpha1.ClickhouseUser) (Observation, error) {
				sawLatestGeneration = append(sawLatestGeneration, hasLatestGeneration(u))
				return Observation{
					ResourceExists:   true,
					ResourceUpToDate: false,
					SecretDetails:    map[string]string{"FOO": "foo"},
				}, nil
			}).
			Times(3)
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Times(3)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return policySupportedController[*v1alpha1.ClickhouseUser]{c}
			},
			newObj:    func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
			newSecret: newSecret,
		}
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}}

		res, err := r.Reconcile(t.Context(), req)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
		require.True(t, hasLatestGeneration(got), "generation is stamped as acknowledged")
		require.Equal(t, "1", got.Annotations[appliedGenerationAnnotation], "the applied stamp is kept aside")

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, secret))
		require.Equal(t, map[string][]byte{"FOO": []byte("foo")}, secret.Data)

		// Drift on a stamped generation: poll cadence, not the not-ready retry.
		res, err = r.Reconcile(t.Context(), req)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, res)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
			"Warning SpecChangeIgnored update not applied: controllers.aiven.io/management-policy is CreateOnly",
		}, recorderEvents(recorder), "one warning per generation, none on the second poll")

		// Lift the policy: the skipped generation is pending again and Update runs.
		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
		delete(got.Annotations, managementPolicyAnnotation)
		require.NoError(t, k8sClient.Update(t.Context(), got))

		_, err = r.Reconcile(t.Context(), req)
		require.NoError(t, err)
		require.Equal(t, []bool{false, true, false}, sawLatestGeneration, "Observe saw the restored stamp")

		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
		require.Equal(t, "2", got.Annotations[processedGenerationAnnotation])
		require.NotContains(t, got.Annotations, appliedGenerationAnnotation)
	})

	t.Run("Rejects an unknown management-policy value before observing", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Annotations = map[string]string{managementPolicyAnnotation: "never"}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		// No Observe expectation: the typo is rejected before the controller is consulted.
		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return policySupportedController[*v1alpha1.ClickhouseUser]{c}
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		_, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})
		require.EqualError(t, err, `invalid management policy "never", allowed values are "Full" and "CreateOnly"`)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.False(t, hasLatestGeneration(got))
		cond := meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError)
		require.NotNil(t, cond)
		require.Equal(t, string(errConditionCreateOrUpdate), cond.Reason)
		require.Contains(t, recorderEvents(recorder),
			`Warning UnableToCreateOrUpdateAtAiven invalid management policy "never", allowed values are "Full" and "CreateOnly"`)
	})

	t.Run("Applies the skipped generation under an explicit management-policy Full", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Generation = 2
		obj.Annotations = map[string]string{
			processedGenerationAnnotation: "2",
			appliedGenerationAnnotation:   "1",
			managementPolicyAnnotation:    string(managementPolicyFull),
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, u *v1alpha1.ClickhouseUser) (Observation, error) {
				return Observation{ResourceExists: true, ResourceUpToDate: hasLatestGeneration(u)}, nil
			}).
			Once()
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return policySupportedController[*v1alpha1.ClickhouseUser]{c}
			},
			newObj:    func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
			newSecret: newSecret,
		}
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}}

		_, err := r.Reconcile(t.Context(), req)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
		require.Equal(t, "2", got.Annotations[processedGenerationAnnotation])
		require.NotContains(t, got.Annotations, appliedGenerationAnnotation)
		require.Nil(t, meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError))
	})

	t.Run("Warns that management-policy is not supported and applies the spec change", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Generation = 2
		obj.Annotations = map[string]string{
			processedGenerationAnnotation: "1",
			managementPolicyAnnotation:    "Never",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		// The controller does not opt in: any value runs as Full.
		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{ResourceExists: true, ResourceUpToDate: false}, nil).
			Once()
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj:    func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
			newSecret: newSecret,
		}

		_, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.True(t, hasLatestGeneration(got), "the spec change was applied")
		require.Nil(t, meta.FindStatusCondition(got.Status.Conditions, ConditionTypeError))
		require.Contains(t, recorderEvents(recorder),
			"Warning ManagementPolicyNotSupported "+errManagementPolicyNotSupported.Error())
	})

	t.Run("Warns about a skipped source Secret rotation under management-policy CreateOnly", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Generation = 1
		// The secret watch cleared the processed stamp and left the rotation marker.
		obj.Annotations = map[string]string{
			secretSourceUpdatedAnnotation: "1700000000",
			managementPolicyAnnotation:    string(managementPolicyCreateOnly),
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{ResourceExists: true, ResourceUpToDate: false}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return policySupportedController[*v1alpha1.ClickhouseUser]{c}
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}}

		_, err := r.Reconcile(t.Context(), req)
		require.NoError(t, err)
		require.Contains(t, recorderEvents(recorder),
			"Warning SpecChangeIgnored update not applied: controllers.aiven.io/management-policy is CreateOnly")

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), req.NamespacedName, got))
		require.True(t, hasLatestGeneration(got))
		// Nothing was applied before the rotation: lifting the policy must clear the stamp, not restore one.
		require.Contains(t, got.Annotations, appliedGenerationAnnotation)
		require.Empty(t, got.Annotations[appliedGenerationAnnotation])
	})

	t.Run("Requeues when resource is up to date", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		// Clear processedGenerationAnnotation to verify that a steady-state reconcile will mark the current generation as processed.
		delete(obj.GetAnnotations(), processedGenerationAnnotation)
		obj.Annotations = map[string]string{instanceIsRunningAnnotation: "true"}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: true,
			}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.True(t, hasLatestGeneration(got))
	})

	t.Run("RequeueAfter override wins over PollInterval when resource is ready", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		// A running instance would normally requeue after PollInterval.
		obj.Annotations = map[string]string{instanceIsRunningAnnotation: "true"}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		const override = 3 * time.Second

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: true,
				RequeueAfter:     override,
			}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: override}, res)
	})

	t.Run("RequeueAfter override wins over the short requeue when resource is not ready", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		// No running annotation -> not ready to use, default would be requeueTimeout.

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		const override = 42 * time.Second

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: true,
				RequeueAfter:     override,
			}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: override}, res)
	})

	t.Run("RequeueAfter override from Create result wins over the short requeue", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		const override = 7 * time.Second

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{ResourceExists: false}, nil).
			Once()
		c.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(CreateResult{RequeueAfter: override}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: override}, res)
	})

	t.Run("RequeueAfter override from Update result wins over the short requeue", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		const override = 11 * time.Second

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{ResourceExists: true, ResourceUpToDate: false}, nil).
			Once()
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{RequeueAfter: override}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: override}, res)
	})

	t.Run("Zero RequeueAfter preserves default cadence on ready and not-ready paths", func(t *testing.T) {
		cases := []struct {
			name     string
			running  bool
			expected time.Duration
		}{
			{name: "ready requeues after PollInterval", running: true, expected: testPollInterval},
			{name: "not ready requeues after short timeout", running: false, expected: requeueTimeout},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
				if tc.running {
					obj.Annotations = map[string]string{instanceIsRunningAnnotation: "true"}
				}

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
					WithObjects(obj).
					Build()
				recorder := record.NewFakeRecorder(10)

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().
					Observe(mock.Anything, mock.Anything).
					Return(Observation{
						ResourceExists:   true,
						ResourceUpToDate: true,
						// RequeueAfter left at its zero value.
					}, nil).
					Once()

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Once()

				r := &Reconciler[*v1alpha1.ClickhouseUser]{
					Controller: Controller{
						Client:          k8sClient,
						Scheme:          scheme,
						Recorder:        recorder,
						DefaultToken:    "default-token",
						KubeVersion:     "v1.30.0",
						OperatorVersion: "v0.0.0-test",
						PollInterval:    testPollInterval,
					},
					newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
					newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
						return c
					},
					newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
				}

				res, err := r.Reconcile(t.Context(), ctrl.Request{
					NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
				})

				require.NoError(t, err)
				require.Equal(t, ctrl.Result{RequeueAfter: tc.expected}, res)
			})
		}
	})

	t.Run("PruneSecretKeys controls stale keys in the connection secret", func(t *testing.T) {
		cases := []struct {
			name     string
			prune    bool
			expected map[string][]byte
		}{
			{
				name:     "prune removes keys absent from details",
				prune:    true,
				expected: map[string][]byte{"FOO": []byte("foo")},
			},
			{
				name:     "default merge keeps existing keys",
				prune:    false,
				expected: map[string][]byte{"FOO": []byte("foo"), "STALE": []byte("old")},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
				// Connection secret from a previous publish with a key that is no longer produced.
				staleSecret := &corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: obj.Name, Namespace: obj.Namespace},
					Data:       map[string][]byte{"FOO": []byte("old"), "STALE": []byte("old")},
				}

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
					WithObjects(obj, staleSecret).
					Build()
				recorder := record.NewFakeRecorder(10)

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().
					Observe(mock.Anything, mock.Anything).
					Return(Observation{
						ResourceExists:   true,
						ResourceUpToDate: true,
						SecretDetails:    map[string]string{"FOO": "foo"},
						PruneSecretKeys:  tc.prune,
					}, nil).
					Once()

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Once()

				r := &Reconciler[*v1alpha1.ClickhouseUser]{
					Controller: Controller{
						Client:          k8sClient,
						Scheme:          scheme,
						Recorder:        recorder,
						DefaultToken:    "default-token",
						KubeVersion:     "v1.30.0",
						OperatorVersion: "v0.0.0-test",
						PollInterval:    testPollInterval,
					},
					newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
					newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
						return c
					},
					newObj:    func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
					newSecret: newSecret,
				}

				_, err := r.Reconcile(t.Context(), ctrl.Request{
					NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
				})
				require.NoError(t, err)

				got := &corev1.Secret{}
				require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
				require.Equal(t, tc.expected, got.Data)
			})
		}
	})

	t.Run("Clears stale Error condition on successful reconcile", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Annotations = map[string]string{instanceIsRunningAnnotation: "true"}
		// A leftover Error condition from a previous failed attempt that must be cleared once reconciliation succeeds.
		meta.SetStatusCondition(obj.Conditions(), getErrorCondition(errConditionPreconditions, assert.AnError))

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Observe(mock.Anything, mock.Anything).
			Return(Observation{
				ResourceExists:   true,
				ResourceUpToDate: true,
			}, nil).
			Once()

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
				PollInterval:    testPollInterval,
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
			newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		res, err := r.Reconcile(t.Context(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
		})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Nil(t, meta.FindStatusCondition(*got.Conditions(), ConditionTypeError), "stale Error condition must be cleared on success")
	})

	t.Run("Drops a conflicting status write but returns other write errors", func(t *testing.T) {
		conflict := apierrors.NewConflict(
			schema.GroupResource{Group: v1alpha1.GroupVersion.Group, Resource: "clickhouseusers"},
			"test-user",
			assert.AnError,
		)

		cases := []struct {
			name     string
			writeErr error
			wantErr  error
		}{
			{name: "conflict", writeErr: conflict},
			{name: "other error", writeErr: assert.AnError, wantErr: assert.AnError},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
					WithObjects(obj).
					WithInterceptorFuncs(interceptor.Funcs{
						SubResourceUpdate: func(context.Context, crclient.Client, string, crclient.Object, ...crclient.SubResourceUpdateOption) error {
							return tc.writeErr
						},
					}).
					Build()

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().Observe(mock.Anything, mock.Anything).Return(Observation{}, nil).Once()
				c.EXPECT().Create(mock.Anything, mock.Anything).Return(CreateResult{}, nil).Once()

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Once()

				r := &Reconciler[*v1alpha1.ClickhouseUser]{
					Controller: Controller{
						Client:          k8sClient,
						Scheme:          scheme,
						Recorder:        record.NewFakeRecorder(10),
						DefaultToken:    "default-token",
						KubeVersion:     "v1.30.0",
						OperatorVersion: "v0.0.0-test",
						PollInterval:    testPollInterval,
					},
					newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
					newController: func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
						return c
					},
					newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
				}

				res, err := r.Reconcile(t.Context(), ctrl.Request{
					NamespacedName: types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace},
				})

				require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
				if tc.wantErr == nil {
					require.NoError(t, err)
				} else {
					require.ErrorIs(t, err, tc.wantErr)
				}
			})
		}
	})
}

func TestReconciler_pollRequeue(t *testing.T) {
	t.Parallel()

	t.Run("default jitter stays within +10% of the poll interval", func(t *testing.T) {
		r := newManagedReconciler[v1alpha1.ClickhouseUser, *v1alpha1.ClickhouseUser](
			Controller{PollInterval: testPollInterval}, nil, nil,
		)
		for range 100 {
			res := r.pollRequeue()
			require.GreaterOrEqual(t, res.RequeueAfter, testPollInterval)
			require.LessOrEqual(t, res.RequeueAfter, testPollInterval+testPollInterval/10)
		}
	})

	t.Run("nil jitter returns the exact poll interval", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{Controller: Controller{PollInterval: testPollInterval}}
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, r.pollRequeue())
	})
}

func TestReconciler_ensureFinalizer(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("No-op when instance deletion finalizer is already present", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(context.Context, crclient.WithWatch, crclient.Object, crclient.Patch, ...crclient.PatchOption) error {
					t.Fatal("Patch should not be called when finalizer is already present")
					return nil
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
		}

		require.NoError(t, r.ensureFinalizer(t.Context(), obj))
		require.Empty(t, recorderEvents(recorder))
	})

	t.Run("Persists instance deletion finalizer and emits event", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		// A typed Update would re-encode the spec and drop empty omitempty values (tags: {}).
		var patchType types.PatchType
		var patchBody map[string]any
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					patchType = patch.Type()
					data, err := patch.Data(o)
					require.NoError(t, err)
					require.NoError(t, json.Unmarshal(data, &patchBody))
					return c.Patch(ctx, o, patch, opts...)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
		}

		// The fake client bumps obj's resourceVersion on success; the patch carries the one it read.
		readResourceVersion := obj.ResourceVersion
		require.NoError(t, r.ensureFinalizer(t.Context(), obj))

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Contains(t, got.Finalizers, instanceDeletionFinalizer)
		require.Equal(t, []string{
			"Normal InstanceFinalizerAdded instance finalizer added",
		}, recorderEvents(recorder))

		// Merge patch of metadata.finalizers only, guarded by resourceVersion.
		require.Equal(t, types.MergePatchType, patchType)
		require.Equal(t, map[string]any{
			"metadata": map[string]any{
				"resourceVersion": readResourceVersion,
				"finalizers":      []any{instanceDeletionFinalizer},
			},
		}, patchBody)
	})

	t.Run("Returns wrapped error when persisting finalizer fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Patch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					return m.MethodCalled("Patch", ctx, c, o, patch, opts).Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
		}

		err := r.ensureFinalizer(t.Context(), obj)
		require.EqualError(t, err, `persisting finalizer: `+assert.AnError.Error())
		require.Empty(t, recorderEvents(recorder))
	})
}

func TestReconciler_ensureAuthSecretFinalizer(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("No-op when default token is configured", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(authSecret).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(context.Context, crclient.WithWatch, crclient.Object, crclient.Patch, ...crclient.PatchOption) error {
					t.Fatal("Patch should not be called when DefaultToken is configured")
					return nil
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:       k8sClient,
				DefaultToken: "default-token",
			},
		}

		require.NoError(t, r.ensureAuthSecretFinalizer(t.Context(), obj))

		gotSecret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
		require.Empty(t, gotSecret.Finalizers)
	})

	t.Run("No-op when authSecretRef is nil", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(context.Context, crclient.WithWatch, crclient.Object, crclient.Patch, ...crclient.PatchOption) error {
					t.Fatal("Patch should not be called when authSecretRef is nil")
					return nil
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{Client: k8sClient},
		}

		require.NoError(t, r.ensureAuthSecretFinalizer(t.Context(), obj))
	})

	t.Run("No-op when auth Secret finalizer is already present", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)
		authSecret.Finalizers = []string{secretProtectionFinalizer}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(authSecret).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(context.Context, crclient.WithWatch, crclient.Object, crclient.Patch, ...crclient.PatchOption) error {
					t.Fatal("Patch should not be called when auth Secret finalizer is already present")
					return nil
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{Client: k8sClient},
		}

		require.NoError(t, r.ensureAuthSecretFinalizer(t.Context(), obj))

		gotSecret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
		require.Equal(t, []string{secretProtectionFinalizer}, gotSecret.Finalizers)
	})

	t.Run("Persists auth Secret finalizer", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)
		authSecret := newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(authSecret).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{Client: k8sClient},
		}

		require.NoError(t, r.ensureAuthSecretFinalizer(t.Context(), obj))

		gotSecret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: authSecret.Name, Namespace: authSecret.Namespace}, gotSecret))
		require.Equal(t, []string{secretProtectionFinalizer}, gotSecret.Finalizers)
	})

	t.Run("Emits warning and wraps error when auth Secret cannot be fetched", func(t *testing.T) {
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Recorder: recorder,
			},
		}
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)

		err := r.ensureAuthSecretFinalizer(t.Context(), obj)

		errNotFound := apierrors.NewNotFound(schema.GroupResource{Resource: "secrets"}, "aiven-token")
		require.EqualError(t, err, fmt.Sprintf("cannot get secret %q: %s", "aiven-token", errNotFound.Error()))
		require.Equal(t, []string{
			fmt.Sprintf("Warning %s %s", eventUnableToGetAuthSecret, errNotFound.Error()),
		}, recorderEvents(recorder))
	})
}

func TestReconciler_handleObserveError(t *testing.T) {
	t.Parallel()

	t.Run("Requeues when context is canceled", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}
		obj := &v1alpha1.ClickhouseUser{}
		errCanceled := fmt.Errorf("wrapped: %w", context.Canceled)

		res, err := r.handleObserveError(t.Context(), obj, errCanceled)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Preconditions fail when service is powered off", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		inner := fmt.Errorf("%w: %w", errPreconditionNotMet, fmt.Errorf("%w: project/service", errServicePoweredOff))
		res, err := r.handleObserveError(t.Context(), obj, inner)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, res)
		require.Equal(t, []string{"Warning UnableToWaitForPreconditions " + inner.Error()}, recorderEvents(recorder))
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionPreconditions),
				Message: inner.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Requeues when preconditions are not met", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		cause := fmt.Errorf("%w: component \"pg\" with route \"privatelink\" not found", errPreconditionNotMet)
		res, err := r.handleObserveError(t.Context(), obj, cause)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		events := recorderEvents(recorder)
		require.Equal(t, []string{"Normal PreconditionsNotMet " + cause.Error()}, events)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Requeues at the poll interval when an external precondition is not met", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		cause := fmt.Errorf("%w: component \"pg\" with route \"privatelink\" not found", errPreconditionExternal)
		res, err := r.handleObserveError(t.Context(), obj, cause)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: testPollInterval}, res)
		require.Equal(t, []string{"Warning PreconditionsNotMet " + cause.Error()}, recorderEvents(recorder))
		cond := meta.FindStatusCondition(obj.Status.Conditions, ConditionTypeError)
		require.NotNil(t, cond, "an external precondition must be visible in status")
		require.Equal(t, string(errConditionPreconditions), cond.Reason)
		require.Equal(t, cause.Error(), cond.Message)
	})

	t.Run("Requeues on retryable Aiven error", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		aivenErr := NewNotFound("not found")
		res, err := r.handleObserveError(t.Context(), obj, aivenErr)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, []string{"Warning UnableToWaitForPreconditions " + aivenErr.Error()}, recorderEvents(recorder))
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Returns error on non-retryable error", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		origErr := fmt.Errorf("boom")
		res, err := r.handleObserveError(t.Context(), obj, origErr)

		require.EqualError(t, err, `cannot observe the resource: `+origErr.Error())
		require.ErrorIs(t, err, origErr)
		require.Equal(t, ctrl.Result{}, res)
		require.Equal(t, []string{"Warning UnableToWaitForPreconditions " + origErr.Error()}, recorderEvents(recorder))
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionPreconditions),
				Message: origErr.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
	})
}

func TestReconciler_resolveK8sRefs(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("No requeue if an object has no refs", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}

		obj := &v1alpha1.ClickhouseUser{}
		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.NoError(t, err)
		require.False(t, requeue)
	})

	t.Run("No requeue if there are no dependencies", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.PostgreSQL]{}

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgres)
		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.NoError(t, err)
		require.False(t, requeue)
	})

	t.Run("Error if dependency GVK is unknown", func(t *testing.T) {
		scheme := runtime.NewScheme()
		require.NoError(t, clientgoscheme.AddToScheme(scheme))
		// Intentionally do NOT register v1alpha1 types to force Scheme.New to fail.

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Scheme: scheme,
			},
		}

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		gvk := v1alpha1.GroupVersion.WithKind("ProjectVPC")
		_, underlying := scheme.New(gvk)
		require.ErrorContains(t, underlying, `no kind "ProjectVPC" is registered for version "aiven.io/v1alpha1" in scheme`)

		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.EqualError(t, err, fmt.Sprintf("creating %s: %s", gvk, underlying.Error()))
		require.False(t, requeue)
	})

	t.Run("Error if dependency kind is disabled", func(t *testing.T) {
		// No client: the ref is rejected before any Get, so no informer starts for the disabled kind.
		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Scheme:       scheme,
				EnabledKinds: kindSet{"PostgreSQL": true},
			},
		}

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.ErrorIs(t, err, errRefKindDisabled)
		require.ErrorContains(t, err, "enable ProjectVPC")
		require.False(t, requeue)
	})

	t.Run("Error if dependency type is not client.Object", func(t *testing.T) {
		scheme := runtime.NewScheme()
		require.NoError(t, clientgoscheme.AddToScheme(scheme))
		gvk := v1alpha1.GroupVersion.WithKind("ProjectVPC")
		scheme.AddKnownTypeWithName(gvk, &struct{ runtime.Object }{})

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Scheme: scheme,
			},
		}

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.EqualError(t, err, fmt.Sprintf("gvk %s is not client.Object", gvk))
		require.False(t, requeue)
	})

	t.Run("Error if dependency Get returns non-not-found error", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithInterceptorFuncs(interceptor.Funcs{
				Get: func(context.Context, crclient.WithWatch, crclient.ObjectKey, crclient.Object, ...crclient.GetOption) error {
					return errors.New("boom")
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.EqualError(t, err, `getting referenced resource aiven.io/v1alpha1, Kind=ProjectVPC default/test-vpc: boom`)
		require.False(t, requeue)
	})

	t.Run("Requeue if dependency is missing", func(t *testing.T) {
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			Build()

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.NoError(t, err)
		require.True(t, requeue)
	})

	t.Run("No requeue if dependency is ready", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		vpc := newObjectFromYAML[v1alpha1.ProjectVPC](t, yamlProjectVPCReady)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(vpc).
			Build()

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.NoError(t, err)
		require.False(t, requeue)
	})

	t.Run("Requeue if dependency is not ready", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.PostgreSQL](t, yamlPostgresWithRef)
		vpc := newObjectFromYAML[v1alpha1.ProjectVPC](t, yamlProjectVPCNotReady)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(vpc).
			Build()

		r := &Reconciler[*v1alpha1.PostgreSQL]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		requeue, err := r.resolveK8sRefs(t.Context(), obj)

		require.NoError(t, err)
		require.True(t, requeue)
	})
}

func TestReconciler_persistReconcileState(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("No-op when objects are equal", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Status.UUID = "uuid-1"
		orig := obj.DeepCopy()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{}

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)
	})

	t.Run("Ignores conflict when status object is stale", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.SetResourceVersion("1")
		orig := obj.DeepCopy()
		obj.Status.UUID = "uuid-after"

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)
	})

	t.Run("Doesn't overwrite fresh spec when object is stale", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Spec.Project = "fresh-project"

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		latest := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, latest))
		obj.SetResourceVersion(latest.GetResourceVersion())
		orig := obj.DeepCopy()
		obj.Status.UUID = "uuid-after"

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "fresh-project", got.Spec.Project)
		require.Equal(t, "uuid-after", got.Status.UUID)
	})

	t.Run("Patches managed annotations when they change", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Annotations = map[string]string{
			"example.com/unrelated": "fresh",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		obj.Status.UUID = "new-uuid"
		metav1.SetMetaDataAnnotation(&obj.ObjectMeta, processedGenerationAnnotation, "1")
		metav1.SetMetaDataAnnotation(&obj.ObjectMeta, instanceIsRunningAnnotation, "true")

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "new-uuid", got.Status.UUID)
		require.Equal(t, "fresh", got.Annotations["example.com/unrelated"])
		require.Equal(t, "1", got.Annotations[processedGenerationAnnotation])
		require.Equal(t, "true", got.Annotations[instanceIsRunningAnnotation])
	})

	t.Run("Patches unregistered annotations changed during reconcile", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Annotations = map[string]string{
			"example.com/unrelated": "fresh",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		obj.Status.UUID = "new-uuid"
		metav1.SetMetaDataAnnotation(&obj.ObjectMeta, secretSourceUpdatedAnnotation, "123")

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "new-uuid", got.Status.UUID)
		require.Equal(t, "fresh", got.Annotations["example.com/unrelated"])
		require.Equal(t, "123", got.Annotations[secretSourceUpdatedAnnotation])
	})

	t.Run("Preserves extra annotations unknown to local object", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Annotations = map[string]string{
			"example.com/unrelated": "fresh",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		latest := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, latest))

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.SetResourceVersion(latest.GetResourceVersion())
		orig := obj.DeepCopy()
		obj.Status.UUID = "new-uuid"
		metav1.SetMetaDataAnnotation(&obj.ObjectMeta, processedGenerationAnnotation, "1")

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "new-uuid", got.Status.UUID)
		require.Equal(t, "fresh", got.Annotations["example.com/unrelated"])
		require.Equal(t, "1", got.Annotations[processedGenerationAnnotation])
	})

	t.Run("Removes managed annotations when they change", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Annotations = map[string]string{
			"example.com/unrelated":       "fresh",
			processedGenerationAnnotation: "1",
			instanceIsRunningAnnotation:   "true",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		delete(obj.Annotations, processedGenerationAnnotation)
		delete(obj.Annotations, instanceIsRunningAnnotation)
		obj.Status.UUID = "new-uuid"

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "new-uuid", got.Status.UUID)
		require.Equal(t, "fresh", got.Annotations["example.com/unrelated"])
		require.NotContains(t, got.Annotations, processedGenerationAnnotation)
		require.NotContains(t, got.Annotations, instanceIsRunningAnnotation)
	})

	t.Run("Removes unregistered annotations changed during reconcile", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Annotations = map[string]string{
			"example.com/unrelated":       "fresh",
			secretSourceUpdatedAnnotation: "123",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		delete(obj.Annotations, secretSourceUpdatedAnnotation)
		obj.Status.UUID = "new-uuid"

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, "new-uuid", got.Status.UUID)
		require.Equal(t, "fresh", got.Annotations["example.com/unrelated"])
		require.NotContains(t, got.Annotations, secretSourceUpdatedAnnotation)
	})

	t.Run("Updates status when objects differ", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		stored.Status.UUID = "old-uuid"
		stored.Status.Conditions = []metav1.Condition{
			{
				Type:   "Some",
				Status: metav1.ConditionFalse,
				Reason: "Old",
			},
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		obj.Status.UUID = "new-uuid"
		obj.Status.Conditions = []metav1.Condition{
			{
				Type:   "Some",
				Status: metav1.ConditionTrue,
				Reason: "New",
			},
		}

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.NoError(t, err)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))

		require.Equal(t, "new-uuid", got.Status.UUID)
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:   "Some",
				Status: metav1.ConditionTrue,
				Reason: "New",
			},
		}, normalizedConditions(got.Status.Conditions))
	})

	t.Run("Returns error when Status update fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("SubResourceUpdate", mock.Anything, mock.Anything, "status", mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				SubResourceUpdate: func(ctx context.Context, c crclient.Client, subResourceName string, o crclient.Object, opts ...crclient.SubResourceUpdateOption) error {
					args := m.MethodCalled("SubResourceUpdate", ctx, c, subResourceName, o, opts)
					return args.Error(0)
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		orig := obj.DeepCopy()
		obj.Status.UUID = "uuid-after"

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.EqualError(t, err, assert.AnError.Error())
	})

	t.Run("Returns error when managed annotations patch fails", func(t *testing.T) {
		stored := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Patch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(stored).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					data, err := patch.Data(o)
					require.NoError(t, err)

					var payload managedAnnotationsPatchPayload
					require.NoError(t, json.Unmarshal(data, &payload))
					require.Equal(t, o.GetResourceVersion(), payload.Metadata.ResourceVersion)
					require.Equal(t, "1", payload.Metadata.Annotations[processedGenerationAnnotation])

					args := m.MethodCalled("Patch", ctx, c, o, patch, opts)
					return args.Error(0)
				},
			}).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		obj := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: stored.Name, Namespace: stored.Namespace}, obj))
		orig := obj.DeepCopy()
		obj.Status.UUID = "uuid-after"
		metav1.SetMetaDataAnnotation(&obj.ObjectMeta, processedGenerationAnnotation, "1")

		err := r.persistReconcileState(t.Context(), orig, obj)
		require.EqualError(t, err, assert.AnError.Error())
	})
}

func TestReconciler_newAivenClient(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("Propagates error from token resolution", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}
		obj := &v1alpha1.ClickhouseUser{}

		client, err := r.newAivenClient(t.Context(), obj)

		require.ErrorIs(t, err, errNoTokenProvided)
		require.Nil(t, client)
	})

	t.Run("Emits event and wraps error when client creation fails", func(t *testing.T) {
		recorder := record.NewFakeRecorder(10)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").Return((*struct{ avngen.Client })(nil), assert.AnError).Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
		}

		obj := &v1alpha1.ClickhouseUser{}

		client, err := r.newAivenClient(t.Context(), obj)

		require.EqualError(t, err, fmt.Sprintf("cannot initialize aiven generated client: %s", assert.AnError.Error()))
		require.Nil(t, client)
		require.Equal(t, []string{
			"Warning UnableToCreateClient " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Returns client when token resolves and client creation succeeds", func(t *testing.T) {
		cl := avngen.NewMockClient(t)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").Return(cl, nil).Once()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
			},
			newAivenGeneratedClient: mockNewAivenGeneratedClient(m),
		}

		obj := &v1alpha1.ClickhouseUser{}

		client, err := r.newAivenClient(t.Context(), obj)

		require.NoError(t, err)
		require.Equal(t, cl, client)
	})
}

func TestReconciler_resolveToken(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("Uses default token when configured", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				DefaultToken: "default-token",
			},
		}

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)

		token, err := r.resolveToken(t.Context(), obj)

		require.NoError(t, err)
		require.Equal(t, "default-token", token)
	})

	t.Run("Errors when no default token and authSecretRef is nil", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		token, err := r.resolveToken(t.Context(), obj)

		require.Empty(t, token)
		require.ErrorIs(t, err, errNoTokenProvided)
	})

	t.Run("Emits warning and wraps error when auth secret cannot be fetched", func(t *testing.T) {
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Recorder: recorder,
			},
		}

		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)

		token, err := r.resolveToken(t.Context(), obj)

		errNotFound := apierrors.NewNotFound(schema.GroupResource{Resource: "secrets"}, "aiven-token")
		require.EqualError(t, err, fmt.Sprintf("cannot get secret %q: %s", "aiven-token", errNotFound.Error()))
		require.Empty(t, token)
		require.Equal(t, []string{
			fmt.Sprintf("Warning %s %s", eventUnableToGetAuthSecret, errNotFound.Error()),
		}, recorderEvents(recorder))
	})

	t.Run("Returns token from secret when authSecretRef is set", func(t *testing.T) {
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(newObjectFromYAML[corev1.Secret](t, yamlAuthSecret)).
			Build()
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUserWithAuth)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
			},
		}

		token, err := r.resolveToken(t.Context(), obj)

		require.NoError(t, err)
		require.Equal(t, "test-token", token)
	})
}

func TestReconciler_createResource(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("Requeues when preconditions are not met", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Create(mock.Anything, mock.Anything).Return(CreateResult{}, fmt.Errorf("%w: some reason", errPreconditionNotMet)).Once()

		res, err := r.createResource(t.Context(), c, obj)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal CreateOrUpdatedAtAiven about to create instance at aiven",
			"Normal PreconditionsNotMet preconditions are not met: some reason",
		}, recorderEvents(recorder))
	})

	t.Run("Sets error condition and returns error when creation fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Create(mock.Anything, mock.Anything).Return(CreateResult{}, assert.AnError).Once()

		res, err := r.createResource(t.Context(), c, obj)

		require.EqualError(t, err, fmt.Sprintf("unable to create or update instance at aiven: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionCreateOrUpdate),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal CreateOrUpdatedAtAiven about to create instance at aiven",
			"Warning UnableToCreateOrUpdateAtAiven " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Returns error when publishing secret details fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Create: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, opts ...crclient.CreateOption) error {
					args := m.MethodCalled("Create", ctx, c, o, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:       k8sClient,
				Scheme:       scheme,
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
			newSecret: newSecret,
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(CreateResult{SecretDetails: map[string]string{"FOO": "foo"}}, nil).
			Once()

		res, err := r.createResource(t.Context(), c, obj)
		require.EqualError(t, err, fmt.Sprintf("unable to sync connection secret: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)

		secret := &corev1.Secret{}
		err = k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret)
		require.True(t, apierrors.IsNotFound(err))

		// A failed publish revokes readiness: Running goes pending next to the Error condition.
		require.Equal(t, []metav1.Condition{
			{
				Type:    conditionTypeRunning,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: "Connection details are not published",
			},
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
		require.False(t, hasIsRunningAnnotation(obj))
		require.Equal(t, []string{
			"Normal CreateOrUpdatedAtAiven about to create instance at aiven",
			"Normal CreatedOrUpdatedAtAiven instance was created at aiven but may not be running yet",
			"Warning CannotPublishConnectionDetails " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Drops the kept applied stamp after Create", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Generation = 5
		obj.Annotations = map[string]string{appliedGenerationAnnotation: "4"}

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder:     record.NewFakeRecorder(10),
				PollInterval: testPollInterval,
			},
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(CreateResult{}, nil).
			Once()

		_, err := r.createResource(t.Context(), c, obj)
		require.NoError(t, err)
		require.True(t, hasLatestGeneration(obj))
		require.NotContains(t, obj.Annotations, appliedGenerationAnnotation, "lifting the policy must not re-run Update")
	})

	t.Run("Creates remote resource and publishes secrets", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:       k8sClient,
				Scheme:       scheme,
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
			newSecret: newSecret,
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(CreateResult{SecretDetails: map[string]string{"FOO": "foo"}}, nil).
			Once()

		res, err := r.createResource(t.Context(), c, obj)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret))
		require.Equal(t, map[string][]byte{
			"FOO": []byte("foo"),
		}, secret.Data)
		require.True(t, hasLatestGeneration(obj))
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal CreateOrUpdatedAtAiven about to create instance at aiven",
			"Normal CreatedOrUpdatedAtAiven instance was created at aiven but may not be running yet",
		}, recorderEvents(recorder))
	})
}

func TestReconciler_updateResource(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("Not found from Update is reported", func(t *testing.T) {
		errNotFound := NewNotFound("instance not found")
		cases := map[string]struct {
			err            error
			wantErr        string
			wantRes        ctrl.Result
			wantConditions []metav1.Condition
			wantEvent      string
		}{
			"ordinary": {
				err:     errNotFound,
				wantErr: "unable to wait until instance is running: " + errNotFound.Error(),
				wantConditions: []metav1.Condition{{
					Type:    ConditionTypeError,
					Status:  metav1.ConditionUnknown,
					Reason:  string(errConditionCreateOrUpdate),
					Message: errNotFound.Error(),
				}},
				wantEvent: "Warning UnableToWaitForInstanceToBeRunning " + errNotFound.Error(),
			},
			"wrapping errPreconditionNotMet": {
				err:       fmt.Errorf("%w: %w", errPreconditionNotMet, errNotFound),
				wantRes:   ctrl.Result{RequeueAfter: requeueTimeout},
				wantEvent: "Normal PreconditionsNotMet " + errPreconditionNotMet.Error() + ": " + errNotFound.Error(),
			},
			"wrapping errConnInfoSecret": {
				err:     fmt.Errorf("%w: %w", errConnInfoSecret, errNotFound),
				wantErr: "unable to publish connection details: " + errConnInfoSecret.Error() + ": " + errNotFound.Error(),
				wantConditions: []metav1.Condition{
					{
						Type:    conditionTypeRunning,
						Status:  metav1.ConditionUnknown,
						Reason:  string(errConditionConnInfoSecret),
						Message: "Connection details are not published",
					},
					{
						Type:    ConditionTypeError,
						Status:  metav1.ConditionUnknown,
						Reason:  string(errConditionConnInfoSecret),
						Message: errConnInfoSecret.Error() + ": " + errNotFound.Error(),
					},
				},
				wantEvent: "Warning CannotPublishConnectionDetails " + errConnInfoSecret.Error() + ": " + errNotFound.Error(),
			},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
				recorder := record.NewFakeRecorder(10)

				r := &Reconciler[*v1alpha1.ClickhouseUser]{
					Controller: Controller{
						Recorder:     recorder,
						PollInterval: testPollInterval,
					},
				}

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, tc.err).Once()

				res, err := r.updateResource(t.Context(), c, obj, Observation{})

				if tc.wantErr == "" {
					require.NoError(t, err)
				} else {
					require.EqualError(t, err, tc.wantErr)
				}
				require.Equal(t, tc.wantRes, res)
				if tc.wantConditions == nil {
					require.Empty(t, obj.Status.Conditions)
				} else {
					require.Equal(t, tc.wantConditions, normalizedConditions(obj.Status.Conditions))
				}
				require.Equal(t, []string{
					"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
					tc.wantEvent,
				}, recorderEvents(recorder))
			})
		}
	})

	t.Run("Requeues when preconditions are not met", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, fmt.Errorf("%w: some reason", errPreconditionNotMet)).Once()

		res, err := r.updateResource(t.Context(), c, obj, Observation{})

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
			"Normal PreconditionsNotMet preconditions are not met: some reason",
		}, recorderEvents(recorder))
	})

	t.Run("Sets error condition and returns error when update fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, assert.AnError).Once()

		res, err := r.updateResource(t.Context(), c, obj, Observation{})

		require.EqualError(t, err, fmt.Sprintf("unable to wait until instance is running: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)
		require.Equal(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionCreateOrUpdate),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
			"Warning UnableToWaitForInstanceToBeRunning " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Returns conflict without setting error condition", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		conflict := apierrors.NewConflict(
			schema.GroupResource{Group: v1alpha1.GroupVersion.Group, Resource: "clickhouseusers"},
			obj.Name,
			assert.AnError,
		)
		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, conflict).Once()

		res, err := r.updateResource(t.Context(), c, obj, Observation{})

		require.EqualError(t, err, "unable to wait until instance is running: Operation cannot be fulfilled on clickhouseusers.aiven.io \"test-user\": "+assert.AnError.Error())
		require.True(t, apierrors.IsConflict(err))
		require.Equal(t, ctrl.Result{}, res)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Returns error when publishing secret details fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Create: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, opts ...crclient.CreateOption) error {
					args := m.MethodCalled("Create", ctx, c, o, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:       k8sClient,
				Scheme:       scheme,
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
			newSecret: newSecret,
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{SecretDetails: map[string]string{"BAR": "bar"}}, nil).
			Once()

		res, err := r.updateResource(t.Context(), c, obj, Observation{})
		require.EqualError(t, err, fmt.Sprintf("unable to sync connection secret: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)

		secret := &corev1.Secret{}
		err = k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret)
		require.True(t, apierrors.IsNotFound(err))

		// A failed publish revokes readiness: Running goes pending next to the Error condition.
		require.Equal(t, []metav1.Condition{
			{
				Type:    conditionTypeRunning,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: "Connection details are not published",
			},
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
		require.False(t, hasIsRunningAnnotation(obj))
		require.Equal(t, []string{
			"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
			"Warning CannotPublishConnectionDetails " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Updates remote resource and publishes secrets", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:       k8sClient,
				Scheme:       scheme,
				Recorder:     recorder,
				PollInterval: testPollInterval,
			},
			newSecret: newSecret,
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().
			Update(mock.Anything, mock.Anything).
			Return(UpdateResult{SecretDetails: map[string]string{"BAR": "bar"}}, nil).
			Once()

		res, err := r.updateResource(t.Context(), c, obj, Observation{})
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret))
		require.Equal(t, map[string][]byte{
			"BAR": []byte("bar"),
		}, secret.Data)
		require.True(t, hasLatestGeneration(obj))
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal WaitingForInstanceToBeRunning waiting for the instance to be running",
		}, recorderEvents(recorder))
	})

	t.Run("Publishes observed secrets before a failing Update", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: record.NewFakeRecorder(10),
			},
			newSecret: newSecret,
		}

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Update(mock.Anything, mock.Anything).Return(UpdateResult{}, assert.AnError).Once()

		_, err := r.updateResource(t.Context(), c, obj, Observation{SecretDetails: map[string]string{"BAR": "live"}})
		require.ErrorIs(t, err, assert.AnError)

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret))
		require.Equal(t, map[string][]byte{"BAR": []byte("live")}, secret.Data)
	})
}

type testManagedWithoutSecretTarget struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Status struct {
		Conditions []metav1.Condition `json:"conditions,omitempty"`
	}
}

var _ v1alpha1.AivenManagedObject = &testManagedWithoutSecretTarget{}

func (t *testManagedWithoutSecretTarget) DeepCopyObject() runtime.Object {
	panic("not implemented")
}

func (t *testManagedWithoutSecretTarget) AuthSecretRef() *v1alpha1.AuthSecretReference {
	panic("not implemented")
}

func (t *testManagedWithoutSecretTarget) Conditions() *[]metav1.Condition {
	panic("not implemented")
}

func (t *testManagedWithoutSecretTarget) GetObjectMeta() *metav1.ObjectMeta {
	panic("not implemented")
}

func (t *testManagedWithoutSecretTarget) NoSecret() bool {
	return false
}

func TestReconciler_publishSecretDetails(t *testing.T) {
	t.Parallel()
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	t.Run("No-op when details are empty", func(t *testing.T) {
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}
		err := r.publishSecretDetails(t.Context(), nil, nil, false)
		require.NoError(t, err)
	})

	t.Run("Skips secret and emits event when NoSecret is true", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Spec.ConnInfoSecretTargetDisabled = new(true)

		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Recorder: recorder,
			},
		}

		err := r.publishSecretDetails(t.Context(), obj, map[string]string{"FOO": "foo"}, false)

		require.NoError(t, err)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal ConnInfoSecretCreationDisabled connection info secret creation is disabled for this resource, secret won't be changed (check spec.connInfoSecretTargetDisabled)",
		}, recorderEvents(recorder))
	})

	t.Run("Logs warning when object does not implement secret target", func(t *testing.T) {
		obj := &testManagedWithoutSecretTarget{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-object",
				Namespace: "default",
			},
		}

		r := &Reconciler[*testManagedWithoutSecretTarget]{}

		sink := &logRecorderSink{}
		ctx := logr.NewContext(t.Context(), logr.New(sink))

		err := r.publishSecretDetails(ctx, obj, map[string]string{"FOO": "foo"}, false)

		require.NoError(t, err)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Contains(t, sink.logs, "object does not implement conn info secret target, skipping connection secret publish")
	})

	t.Run("Returns error and emits warning when secret sync fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		// Previously-Ready resource: a failed publish must revoke readiness.
		metav1.SetMetaDataAnnotation(obj.GetObjectMeta(), instanceIsRunningAnnotation, "true")

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Create: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, opts ...crclient.CreateOption) error {
					args := m.MethodCalled("Create", ctx, c, o, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newSecret: newSecret,
		}

		err := r.publishSecretDetails(t.Context(), obj, map[string]string{"FOO": "foo"}, false)
		require.EqualError(t, err, fmt.Sprintf("unable to sync connection secret: %s", assert.AnError.Error()))

		secret := &corev1.Secret{}
		err = k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret)
		require.True(t, apierrors.IsNotFound(err))

		// A failed publish revokes readiness: running annotation dropped, Running pending.
		require.Equal(t, []metav1.Condition{
			{
				Type:    conditionTypeRunning,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: "Connection details are not published",
			},
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionConnInfoSecret),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(obj.Status.Conditions))
		require.False(t, hasIsRunningAnnotation(obj))
		require.Equal(t, []string{
			"Warning CannotPublishConnectionDetails " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Creates connection secret with target metadata", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Spec.ConnInfoSecretTarget = v1alpha1.ConnInfoSecretTarget{
			Name: "custom-secret",
			Annotations: map[string]string{
				"foo": "bar",
			},
			Labels: map[string]string{
				"app": "test",
			},
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   k8sClient,
				Scheme:   scheme,
				Recorder: recorder,
			},
			newSecret: newSecret,
		}

		err := r.publishSecretDetails(t.Context(), obj, map[string]string{
			"HOST": "localhost",
			"PORT": "5432",
		}, false)
		require.NoError(t, err)

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: "custom-secret", Namespace: obj.Namespace}, secret))
		require.Equal(t, map[string][]byte{
			"HOST": []byte("localhost"),
			"PORT": []byte("5432"),
		}, secret.Data)
		require.Equal(t, map[string]string{"app": "test"}, secret.Labels)
		require.Equal(t, map[string]string{"foo": "bar"}, secret.Annotations)
		require.True(t, slices.ContainsFunc(secret.OwnerReferences, func(ref metav1.OwnerReference) bool {
			return ref.Name == obj.Name
		}), "secret should have owner reference to ClickhouseUser")

		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Empty(t, recorderEvents(recorder))
	})

	t.Run("Merges Data and StringData from goal secret", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
			newSecret: newSecret,
		}

		m := &mock.Mock{}
		t.Cleanup(func() {
			m.AssertExpectations(t)
		})

		r.newSecret = func(o objWithSecret, details map[string]string, addPrefix bool) *corev1.Secret {
			args := m.MethodCalled("newConnInfoSecret", o, details, addPrefix)
			return args.Get(0).(*corev1.Secret)
		}

		m.On("newConnInfoSecret", mock.Anything, mock.Anything, mock.Anything).Return(&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      obj.Name,
				Namespace: obj.Namespace,
			},
			Data: map[string][]byte{
				"BIN": []byte("bin"),
			},
			StringData: map[string]string{
				"TXT": "txt",
			},
		}).Once()

		require.NoError(t, r.publishSecretDetails(t.Context(), obj, map[string]string{"IGNORED": "ignored"}, false))

		secret := &corev1.Secret{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, secret))
		require.Equal(t, map[string][]byte{
			"BIN": []byte("bin"),
			"TXT": []byte("txt"),
		}, secret.Data)
	})

	t.Run("Known types with conn info secret target don't trigger fallback log", func(t *testing.T) {
		cases := []v1alpha1.AivenManagedObject{
			&v1alpha1.MySQL{},
			&v1alpha1.Project{},
			&v1alpha1.Clickhouse{},
			&v1alpha1.ConnectionPool{},
			&v1alpha1.Flink{},
			&v1alpha1.ServiceUser{},
			&v1alpha1.OpenSearch{},
			&v1alpha1.Kafka{},
			&v1alpha1.Valkey{},
			&v1alpha1.Grafana{},
			&v1alpha1.PostgreSQL{},
			&v1alpha1.ClickhouseUser{},
		}

		for _, obj := range cases {
			typeName := reflect.TypeOf(obj).Elem().Name()

			t.Run(typeName, func(t *testing.T) {
				obj.GetObjectMeta().Name = "test-" + typeName
				obj.GetObjectMeta().Namespace = "default"

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(obj.(crclient.Object)).
					Build()
				events := record.NewFakeRecorder(10)

				sink := &logRecorderSink{}
				logger := logr.New(sink)
				ctx := logr.NewContext(t.Context(), logger)

				r := newTestReconciler(obj, k8sClient, scheme, events)
				require.NoError(t, r.publishSecretDetails(ctx, obj, map[string]string{"FOO": "foo"}, false))

				require.NotContains(t, sink.logs, "object does not implement conn info secret target, skipping connection secret publish")
			})
		}
	})
}

func TestReconciler_reconcileDeletion(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	newDeleteReconciler := func(
		k8sClient crclient.Client,
		recorder *record.FakeRecorder,
		clientFactory func(token, kubeVersion, operatorVersion string) (avngen.Client, error),
		controllerFactory func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser],
	) *Reconciler[*v1alpha1.ClickhouseUser] {
		return &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:          k8sClient,
				Scheme:          scheme,
				Recorder:        recorder,
				DefaultToken:    "default-token",
				KubeVersion:     "v1.30.0",
				OperatorVersion: "v0.0.0-test",
			},
			newAivenGeneratedClient: clientFactory,
			newController:           controllerFactory,
		}
	}

	t.Run("No-op when instance deletion finalizer is missing", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{}

		res, err := r.reconcileDeletion(t.Context(), obj)

		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)
	})

	t.Run("Deletion fails when Aiven client cannot be initialized", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		recorder := record.NewFakeRecorder(10)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return((*struct{ avngen.Client })(nil), assert.AnError).
			Once()

		r := newDeleteReconciler(nil, recorder, mockNewAivenGeneratedClient(m), nil)

		res, err := r.reconcileDeletion(t.Context(), obj)

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, fmt.Sprintf("cannot initialize aiven generated client: %s", assert.AnError.Error()))
		require.Equal(t, []string{
			"Warning UnableToCreateClient " + assert.AnError.Error(),
		}, recorderEvents(recorder))
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
	})

	t.Run("Deletes remote resource and removes finalizer on success", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Once()

		r := newDeleteReconciler(
			k8sClient,
			recorder,
			mockNewAivenGeneratedClient(m),
			func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
		)

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Empty(t, got.Finalizers)
		require.Empty(t, normalizedConditions(got.Status.Conditions))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
			"Normal SuccessfullyDeletedAtAiven instance is gone at aiven now",
		}, recorderEvents(recorder))
	})

	t.Run("Removes finalizer on invalid token error", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()
		recorder := record.NewFakeRecorder(10)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		deleteErr := fmt.Errorf("Invalid token")

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(deleteErr).Once()

		r := newDeleteReconciler(
			k8sClient,
			recorder,
			mockNewAivenGeneratedClient(m),
			func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
		)

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Empty(t, got.Finalizers)
		require.Empty(t, normalizedConditions(obj.Status.Conditions))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
		}, recorderEvents(recorder))
	})

	t.Run("Persists status for delete errors", func(t *testing.T) {
		errDeps := fmt.Errorf("%w: underlying error", v1alpha1.ErrDeleteDependencies)
		errNotFound := NewNotFound("instance not found")

		cases := []struct {
			name          string
			deletionError error
			result        ctrl.Result
			err           string
			events        []string
		}{
			{
				name:          "dependencies",
				deletionError: errDeps,
				result:        ctrl.Result{RequeueAfter: requeueTimeout},
				events: []string{
					"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
				},
			},
			{
				name:          "not found",
				deletionError: errNotFound,
				err:           "unable to delete instance at Aiven: " + errNotFound.Error(),
				events: []string{
					"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
					"Warning UnableToDeleteAtAiven " + errNotFound.Error(),
				},
			},
			{
				name:          "server error",
				deletionError: newAivenError(500, "internal error"),
				result:        ctrl.Result{RequeueAfter: requeueTimeout},
				events: []string{
					"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
				obj.Finalizers = []string{instanceDeletionFinalizer}

				recorder := record.NewFakeRecorder(10)

				m := &mock.Mock{}
				t.Cleanup(func() { m.AssertExpectations(t) })
				m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
					Return(avngen.NewMockClient(t), nil).
					Once()

				c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
				c.EXPECT().Delete(mock.Anything, mock.Anything).Return(tc.deletionError).Once()

				k8sClient := fake.NewClientBuilder().
					WithScheme(scheme).
					WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
					WithObjects(obj).
					Build()

				r := newDeleteReconciler(
					k8sClient,
					recorder,
					mockNewAivenGeneratedClient(m),
					func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
						return c
					},
				)

				res, err := r.reconcileDeletion(t.Context(), obj)
				require.Equal(t, tc.result, res)
				if tc.err == "" {
					require.NoError(t, err)
				} else {
					require.EqualError(t, err, tc.err)
				}

				got := &v1alpha1.ClickhouseUser{}
				require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
				require.Equal(t, []string{instanceDeletionFinalizer}, got.Finalizers)
				require.ElementsMatch(t, []metav1.Condition{
					{
						Type:    ConditionTypeError,
						Status:  metav1.ConditionUnknown,
						Reason:  string(errConditionDelete),
						Message: tc.deletionError.Error(),
					},
				}, normalizedConditions(got.Status.Conditions))
				require.Equal(t, tc.events, recorderEvents(recorder))
			})
		}
	})

	t.Run("Requeues without error when the status write conflicts", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		// The dependencies path sets an Error condition, so the conflicting write is actually attempted.
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(v1alpha1.ErrDeleteDependencies).Once()

		writes := 0
		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				SubResourceUpdate: func(context.Context, crclient.Client, string, crclient.Object, ...crclient.SubResourceUpdateOption) error {
					writes++
					return apierrors.NewConflict(
						schema.GroupResource{Group: v1alpha1.GroupVersion.Group, Resource: "clickhouseusers"},
						obj.Name,
						assert.AnError,
					)
				},
			}).
			Build()

		r := newDeleteReconciler(
			k8sClient,
			record.NewFakeRecorder(10),
			mockNewAivenGeneratedClient(m),
			func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
		)

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{RequeueAfter: requeueTimeout}, res)
		require.Equal(t, 1, writes)
	})

	t.Run("Returns error for generic delete failures", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		recorder := record.NewFakeRecorder(10)

		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(assert.AnError).Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()

		r := newDeleteReconciler(
			k8sClient,
			recorder,
			mockNewAivenGeneratedClient(m),
			func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
		)

		res, err := r.reconcileDeletion(t.Context(), obj)

		require.Equal(t, ctrl.Result{}, res)
		require.EqualError(t, err, `unable to delete instance: `+assert.AnError.Error())
		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, []string{instanceDeletionFinalizer}, got.Finalizers)
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionDelete),
				Message: assert.AnError.Error(),
			},
		}, normalizedConditions(got.Status.Conditions))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
			"Warning UnableToDelete " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})

	t.Run("Skips remote deletion when deletion policy is Orphan", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}
		obj.Annotations = map[string]string{
			deletionPolicyAnnotation: deletionPolicyOrphan,
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{Controller: Controller{Client: k8sClient}}

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.NoError(t, err)
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Empty(t, got.Finalizers)
		require.Empty(t, normalizedConditions(got.Status.Conditions))
	})

	t.Run("Returns error when deletion policy is invalid", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}
		obj.Annotations = map[string]string{
			deletionPolicyAnnotation: "invalid",
		}

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithStatusSubresource(&v1alpha1.ClickhouseUser{}).
			WithObjects(obj).
			Build()

		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client: k8sClient,
				Scheme: scheme,
			},
		}

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.EqualError(t, err, `unable to delete instance: invalid deletion policy "invalid", only "Orphan" is allowed`)
		require.Equal(t, ctrl.Result{}, res)
		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.ElementsMatch(t, []metav1.Condition{
			{
				Type:    ConditionTypeError,
				Status:  metav1.ConditionUnknown,
				Reason:  string(errConditionDelete),
				Message: `invalid deletion policy "invalid", only "Orphan" is allowed`,
			},
		}, normalizedConditions(got.Status.Conditions))
	})

	t.Run("Returns error when removing finalizer fails", func(t *testing.T) {
		obj := newObjectFromYAML[v1alpha1.ClickhouseUser](t, yamlClickhouseUser)
		obj.Finalizers = []string{instanceDeletionFinalizer}

		// Intercept Patch calls to simulate a failure when removing the finalizer.
		m := &mock.Mock{}
		t.Cleanup(func() { m.AssertExpectations(t) })
		m.On("Patch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(assert.AnError).Once()
		m.On("newAivenGeneratedClient", "default-token", "v1.30.0", "v0.0.0-test").
			Return(avngen.NewMockClient(t), nil).
			Once()

		k8sClient := fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(obj).
			WithInterceptorFuncs(interceptor.Funcs{
				Patch: func(ctx context.Context, c crclient.WithWatch, o crclient.Object, patch crclient.Patch, opts ...crclient.PatchOption) error {
					args := m.MethodCalled("Patch", ctx, c, o, patch, opts)
					return args.Error(0)
				},
			}).
			Build()
		recorder := record.NewFakeRecorder(10)

		c := NewMockAivenController[*v1alpha1.ClickhouseUser](t)
		c.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Once()

		r := newDeleteReconciler(
			k8sClient,
			recorder,
			mockNewAivenGeneratedClient(m),
			func(avngen.Client) AivenController[*v1alpha1.ClickhouseUser] {
				return c
			},
		)

		res, err := r.reconcileDeletion(t.Context(), obj)
		require.EqualError(t, err, fmt.Sprintf("unable to remove finalizer: %s", assert.AnError.Error()))
		require.Equal(t, ctrl.Result{}, res)

		got := &v1alpha1.ClickhouseUser{}
		require.NoError(t, k8sClient.Get(t.Context(), types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, got))
		require.Equal(t, []string{instanceDeletionFinalizer}, got.Finalizers)
		require.Empty(t, normalizedConditions(got.Status.Conditions))
		require.Equal(t, []string{
			"Normal TryingToDeleteAtAiven trying to delete instance at aiven",
			"Normal SuccessfullyDeletedAtAiven instance is gone at aiven now",
			"Warning UnableToDeleteFinalizer " + assert.AnError.Error(),
		}, recorderEvents(recorder))
	})
}

func TestReconciler_SetupWithManager(t *testing.T) {
	t.Parallel()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	cfg := &rest.Config{
		Host: "https://127.0.0.1",
	}

	newManager := func(t *testing.T, restMapper meta.RESTMapper) ctrl.Manager {
		t.Helper()

		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme: scheme,
			Controller: config.Controller{
				SkipNameValidation: new(true),
			},
			Metrics: metricsserver.Options{
				BindAddress: "0",
			},
			HealthProbeBindAddress: "0",
			PprofBindAddress:       "0",
			LeaderElection:         false,
			MapperProvider: func(*rest.Config, *http.Client) (meta.RESTMapper, error) {
				return restMapper, nil
			},
			NewClient: func(*rest.Config, crclient.Options) (crclient.Client, error) {
				return fake.NewClientBuilder().WithScheme(scheme).Build(), nil
			},
		})
		require.NoError(t, err)

		return mgr
	}

	t.Run("Owns Secret for resources with secret target", func(t *testing.T) {
		restMapper := meta.NewDefaultRESTMapper(nil)
		restMapper.Add(corev1.SchemeGroupVersion.WithKind("Secret"), meta.RESTScopeNamespace)
		restMapper.Add(v1alpha1.GroupVersion.WithKind("ClickhouseUser"), meta.RESTScopeNamespace)

		mgr := newManager(t, restMapper)

		recorder := record.NewFakeRecorder(10)
		r := &Reconciler[*v1alpha1.ClickhouseUser]{
			Controller: Controller{
				Client:   mgr.GetClient(),
				Scheme:   mgr.GetScheme(),
				Recorder: recorder,
			},
			newObj: func() *v1alpha1.ClickhouseUser { return &v1alpha1.ClickhouseUser{} },
		}

		err := r.SetupWithManager(mgr)
		require.NoError(t, err)
	})

	t.Run("Doesn't Own Secret for resources without secret target", func(t *testing.T) {
		restMapper := meta.NewDefaultRESTMapper(nil)
		restMapper.Add(v1alpha1.GroupVersion.WithKind("KafkaTopic"), meta.RESTScopeNamespace)

		mgr := newManager(t, restMapper)

		r := &Reconciler[*v1alpha1.KafkaTopic]{
			Controller: Controller{
				Client: mgr.GetClient(),
				Scheme: mgr.GetScheme(),
			},
			newObj: func() *v1alpha1.KafkaTopic { return &v1alpha1.KafkaTopic{} },
		}

		err := r.SetupWithManager(mgr)
		require.NoError(t, err)
	})

	t.Run("Applies controller options when configured", func(t *testing.T) {
		restMapper := meta.NewDefaultRESTMapper(nil)
		restMapper.Add(v1alpha1.GroupVersion.WithKind("KafkaTopic"), meta.RESTScopeNamespace)

		mgr := newManager(t, restMapper)

		r := &Reconciler[*v1alpha1.KafkaTopic]{
			Controller: Controller{
				Client: mgr.GetClient(),
				Scheme: mgr.GetScheme(),
			},
			newObj: func() *v1alpha1.KafkaTopic { return &v1alpha1.KafkaTopic{} },
			options: &ctrlcontroller.Options{
				MaxConcurrentReconciles: 2,
			},
		}

		err := r.SetupWithManager(mgr)
		require.NoError(t, err)
	})

	t.Run("Returns error when indexer registration fails", func(t *testing.T) {
		restMapper := meta.NewDefaultRESTMapper(nil)
		mgr := newManager(t, restMapper)
		called := false

		r := (&Reconciler[*v1alpha1.KafkaTopic]{
			Controller: Controller{
				Client: mgr.GetClient(),
				Scheme: mgr.GetScheme(),
			},
		}).WithIndexes(func(context.Context, ctrl.Manager) error {
			called = true
			return assert.AnError
		})

		err := r.SetupWithManager(mgr)
		require.EqualError(t, err, "registering field indexer: "+assert.AnError.Error())
		require.True(t, called)
	})

	t.Run("Applies configured watches", func(t *testing.T) {
		restMapper := meta.NewDefaultRESTMapper(nil)
		restMapper.Add(v1alpha1.GroupVersion.WithKind("KafkaTopic"), meta.RESTScopeNamespace)

		mgr := newManager(t, restMapper)
		calls := 0

		r := (&Reconciler[*v1alpha1.KafkaTopic]{
			Controller: Controller{
				Client: mgr.GetClient(),
				Scheme: mgr.GetScheme(),
			},
			newObj: func() *v1alpha1.KafkaTopic { return &v1alpha1.KafkaTopic{} },
		}).WithWatches(func(b *builder.Builder) *builder.Builder {
			calls++
			return b
		})

		err := r.SetupWithManager(mgr)
		require.NoError(t, err)
		require.Equal(t, 1, calls)
	})
}
