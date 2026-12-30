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
var kafkalog = logf.Log.WithName("kafka-resource")

func SetupKafkaWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Kafka{}).
		WithDefaulter(&KafkaWebhook{}).
		WithValidator(&KafkaWebhook{}).
		Complete()
}

type KafkaWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-kafka,mutating=true,failurePolicy=fail,groups=aiven.io,resources=kafkas,verbs=create;update,versions=v1alpha1,name=mkafka.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Kafka] = &KafkaWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *KafkaWebhook) Default(_ context.Context, in *v1alpha1.Kafka) error {
	kafkalog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-kafka,mutating=false,failurePolicy=fail,groups=aiven.io,resources=kafkas,versions=v1alpha1,name=vkafka.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Kafka] = &KafkaWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Kafka) (admission.Warnings, error) {
	kafkalog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Kafka) (admission.Warnings, error) {
	kafkalog.Info("validate update", "name", in.Name)
	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *KafkaWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Kafka) (admission.Warnings, error) {
	kafkalog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Kafka service, termination protection is on")
	}

	return nil, nil
}
