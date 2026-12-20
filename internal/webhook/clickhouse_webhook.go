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
var clickhouselog = logf.Log.WithName("clickhouse-resource")

func SetupClickhouseWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Clickhouse{}).
		WithDefaulter(&ClickhouseWebhook{}).
		WithValidator(&ClickhouseWebhook{}).
		Complete()
}

type ClickhouseWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-clickhouse,mutating=true,failurePolicy=fail,groups=aiven.io,resources=clickhouses,verbs=create;update,versions=v1alpha1,name=mclickhouse.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Clickhouse] = &ClickhouseWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *ClickhouseWebhook) Default(_ context.Context, in *v1alpha1.Clickhouse) error {
	clickhouselog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-clickhouse,mutating=false,failurePolicy=fail,groups=aiven.io,resources=clickhouses,versions=v1alpha1,name=vclickhouse.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Clickhouse] = &ClickhouseWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *ClickhouseWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Clickhouse) (admission.Warnings, error) {
	clickhouselog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *ClickhouseWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Clickhouse) (admission.Warnings, error) {
	clickhouselog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *ClickhouseWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Clickhouse) (admission.Warnings, error) {
	clickhouselog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Clickhouse service, termination protection is on")
	}

	return nil, nil
}
