package openwrt

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUCIDeleteAnonymousSections_Validate(t *testing.T) {
	t.Parallel()

	require.NoError(t, (&UCIDeleteAnonymousSections{Config: "c", Type: "t"}).Validate(nil))
	require.Error(t, (&UCIDeleteAnonymousSections{Type: "t"}).Validate(nil))
	require.Error(t, (&UCIDeleteAnonymousSections{Config: "c"}).Validate(nil))
}
