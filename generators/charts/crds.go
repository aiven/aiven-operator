package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	cp "github.com/otiai10/copy"
)

const (
	crdSourceDir      = "config/crd/bases/"
	crdDestinationDir = "templates"
)

// crdAnnotations is the annotations block controller-gen writes into every CRD's metadata
var crdAnnotations = []byte("\nmetadata:\n  annotations:\n")

// keepPolicy stops Helm from deleting a CRD, and every resource of its kind, on uninstall or when a chart drops it
var keepPolicy = []byte("    helm.sh/resource-policy: keep\n")

// copyCRDs copies CRDs, like MySQL, Postgres, etc
func copyCRDs(operatorPath, crdCharts string) error {
	srcCRDs := path.Join(operatorPath, crdSourceDir)
	dstCRDs := path.Join(crdCharts, crdDestinationDir)
	err := cp.Copy(srcCRDs, dstCRDs)
	if err != nil {
		return err
	}

	// Fixes only the files just copied: a template left from a removed CRD is already fixed
	return filepath.Walk(srcCRDs, func(srcPath string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcCRDs, srcPath)
		if err != nil {
			return err
		}
		return fixCRD(filepath.Join(dstCRDs, rel), info, nil)
	})
}

// fixCRD escapes "{{" so it's not rendered by the template engine, and adds the Helm keep policy
func fixCRD(filePath string, info fs.FileInfo, err error) error {
	if err != nil {
		return err
	}

	if info.IsDir() {
		return nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	content = bytes.ReplaceAll(content, []byte("`{{"), []byte("{{`{{"))
	content = bytes.ReplaceAll(content, []byte("}}`"), []byte("}}`}}"))
	content, err = addKeepPolicy(content)
	if err != nil {
		return fmt.Errorf("%s: %w", filePath, err)
	}
	return writeFile(filePath, content)
}

// addKeepPolicy adds helm.sh/resource-policy: keep to the CRD's metadata annotations
func addKeepPolicy(content []byte) ([]byte, error) {
	i := bytes.Index(content, crdAnnotations)
	if i < 0 {
		return nil, fmt.Errorf("no metadata.annotations block to add %q to", bytes.TrimSpace(keepPolicy))
	}
	i += len(crdAnnotations)
	return append(content[:i:i], append(keepPolicy, content[i:]...)...), nil
}
