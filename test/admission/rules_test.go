package admission

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/rand"
	"sigs.k8s.io/yaml"

	"github.com/aiven/aiven-operator/api/v1alpha1"
)

// rootPath is how the API server names the whole object in an error.
const rootPath = "<nil>"

// write is the request a rule must reject.
type write int

const (
	onUpdate write = iota
	onCreate
	onStatusUpdate
)

// kindCases holds the CEL rules of one kind.
type kindCases struct {
	// spec is valid and sets every field that a rule makes immutable.
	spec  string
	rules []ruleCase
}

// ruleCase breaks one CEL rule.
type ruleCase struct {
	// path is the schema path of the rule, with [] for list items.
	path    string
	message string
	on      write
	// before adjusts the valid object when the kind's spec does not fit the rule.
	before edit
	// change turns the valid object into the one the rule rejects.
	change edit
}

// ruleKey identifies a CEL rule within a kind.
type ruleKey struct{ path, message string }

type edit func(t *testing.T, obj *unstructured.Unstructured)

func set(path string, value any) edit {
	return func(t *testing.T, obj *unstructured.Unstructured) {
		t.Helper()
		require.NoError(t, unstructured.SetNestedField(obj.Object, value, strings.Split(path, ".")...))
	}
}

func unset(path string) edit {
	return func(t *testing.T, obj *unstructured.Unstructured) {
		t.Helper()
		fields := strings.Split(path, ".")
		_, found, err := unstructured.NestedFieldNoCopy(obj.Object, fields...)
		require.NoError(t, err)
		require.True(t, found, "%s is not set", path)
		unstructured.RemoveNestedField(obj.Object, fields...)
	}
}

func all(edits ...edit) edit {
	return func(t *testing.T, obj *unstructured.Unstructured) {
		t.Helper()
		for _, e := range edits {
			e(t, obj)
		}
	}
}

// TestRules checks that each CEL rule rejects the write that breaks it.
func TestRules(t *testing.T) {
	for kind, cases := range rulesByKind {
		t.Run(kind, func(t *testing.T) {
			t.Run("valid", func(t *testing.T) {
				t.Parallel()
				obj := newObject(t, kind, cases.spec)
				require.NoError(t, k8sClient.Create(t.Context(), obj))
				obj.SetLabels(map[string]string{"changed": "true"})
				require.NoError(t, k8sClient.Update(t.Context(), obj))
			})

			for _, rule := range cases.rules {
				t.Run(rule.path+" "+rule.message, func(t *testing.T) {
					t.Parallel()
					obj := newObject(t, kind, cases.spec)
					if rule.before != nil {
						rule.before(t, obj)
					}
					requireRejected(t, rule, writeChanged(t, rule, obj))
				})
			}
		})
	}
}

// TestEveryRuleHasACase compares the rules in the installed CRDs with the ones TestRules covers.
func TestEveryRuleHasACase(t *testing.T) {
	require.NotEmpty(t, installedCRDs)
	for _, crd := range installedCRDs {
		kind := crd.Spec.Names.Kind
		for _, version := range crd.Spec.Versions {
			t.Run(kind+"/"+version.Name, func(t *testing.T) {
				require.Equal(t, v1alpha1.GroupVersion.Version, version.Name, "TestRules writes no other version")
				require.Contains(t, rulesByKind, kind, "add the kind to rulesByKind")

				covered := make(map[ruleKey]bool)
				for _, rule := range rulesByKind[kind].rules {
					covered[ruleKey{rule.path, rule.message}] = true
				}

				installed := make(map[ruleKey]bool)
				walkRules("", version.Schema.OpenAPIV3Schema, func(path string, rule apiextensionsv1.ValidationRule) {
					key := ruleKey{path, rule.Message}
					assert.False(t, installed[key], "two rules share path %s and message %q, a case cannot tell them apart", path, rule.Message)
					assert.True(t, covered[key], "no case for the rule at %s: %s (message %q)", path, rule.Rule, rule.Message)
					installed[key] = true
				})
				for key := range covered {
					assert.True(t, installed[key], "the CRD has no rule at %s with message %q", key.path, key.message)
				}
			})
		}
	}
}

func newObject(t *testing.T, kind, spec string) *unstructured.Unstructured {
	t.Helper()
	content := make(map[string]any)
	require.NoError(t, yaml.UnmarshalStrict([]byte(spec), &content))

	obj := &unstructured.Unstructured{Object: map[string]any{"spec": content}}
	obj.SetGroupVersionKind(v1alpha1.GroupVersion.WithKind(kind))
	obj.SetNamespace(metav1.NamespaceDefault)
	obj.SetName(strings.ToLower(kind) + "-" + rand.String(10))
	return obj
}

// writeChanged applies the change of the rule to a valid object and returns the error of the write.
func writeChanged(t *testing.T, rule ruleCase, obj *unstructured.Unstructured) error {
	t.Helper()
	if rule.on == onCreate {
		rule.change(t, obj)
		return k8sClient.Create(t.Context(), obj)
	}

	require.NoError(t, k8sClient.Create(t.Context(), obj))
	rule.change(t, obj)
	if rule.on == onStatusUpdate {
		return k8sClient.Status().Update(t.Context(), obj)
	}
	return k8sClient.Update(t.Context(), obj)
}

var pathIndex = regexp.MustCompile(`\[[^\]]*\]`)

func requireRejected(t *testing.T, rule ruleCase, err error) {
	t.Helper()
	require.True(t, apierrors.IsInvalid(err), "got: %v", err)

	var status apierrors.APIStatus
	require.ErrorAs(t, err, &status)
	for _, cause := range status.Status().Details.Causes {
		if pathIndex.ReplaceAllString(cause.Field, "[]") == rule.path && strings.HasSuffix(cause.Message, ": "+rule.message) {
			return
		}
	}
	require.Fail(t, "rejected for another reason", "want %s: %s\ngot: %v", rule.path, rule.message, err)
}

// walkRules visits every CEL rule of a schema.
func walkRules(path string, schema *apiextensionsv1.JSONSchemaProps, visit func(string, apiextensionsv1.ValidationRule)) {
	for _, rule := range schema.XValidations {
		if path == "" {
			visit(rootPath, rule)
			continue
		}
		visit(path, rule)
	}
	for name, property := range schema.Properties {
		walkRules(strings.TrimPrefix(path+"."+name, "."), &property, visit)
	}
	if schema.Items != nil && schema.Items.Schema != nil {
		walkRules(path+"[]", schema.Items.Schema, visit)
	}
	if schema.AdditionalProperties != nil && schema.AdditionalProperties.Schema != nil {
		walkRules(path+"[]", schema.AdditionalProperties.Schema, visit)
	}
}
