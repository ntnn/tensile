package e2e

import (
	"testing"

	"github.com/ntnn/tensile/test/e2e/framework"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackageApt(t *testing.T) {
	t.Parallel()

	env := framework.SharedContainer(t, framework.SystemdDebian, framework.Scenario{Name: "packageapt"})

	// a fresh image ships empty lists, apt knows nothing until they are fetched
	exit, out := env.Exec(t, "apt-get", "update")
	require.Zero(t, exit, out)

	// removal target for the scenario
	exit, out = env.Exec(t, "apt-get", "install", "-y", "--no-install-recommends", "jq")
	require.Zero(t, exit, out)

	// pre-state: coreutils installed, tree, hello and strace not
	exit, out = env.Exec(t, "dpkg-query", "-W", "coreutils")
	require.Zero(t, exit, "coreutils must be preinstalled: %s", out)

	for _, pkg := range []string{"tree", "hello", "strace"} {
		exit, out = env.Exec(t, "dpkg-query", "-W", pkg)
		require.NotZero(t, exit, pkg+" must not be installed before the run: %s", out)
	}

	exit, out = env.RunScenario(t)
	require.Zero(t, exit, out)

	exit, out = env.Exec(t, "dpkg-query", "-W", "coreutils")
	assert.Zero(t, exit, "coreutils must stay installed: %s", out)

	for _, pkg := range []string{"tree", "hello"} {
		exit, out = env.Exec(t, "dpkg-query", "-W", pkg)
		assert.Zero(t, exit, pkg+" must be installed: %s", out)
	}

	exit, out = env.Exec(t, "dpkg-query", "-W", "jq")
	assert.NotZero(t, exit, "jq must be removed: %s", out)

	exit, out = env.Exec(t, "dpkg-query", "-W", "strace")
	assert.NotZero(t, exit, "strace must stay absent: %s", out)
}
