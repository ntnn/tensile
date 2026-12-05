package std

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var _ PackageManager = (*Apt)(nil)

func init() {
	RegisterPackageManager("apt", &Apt{})
}

// statusInstalled is the dpkg Status field of a fully installed package.
const statusInstalled = "install ok installed"

// Apt manages packages through apt.
type Apt struct {
	// run executes command with args and returns combined output.
	run func(ctx context.Context, command string, args ...string) ([]byte, error)
	// available reports whether apt is present.
	available func() bool
}

// Handles implements [PackageManager].
// A package is handled when it is known to the package lists or installed locally.
func (a *Apt) Handles(ctx context.Context, name string) (bool, error) {
	if !a.isAvailable() {
		return false, nil
	}

	out, err := a.apt(ctx, "apt-cache", "show", name)
	if err == nil {
		return true, nil
	}
	if !unknownPackage(out) {
		return false, fmt.Errorf("apt-cache show %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}

	// installed from a local .deb or left behind by a removed list
	return a.Installed(ctx, name)
}

// Update implements [PackageManager].
func (a *Apt) Update(ctx context.Context) error {
	if !a.isAvailable() {
		return nil
	}
	out, err := a.apt(ctx, "apt-get", "update")
	if err != nil {
		return fmt.Errorf("apt-get update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Installed implements [PackageManager].
func (a *Apt) Installed(ctx context.Context, name string) (bool, error) {
	out, err := a.apt(ctx, "dpkg-query", "-W", "-f=${Status}", name)
	if err == nil {
		return strings.TrimSpace(string(out)) == statusInstalled, nil
	}
	if !unknownPackage(out) {
		return false, fmt.Errorf("dpkg-query %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return false, nil
}

// Install implements [PackageManager].
func (a *Apt) Install(ctx context.Context, name string) error {
	out, err := a.apt(ctx, "apt-get", "install", "--yes", name)
	if err != nil {
		return fmt.Errorf("apt-get install %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Remove implements [PackageManager].
// Config files are kept, purging is a separate, deliberate action.
func (a *Apt) Remove(ctx context.Context, name string) error {
	out, err := a.apt(ctx, "apt-get", "remove", "--yes", name)
	if err != nil {
		return fmt.Errorf("apt-get remove %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// unknownPackage reports the "nothing matches this name" reply of apt-cache
// and dpkg-query, as opposed to a tool failure.
func unknownPackage(out []byte) bool {
	return strings.Contains(strings.ToLower(string(out)), "packages found")
}

// apt runs an apt tool. DEBIAN_FRONTEND keeps debconf and conffile prompts
// from blocking a node that nobody is watching.
func (a *Apt) apt(ctx context.Context, command string, args ...string) ([]byte, error) {
	if a.run != nil {
		return a.run(ctx, command, args...)
	}
	//nolint:gosec // command is a fixed tool name, args are fixed flags plus the package name
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	return cmd.CombinedOutput()
}

func (a *Apt) isAvailable() bool {
	if a.available != nil {
		return a.available()
	}
	_, err := exec.LookPath("apt-get")
	return err == nil
}
