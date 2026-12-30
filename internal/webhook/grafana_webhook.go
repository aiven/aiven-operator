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
var grafanalog = logf.Log.WithName("grafana-resource")

func SetupGrafanaWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Grafana{}).
		WithDefaulter(&GrafanaWebhook{}).
		WithValidator(&GrafanaWebhook{}).
		Complete()
}

type GrafanaWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-grafana,mutating=true,failurePolicy=fail,sideEffects=None,groups=aiven.io,resources=grafanas,verbs=create;update,versions=v1alpha1,name=mgrafana.kb.io,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Grafana] = &GrafanaWebhook{}

func (h *GrafanaWebhook) Default(_ context.Context, in *v1alpha1.Grafana) error {
	grafanalog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-grafana,mutating=false,failurePolicy=fail,groups=aiven.io,resources=grafanas,versions=v1alpha1,name=vgrafana.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Grafana] = &GrafanaWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *GrafanaWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Grafana) (admission.Warnings, error) {
	grafanalog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *GrafanaWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Grafana) (admission.Warnings, error) {
	grafanalog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *GrafanaWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Grafana) (admission.Warnings, error) {
	grafanalog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Grafana service, termination protection is on")
	}

	return nil, nil
}
