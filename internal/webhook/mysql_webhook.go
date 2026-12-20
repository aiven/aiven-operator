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
var mysqllog = logf.Log.WithName("mysql-resource")

func SetupMySQLWebhook(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &v1alpha1.MySQL{}).
		WithDefaulter(&MySQLWebhook{}).
		WithValidator(&MySQLWebhook{}).
		Complete()
}

type MySQLWebhook struct{}

//+kubebuilder:webhook:path=/mutate-aiven-io-v1alpha1-mysql,mutating=true,failurePolicy=fail,sideEffects=None,groups=aiven.io,resources=mysqls,verbs=create;update,versions=v1alpha1,name=mmysql.kb.io,admissionReviewVersions=v1

var _ admission.Defaulter[*v1alpha1.MySQL] = &MySQLWebhook{}

// Default implements admission.Defaulter so a webhook will be registered for the type
func (h *MySQLWebhook) Default(_ context.Context, in *v1alpha1.MySQL) error {
	mysqllog.Info("default", "name", in.Name)
	return nil
}

//+kubebuilder:webhook:verbs=create;update;delete,path=/validate-aiven-io-v1alpha1-mysql,mutating=false,failurePolicy=fail,groups=aiven.io,resources=mysqls,versions=v1alpha1,name=vmysql.kb.io,sideEffects=none,admissionReviewVersions=v1

var _ admission.Validator[*v1alpha1.MySQL] = &MySQLWebhook{}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type
func (h *MySQLWebhook) ValidateCreate(_ context.Context, in *v1alpha1.MySQL) (admission.Warnings, error) {
	mysqllog.Info("validate create", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type
func (h *MySQLWebhook) ValidateUpdate(_ context.Context, _, in *v1alpha1.MySQL) (admission.Warnings, error) {
	mysqllog.Info("validate update", "name", in.Name)

	return nil, in.Spec.Validate()
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type
func (h *MySQLWebhook) ValidateDelete(_ context.Context, in *v1alpha1.MySQL) (admission.Warnings, error) {
	mysqllog.Info("validate delete", "name", in.Name)

	if in.Spec.TerminationProtection != nil && *in.Spec.TerminationProtection {
		return nil, errors.New("cannot delete MySQL service, termination protection is on")
	}

	return nil, nil
}
