// Copyright (c) 2024 Aiven, Helsinki, Finland. https://aiven.io/

package webhook

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

// log is for logging in this package.
var serviceintegrationendpointlog = logf.Log.WithName("serviceintegrationendpoint-resource")

func SetupServiceIntegrationEndpointWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.ServiceIntegrationEndpoint{}).
		WithDefaulter(&ServiceIntegrationEndpointWebhook{}).
		WithValidator(&ServiceIntegrationEndpointWebhook{}).
		Complete()
}

type ServiceIntegrationEndpointWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-serviceintegrationendpoint,mutating=true,failurePolicy=fail,groups=aiven.io,resources=serviceintegrationendpoints,verbs=create;update,versions=v1alpha1,name=mserviceintegrationendpoint.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.ServiceIntegrationEndpoint] = &ServiceIntegrationEndpointWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *ServiceIntegrationEndpointWebhook) Default(_ context.Context, in *v1alpha1.ServiceIntegrationEndpoint) error {
	serviceintegrationendpointlog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update,path=/validate-aiven-io-v1alpha1-serviceintegrationendpoint,mutating=false,failurePolicy=fail,groups=aiven.io,resources=serviceintegrationendpoints,versions=v1alpha1,name=vserviceintegrationendpoint.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.ServiceIntegrationEndpoint] = &ServiceIntegrationEndpointWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *ServiceIntegrationEndpointWebhook) ValidateCreate(_ context.Context, in *v1alpha1.ServiceIntegrationEndpoint) (admission.Warnings, error) {
	serviceintegrationendpointlog.Info("validate create", "name", in.Name)

	// We need the validation here only
	_, err := in.GetUserConfig()
	return nil, err
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *ServiceIntegrationEndpointWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.ServiceIntegrationEndpoint) (admission.Warnings, error) {
	serviceintegrationendpointlog.Info("validate update", "name", in.Name)

	// We need the validation here only
	_, err := in.GetUserConfig()
	return nil, err
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *ServiceIntegrationEndpointWebhook) ValidateDelete(_ context.Context, in *v1alpha1.ServiceIntegrationEndpoint) (admission.Warnings, error) {
	serviceintegrationendpointlog.Info("validate delete", "name", in.Name)

	return nil, nil
}
