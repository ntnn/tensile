package openwrt

import (
	"testing"

	"github.com/ntnn/tensile"
	"github.com/stretchr/testify/require"
)

func TestUCISection_Validate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		section UCISection
		wantErr bool
	}{
		"valid": {
			section: UCISection{Config: "c", Section: "s", Type: "t"},
		},
		"valid absent without type": {
			section: UCISection{Config: "c", Section: "s", State: tensile.Absent},
		},
		"missing config": {
			section: UCISection{Section: "s", Type: "t"},
			wantErr: true,
		},
		"missing section": {
			section: UCISection{Config: "c", Type: "t"},
			wantErr: true,
		},
		"missing type": {
			section: UCISection{Config: "c", Section: "s"},
			wantErr: true,
		},
		"unknown state": {
			section: UCISection{Config: "c", Section: "s", Type: "t", State: "bogus"},
			wantErr: true,
		},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			err := cas.section.Validate(nil)
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
