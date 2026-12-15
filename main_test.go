// Copyright (c) 2024 Aiven, Helsinki, Finland. https://aiven.io/

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

func TestBindLoggerFlags(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantJSON bool
	}{
		{name: "no flags", args: nil, wantJSON: false},
		{name: "development false", args: []string{"--development=false"}, wantJSON: true},
		{name: "zap-devel false", args: []string{"--zap-devel=false"}, wantJSON: true},
		{name: "zap-devel last wins", args: []string{"--development=false", "--zap-devel=true"}, wantJSON: false},
		{name: "development last wins", args: []string{"--zap-devel=true", "--development=false"}, wantJSON: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("test", flag.ContinueOnError)
			opts := bindLoggerFlags(fs)
			require.NoError(t, fs.Parse(tc.args))

			var buf bytes.Buffer
			zap.New(zap.UseFlagOptions(opts), zap.WriteTo(&buf)).Info("hello")

			line := bytes.TrimSpace(buf.Bytes())
			require.NotEmpty(t, line)
			require.Equal(t, tc.wantJSON, json.Valid(line), "log line: %s", line)
		})
	}
}
