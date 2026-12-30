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
var valkeylog = logf.Log.WithName("valkey-resource")

func SetupValkeyWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Valkey{}).
		WithDefaulter(&ValkeyWebhook{}).
		WithValidator(&ValkeyWebhook{}).
		Complete()
}

type ValkeyWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-valkey,mutating=true,failurePolicy=fail,groups=aiven.io,resources=valkeys,verbs=create;update,versions=v1alpha1,name=mvalkey.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Valkey] = &ValkeyWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *ValkeyWebhook) Default(_ context.Context, in *v1alpha1.Valkey) error {
	valkeylog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-valkey,mutating=false,failurePolicy=fail,groups=aiven.io,resources=valkeys,versions=v1alpha1,name=vvalkey.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Valkey] = &ValkeyWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *ValkeyWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Valkey) (admission.Warnings, error) {
	valkeylog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *ValkeyWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Valkey) (admission.Warnings, error) {
	valkeylog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *ValkeyWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Valkey) (admission.Warnings, error) {
	valkeylog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Valkey service, termination protection is on")
	}

	return nil, nil
}
