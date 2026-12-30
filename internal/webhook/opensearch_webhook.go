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
var opensearchlog = logf.Log.WithName("opensearch-resource")

func SetupOpenSearchWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.OpenSearch{}).
		WithDefaulter(&OpenSearchWebhook{}).
		WithValidator(&OpenSearchWebhook{}).
		Complete()
}

type OpenSearchWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-opensearch,mutating=true,failurePolicy=fail,groups=aiven.io,resources=opensearches,verbs=create;update,versions=v1alpha1,name=mopensearch.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.OpenSearch] = &OpenSearchWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *OpenSearchWebhook) Default(_ context.Context, in *v1alpha1.OpenSearch) error {
	opensearchlog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-opensearch,mutating=false,failurePolicy=fail,groups=aiven.io,resources=opensearches,versions=v1alpha1,name=vopensearch.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.OpenSearch] = &OpenSearchWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *OpenSearchWebhook) ValidateCreate(_ context.Context, in *v1alpha1.OpenSearch) (admission.Warnings, error) {
	opensearchlog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *OpenSearchWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.OpenSearch) (admission.Warnings, error) {
	opensearchlog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *OpenSearchWebhook) ValidateDelete(_ context.Context, in *v1alpha1.OpenSearch) (admission.Warnings, error) {
	opensearchlog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete OpenSearch service, termination protection is on")
	}

	return nil, nil
}
