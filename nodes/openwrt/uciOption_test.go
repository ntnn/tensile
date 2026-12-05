package openwrt

import (
	"testing"

	"github.com/ntnn/tensile"
	"github.com/stretchr/testify/require"
)

func TestUCIOption_Validate(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		option  UCIOption[string]
		wantErr bool
	}{
		"valid": {
			option: UCIOption[string]{Config: "c", Section: "s", Option: "o"},
		},
		"valid absent": {
			option: UCIOption[string]{Config: "c", Section: "s", Option: "o", State: tensile.Absent},
		},
		"missing config": {
			option:  UCIOption[string]{Section: "s", Option: "o"},
			wantErr: true,
		},
		"missing section": {
			option:  UCIOption[string]{Config: "c", Option: "o"},
			wantErr: true,
		},
		"missing option": {
			option:  UCIOption[string]{Config: "c", Section: "s"},
			wantErr: true,
		},
		"unknown state": {
			option:  UCIOption[string]{Config: "c", Section: "s", Option: "o", State: "bogus"},
			wantErr: true,
		},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			err := cas.option.Validate(nil)
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
