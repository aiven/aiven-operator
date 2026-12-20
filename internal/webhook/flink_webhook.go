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
var flinklog = logf.Log.WithName("flink-resource")

func SetupFlinkWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Flink{}).
		WithDefaulter(&FlinkWebhook{}).
		WithValidator(&FlinkWebhook{}).
		Complete()
}

type FlinkWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-flink,mutating=true,failurePolicy=fail,sideEffects=None,groups=aiven.io,resources=flinks,verbs=create;update,versions=v1alpha1,name=mflink.kb.io,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Flink] = &FlinkWebhook{}

func (h *FlinkWebhook) Default(_ context.Context, in *v1alpha1.Flink) error {
	flinklog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-flink,mutating=false,failurePolicy=fail,groups=aiven.io,resources=flinks,versions=v1alpha1,name=vflink.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Flink] = &FlinkWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *FlinkWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Flink) (admission.Warnings, error) {
	flinklog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *FlinkWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Flink) (admission.Warnings, error) {
	flinklog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *FlinkWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Flink) (admission.Warnings, error) {
	flinklog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Flink service, termination protection is on")
	}

	return nil, nil
}
