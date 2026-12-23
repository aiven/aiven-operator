package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyCRDs(t *testing.T) {
	t.Run("every CRD gets the Helm keep policy", func(t *testing.T) {
		crdCharts := t.TempDir()
		require.NoError(t, copyCRDs("../..", crdCharts))

		files, err := filepath.Glob(filepath.Join(crdCharts, crdDestinationDir, "*.yaml"))
		require.NoError(t, err)
		require.NotEmpty(t, files)
		for _, f := range files {
			b, err := os.ReadFile(f)
			require.NoError(t, err)

			var crd struct {
				Kind     string `yaml:"kind"`
				Metadata struct {
					Annotations map[string]string `yaml:"annotations"`
				} `yaml:"metadata"`
			}
			require.NoError(t, yaml.Unmarshal(b, &crd), f)
			assert.Equal(t, "CustomResourceDefinition", crd.Kind, f)
			assert.Equal(t, "keep", crd.Metadata.Annotations["helm.sh/resource-policy"], f)
		}
	})

	t.Run("a template whose CRD left the source is not rewritten", func(t *testing.T) {
		crdCharts := t.TempDir()
		require.NoError(t, copyCRDs("../..", crdCharts))
		stale := filepath.Join(crdCharts, crdDestinationDir, "aiven.io_kafkas.yaml")
		before, err := os.ReadFile(stale)
		require.NoError(t, err)

		operatorPath := t.TempDir()
		src := filepath.Join(operatorPath, crdSourceDir)
		require.NoError(t, os.MkdirAll(src, 0o755))
		b, err := os.ReadFile(filepath.Join("../..", crdSourceDir, "aiven.io_kafkatopics.yaml"))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(src, "aiven.io_kafkatopics.yaml"), b, 0o644))

		require.NoError(t, copyCRDs(operatorPath, crdCharts))
		after, err := os.ReadFile(stale)
		require.NoError(t, err)
		assert.Equal(t, string(before), string(after))
	})

	t.Run("a CRD without metadata annotations fails", func(t *testing.T) {
		operatorPath := t.TempDir()
		src := filepath.Join(operatorPath, crdSourceDir)
		require.NoError(t, os.MkdirAll(src, 0o755))
		crd := "---\napiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: foos.aiven.io\n"
		require.NoError(t, os.WriteFile(filepath.Join(src, "aiven.io_foos.yaml"), []byte(crd), 0o644))

		err := copyCRDs(operatorPath, t.TempDir())
		assert.ErrorContains(t, err, "aiven.io_foos.yaml: no metadata.annotations block")
	})
}
