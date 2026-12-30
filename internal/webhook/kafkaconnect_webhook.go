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
var kafkaconnectlog = logf.Log.WithName("kafkaconnect-resource")

func SetupKafkaConnectWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.KafkaConnect{}).
		WithDefaulter(&KafkaConnectWebhook{}).
		WithValidator(&KafkaConnectWebhook{}).
		Complete()
}

type KafkaConnectWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-kafkaconnect,mutating=true,failurePolicy=fail,groups=aiven.io,resources=kafkaconnects,verbs=create;update,versions=v1alpha1,name=mkafkaconnect.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.KafkaConnect] = &KafkaConnectWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *KafkaConnectWebhook) Default(_ context.Context, in *v1alpha1.KafkaConnect) error {
	kafkaconnectlog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-kafkaconnect,mutating=false,failurePolicy=fail,groups=aiven.io,resources=kafkaconnects,versions=v1alpha1,name=vkafkaconnect.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.KafkaConnect] = &KafkaConnectWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectWebhook) ValidateCreate(_ context.Context, in *v1alpha1.KafkaConnect) (admission.Warnings, error) {
	kafkaconnectlog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectWebhook) ValidateUpdate(_ context.Context, old, in *v1alpha1.KafkaConnect) (admission.Warnings, error) {
	kafkaconnectlog.Info("validate update", "name", in.Name)

	if in.Spec.Project != old.Spec.Project {
		return nil, errors.New("cannot update a KafkaConnect service, project field is immutable and cannot be updated")
	}

	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *KafkaConnectWebhook) ValidateDelete(_ context.Context, in *v1alpha1.KafkaConnect) (admission.Warnings, error) {
	kafkaconnectlog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete KafkaConnect service, termination protection is on")
	}

	return nil, nil
}
