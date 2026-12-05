//go:build linux

package std

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcd_Handles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	//nolint:gosec // executable bit is the subject under test
	require.NoError(t, os.WriteFile(filepath.Join(dir, "svc"), []byte("#!/bin/sh\n"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "plain"), []byte(""), 0o600))

	cases := map[string]struct {
		want      bool
		available bool
		name      string
	}{
		"executable script": {want: true, available: true, name: "svc"},
		"not executable":    {available: true, name: "plain"},
		"missing script":    {available: true, name: "nosuch"},
		"not available":     {name: "svc"},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			procd := &Procd{
				available: func() bool { return cas.available },
				dir:       dir,
			}

			got, err := procd.Handles(t.Context(), cas.name)
			require.NoError(t, err)
			assert.Equal(t, cas.want, got)
		})
	}
}
