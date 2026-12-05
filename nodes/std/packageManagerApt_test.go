package std

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// errAptExit stands in for a non-zero apt tool exit.
var errAptExit = &exec.ExitError{}

// aptResult is a canned apt tool invocation result.
type aptResult struct {
	out []byte
	err error
}

var (
	aptKnownInLists   = aptResult{out: []byte("Package: pkg\nVersion: 1.0-1\n")}
	aptUnknownInLists = aptResult{out: []byte("E: No packages found\n"), err: errAptExit}
	aptFailedRun      = aptResult{out: []byte("boom"), err: errors.New("run failed")}
	aptInstalled      = aptResult{out: []byte("install ok installed\n")}
	aptNotInstalled   = aptResult{out: []byte("deinstall ok config-files\n")}
	aptUnknownLocal   = aptResult{out: []byte("dpkg-query: no packages found matching pkg\n"), err: errAptExit}
)

// aptKey names an apt invocation, e.g. `apt-cache show pkg`.
func aptKey(command string, args ...string) string {
	return strings.Join(append([]string{command}, args...), " ")
}

// aptServe answers apt invocations from results, keyed by [aptKey].
// An unkeyed invocation is a test failure: the node called something else.
func aptServe(results map[string]aptResult) func(context.Context, string, ...string) ([]byte, error) {
	return func(_ context.Context, command string, args ...string) ([]byte, error) {
		result, ok := results[aptKey(command, args...)]
		if !ok {
			return nil, errors.New("unexpected apt invocation: " + aptKey(command, args...))
		}
		return result.out, result.err
	}
}

func aptFake(results map[string]aptResult) *Apt {
	return &Apt{
		available: func() bool { return true },
		run:       aptServe(results),
	}
}

func TestApt_Handles(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		want      bool
		wantErr   bool
		available bool
		results   map[string]aptResult
	}{
		"in the lists": {
			want:      true,
			available: true,
			results:   map[string]aptResult{"apt-cache show pkg": aptKnownInLists},
		},
		"installed without being listed": {
			want:      true,
			available: true,
			results: map[string]aptResult{
				"apt-cache show pkg":             aptUnknownInLists,
				"dpkg-query -W -f=${Status} pkg": aptInstalled,
			},
		},
		"unknown": {
			available: true,
			results: map[string]aptResult{
				"apt-cache show pkg":             aptUnknownInLists,
				"dpkg-query -W -f=${Status} pkg": aptUnknownLocal,
			},
		},
		"apt not available": {},
		"run failure": {
			wantErr:   true,
			available: true,
			results:   map[string]aptResult{"apt-cache show pkg": aptFailedRun},
		},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			apt := &Apt{
				available: func() bool { return cas.available },
				run:       aptServe(cas.results),
			}

			got, err := apt.Handles(t.Context(), "pkg")
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, cas.want, got)
		})
	}
}

func TestApt_Update(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wantErr   bool
		available bool
		result    aptResult
	}{
		"updates":       {available: true},
		"not available": {available: false},
		"run failure":   {wantErr: true, available: true, result: aptFailedRun},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			var gotArgs []string
			apt := &Apt{
				available: func() bool { return cas.available },
				run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
					gotArgs = args
					return cas.result.out, cas.result.err
				},
			}

			err := apt.Update(t.Context())
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if !cas.available {
				assert.Empty(t, gotArgs, "must not call apt when unavailable")
				return
			}
			assert.Equal(t, []string{"update"}, gotArgs)
		})
	}
}

func TestApt_Installed(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		want    bool
		wantErr bool
		result  aptResult
	}{
		"installed":      {want: true, result: aptInstalled},
		"config files":   {result: aptNotInstalled},
		"half-installed": {result: aptResult{out: []byte("install ok half-configured\n")}},
		"unknown":        {result: aptUnknownLocal},
		"run failure":    {wantErr: true, result: aptFailedRun},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			var gotArgs []string
			apt := aptFake(map[string]aptResult{})
			apt.run = func(_ context.Context, _ string, args ...string) ([]byte, error) {
				gotArgs = args
				return cas.result.out, cas.result.err
			}

			got, err := apt.Installed(t.Context(), "pkg")
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, cas.want, got)
			assert.Equal(t, []string{"-W", "-f=${Status}", "pkg"}, gotArgs)
		})
	}
}

func TestApt_Install(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wantErr bool
		result  aptResult
	}{
		"installs": {},
		"failure":  {wantErr: true, result: aptFailedRun},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			var gotArgs []string
			apt := aptFake(map[string]aptResult{})
			apt.run = func(_ context.Context, _ string, args ...string) ([]byte, error) {
				gotArgs = args
				return cas.result.out, cas.result.err
			}

			err := apt.Install(t.Context(), "pkg")
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{"install", "--yes", "pkg"}, gotArgs)
		})
	}
}

func TestApt_Remove(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wantErr bool
		result  aptResult
	}{
		"removes": {},
		"failure": {wantErr: true, result: aptFailedRun},
	}

	for title, cas := range cases {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			var gotArgs []string
			apt := aptFake(map[string]aptResult{})
			apt.run = func(_ context.Context, _ string, args ...string) ([]byte, error) {
				gotArgs = args
				return cas.result.out, cas.result.err
			}

			err := apt.Remove(t.Context(), "pkg")
			if cas.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{"remove", "--yes", "pkg"}, gotArgs)
		})
	}
}
