//go:build linux

package std

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSystemdStatus(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		want    ServiceStatus
		wantErr bool
		props   map[string]string
	}{
		"enabled and active": {
			want:  ServiceStatus{Enabled: true, Active: true},
			props: map[string]string{"LoadState": "loaded", "UnitFileState": "enabled", "ActiveState": "active"},
		},
		"enabled-runtime counts as enabled": {
			want:  ServiceStatus{Enabled: true},
			props: map[string]string{"LoadState": "loaded", "UnitFileState": "enabled-runtime", "ActiveState": "inactive"},
		},
		// a running unit is usually static or indirect, and static is not
		// enabled - starting a unit never enables it.
		"static is not enabled": {
			want:  ServiceStatus{Active: true},
			props: map[string]string{"LoadState": "loaded", "UnitFileState": "static", "ActiveState": "active"},
		},
		"masked is readable but not enabled": {
			props: map[string]string{"LoadState": "masked", "UnitFileState": "masked", "ActiveState": "failed"},
		},
		"unit not found": {
			wantErr: true,
			props:   map[string]string{"LoadState": "not-found", "UnitFileState": "", "ActiveState": "inactive"},
		},
		"unit failed to load": {
			wantErr: true,
			props:   map[string]string{"LoadState": "bad-setting", "UnitFileState": "static", "ActiveState": "inactive"},
		},
		"no properties at all": {
			wantErr: true,
			props:   map[string]string{},
		},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			got, err := systemdStatus("svc", cas.props)
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, cas.want, got)
		})
	}
}
