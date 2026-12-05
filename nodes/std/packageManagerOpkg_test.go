package std

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpkgInstalled(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		want bool
		in   []byte
	}{
		"installed": {
			want: true,
			in:   []byte("Package: pkg\nStatus: install ok installed\n"),
		},
		"half-installed": {
			in: []byte("Package: pkg\nStatus: install ok half-installed\n"),
		},
		// opkg info answers "unknown ok not-installed" even for an installed
		// package, so a Status line saying so is not an installed package.
		"known in the lists": {
			in: []byte("Package: pkg\nStatus: unknown ok not-installed\n"),
		},
		"record without a Status line": {
			in: []byte("Package: pkg\n"),
		},
		"empty reply": {
			in: []byte(""),
		},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, cas.want, opkgInstalled(cas.in))
		})
	}
}
