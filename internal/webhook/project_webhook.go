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
var projectlog = logf.Log.WithName("project-resource")

func SetupProjectWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Project{}).
		WithDefaulter(&ProjectWebhook{}).
		WithValidator(&ProjectWebhook{}).
		Complete()
}

type ProjectWebhook struct{}

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-project,mutating=true,failurePolicy=fail,groups=aiven.io,resources=projects,verbs=create;update,versions=v1alpha1,name=mproject.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Project] = &ProjectWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *ProjectWebhook) Default(_ context.Context, in *v1alpha1.Project) error {
	projectlog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-project,mutating=false,failurePolicy=fail,groups=aiven.io,resources=projects,versions=v1alpha1,name=vproject.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Project] = &ProjectWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *ProjectWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Project) (admission.Warnings, error) {
	projectlog.Info("validate create", "name", in.Name)

	return nil, nil
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *ProjectWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Project) (admission.Warnings, error) {
	projectlog.Info("validate update", "name", in.Name)
	return nil, nil
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *ProjectWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Project) (admission.Warnings, error) {
	projectlog.Info("validate delete", "name", in.Name)

	if in.Spec.AccountID == "" && in.Status.EstimatedBalance != "0.00" {
		return nil, errors.New("project with an open balance cannot be deleted")
	}

	return nil, nil
}
