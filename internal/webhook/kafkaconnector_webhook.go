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
var kafkaconnectorlog = logf.Log.WithName("kafkaconnector-resource")

func SetupKafkaConnectorWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.KafkaConnector{}).
		WithDefaulter(&KafkaConnectorWebhook{}).
		WithValidator(&KafkaConnectorWebhook{}).
		Complete()
}

type KafkaConnectorWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-kafkaconnector,mutating=true,failurePolicy=fail,groups=aiven.io,resources=kafkaconnectors,verbs=create;update,versions=v1alpha1,name=mkafkaconnector.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.KafkaConnector] = &KafkaConnectorWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *KafkaConnectorWebhook) Default(_ context.Context, in *v1alpha1.KafkaConnector) error {
	kafkaconnectorlog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-kafkaconnector,mutating=false,failurePolicy=fail,groups=aiven.io,resources=kafkaconnectors,versions=v1alpha1,name=vkafkaconnector.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.KafkaConnector] = &KafkaConnectorWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectorWebhook) ValidateCreate(_ context.Context, in *v1alpha1.KafkaConnector) (admission.Warnings, error) {
	kafkaconnectorlog.Info("validate create", "name", in.Name)

	return nil, nil
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectorWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.KafkaConnector) (admission.Warnings, error) {
	kafkaconnectorlog.Info("validate update", "name", in.Name)

	return nil, nil
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectorWebhook) ValidateDelete(_ context.Context, in *v1alpha1.KafkaConnector) (admission.Warnings, error) {
	kafkaconnectorlog.Info("validate delete", "name", in.Name)

	return nil, nil
}
