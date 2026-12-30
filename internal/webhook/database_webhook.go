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
var databaselog = logf.Log.WithName("database-resource")

func SetupDatabaseWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.Database{}).
		WithDefaulter(&DatabaseWebhook{}).
		WithValidator(&DatabaseWebhook{}).
		Complete()
}

type DatabaseWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-database,mutating=true,failurePolicy=fail,groups=aiven.io,resources=databases,verbs=create;update,versions=v1alpha1,name=mdatabase.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.Database] = &DatabaseWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *DatabaseWebhook) Default(_ context.Context, in *v1alpha1.Database) error {
	databaselog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-database,mutating=false,failurePolicy=fail,groups=aiven.io,resources=databases,versions=v1alpha1,name=vdatabase.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.Database] = &DatabaseWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *DatabaseWebhook) ValidateCreate(_ context.Context, in *v1alpha1.Database) (admission.Warnings, error) {
	databaselog.Info("validate create", "name", in.Name)

	return nil, nil
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *DatabaseWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.Database) (admission.Warnings, error) {
	databaselog.Info("validate update", "name", in.Name)

	return nil, nil
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *DatabaseWebhook) ValidateDelete(_ context.Context, in *v1alpha1.Database) (admission.Warnings, error) {
	databaselog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete Database, termination protection is on")
	}
	return nil, nil
}
