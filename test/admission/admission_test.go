package admission

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

func newKafka() *v1alpha1.Kafka {
	kafka := &v1alpha1.Kafka{
		GenerateName: "kafka-",
		Namespace:    metav1.NamespaceDefault,
	}
	kafka.Spec.Project = "my-project"
	kafka.Spec.Plan = "business-4"
	return kafka
}

func TestPoweredDefaultsToTrue(t *testing.T) {
	kafka := newKafka()
	require.Nil(t, kafka.Spec.Powered)
	require.NoError(t, k8sClient.Create(t.Context(), kafka))

	stored := new(v1alpha1.Kafka)
	require.NoError(t, k8sClient.Get(t.Context(), client.ObjectKeyFromObject(kafka), stored))
	require.NotNil(t, stored.Spec.Powered)
	assert.True(t, *stored.Spec.Powered)
}

func TestStatusUpdateRoundTrip(t *testing.T) {
	kafka := newKafka()
	require.NoError(t, k8sClient.Create(t.Context(), kafka))

	want := metav1.Condition{
		Type:               "Running",
		Status:             metav1.ConditionTrue,
		Reason:             "CheckRunning",
		Message:            "Instance is running",
		LastTransitionTime: metav1.NewTime(time.Now().Truncate(time.Second)),
	}
	kafka.Status.State = "RUNNING"
	kafka.Status.Conditions = []metav1.Condition{want}
	kafka.Spec.Plan = "business-8"
	require.NoError(t, k8sClient.Status().Update(t.Context(), kafka))

	stored := new(v1alpha1.Kafka)
	require.NoError(t, k8sClient.Get(t.Context(), client.ObjectKeyFromObject(kafka), stored))
	assert.Equal(t, "business-4", stored.Spec.Plan, "a status update must not change the spec")
	assert.EqualValues(t, "RUNNING", stored.Status.State)
	got := meta.FindStatusCondition(stored.Status.Conditions, "Running")
	require.NotNil(t, got)
	assert.Equal(t, want, *got)
}
