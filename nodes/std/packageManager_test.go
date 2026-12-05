package std

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusTripleInstalled(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		want   bool
		triple string
	}{
		"installed": {
			want:   true,
			triple: "install ok installed",
		},
		// a held package is installed: dpkg will not touch it, it is on the
		// system.
		"held": {
			want:   true,
			triple: "hold ok installed",
		},
		"removed, config files left": {
			triple: "deinstall ok config-files",
		},
		"half-configured": {
			triple: "install ok half-configured",
		},
		"half-installed": {
			triple: "install ok half-installed",
		},
		"marked for removal": {
			triple: "unknown ok not-installed",
		},
		"empty reply": {},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, cas.want, statusTripleInstalled(cas.triple))
		})
	}
}
