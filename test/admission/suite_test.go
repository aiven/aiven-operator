// Package admission tests the generated CRDs against a real API server, without controllers,
// webhooks or Aiven credentials.
package admission

import (
	"fmt"
	"log"
	"os"
	"testing"

	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

var (
	k8sClient client.Client
	// installedCRDs are the CRDs the API server runs with.
	installedCRDs []*apiextensionsv1.CustomResourceDefinition
)

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func run(m *testing.M) (code int, err error) {
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{"../../config/crd/bases"},
		ErrorIfCRDPathMissing: true,
		// Keeps USE_EXISTING_CLUSTER from pointing the suite at a real cluster.
		UseExistingCluster: new(false),
	}
	defer func() {
		if stopErr := env.Stop(); stopErr != nil && err == nil {
			err = fmt.Errorf("stop the API server: %w", stopErr)
		}
	}()

	cfg, err := env.Start()
	if err != nil {
		return 0, fmt.Errorf("start the API server, run the suite with `task test:admission`: %w", err)
	}
	installedCRDs = env.CRDs

	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		return 0, err
	}
	c, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return 0, err
	}
	// Strict, so a misspelled field in a test object is an error instead of being dropped.
	k8sClient = client.WithFieldValidation(c, metav1.FieldValidationStrict)
	return m.Run(), nil
}
