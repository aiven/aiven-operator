// Copyright (c) 2026 Aiven, Helsinki, Finland. https://aiven.io/

package webhook

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

// TestWebhooksDecodeAdmissionRequests sends raw admission requests through the typed handlers.
func TestWebhooksDecodeAdmissionRequests(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1alpha1.AddToScheme(scheme))

	raw := func(t *testing.T, obj runtime.Object) runtime.RawExtension {
		t.Helper()
		b, err := json.Marshal(obj)
		require.NoError(t, err)
		return runtime.RawExtension{Raw: b}
	}
	topic := func(project string, protected bool) *v1alpha1.KafkaTopic {
		in := &v1alpha1.KafkaTopic{}
		in.APIVersion = "aiven.io/v1alpha1"
		in.Kind = "KafkaTopic"
		in.Name = "topic"
		in.Spec.Project = project
		in.Spec.ServiceName = "kafka"
		in.Spec.TerminationProtection = &protected
		return in
	}
	validate := func(t *testing.T, req admissionv1.AdmissionRequest) admission.Response {
		t.Helper()
		return admission.WithValidator(scheme, &KafkaTopicWebhook{}).Handle(t.Context(), admission.Request{AdmissionRequest: req})
	}

	t.Run("create decodes Object", func(t *testing.T) {
		resp := validate(t, admissionv1.AdmissionRequest{Operation: admissionv1.Create, Object: raw(t, topic("p", false))})
		require.True(t, resp.Allowed, resp.Result)
	})

	t.Run("update compares OldObject with Object", func(t *testing.T) {
		resp := validate(t, admissionv1.AdmissionRequest{
			Operation: admissionv1.Update,
			OldObject: raw(t, topic("p", false)),
			Object:    raw(t, topic("other", false)),
		})
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "project field is immutable")
	})

	t.Run("delete decodes OldObject", func(t *testing.T) {
		resp := validate(t, admissionv1.AdmissionRequest{Operation: admissionv1.Delete, OldObject: raw(t, topic("p", true))})
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "termination protection is on")
	})

	t.Run("defaulter patches a missing ConnectionPool poolSize", func(t *testing.T) {
		in := &v1alpha1.ConnectionPool{}
		in.APIVersion = "aiven.io/v1alpha1"
		in.Kind = "ConnectionPool"
		in.Name = "pool"
		resp := admission.WithDefaulter(scheme, &ConnectionPoolWebhook{}).Handle(t.Context(), admission.Request{
			Operation: admissionv1.Create, Object: raw(t, in),
		})
		require.True(t, resp.Allowed, resp.Result)
		var poolSize any
		for _, p := range resp.Patches {
			if p.Path == "/spec/poolSize" {
				poolSize = p.Value
			}
		}
		require.EqualValues(t, 10, poolSize)
	})
}
