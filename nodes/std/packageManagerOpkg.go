package std

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

var _ PackageManager = (*Opkg)(nil)

func init() {
	RegisterPackageManager("opkg", &Opkg{})
}

// Opkg manages packages through opkg.
type Opkg struct {
	// available reports whether opkg is present.
	available func() bool
}

// Handles implements [PackageManager].
// A package is handled when it is known to the package lists or installed locally.
func (o *Opkg) Handles(ctx context.Context, name string) (bool, error) {
	if !o.isAvailable() {
		return false, nil
	}

	out, err := o.opkg(ctx, "info", name)
	if err != nil {
		return false, fmt.Errorf("opkg info %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	if opkgKnown(out) {
		return true, nil
	}

	out, err = o.opkg(ctx, "status", name)
	if err != nil {
		return false, fmt.Errorf("opkg status %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return opkgKnown(out), nil
}

// Update implements [PackageManager].
func (o *Opkg) Update(ctx context.Context) error {
	if !o.isAvailable() {
		return nil
	}
	out, err := o.opkg(ctx, "update")
	if err != nil {
		return fmt.Errorf("opkg update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Installed implements [PackageManager].
func (o *Opkg) Installed(ctx context.Context, name string) (bool, error) {
	out, err := o.opkg(ctx, "status", name)
	if err != nil {
		return false, fmt.Errorf("opkg status %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return opkgInstalled(out), nil
}

// Install implements [PackageManager].
func (o *Opkg) Install(ctx context.Context, name string) error {
	out, err := o.opkg(ctx, "install", name)
	if err != nil {
		return fmt.Errorf("opkg install %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Remove implements [PackageManager].
func (o *Opkg) Remove(ctx context.Context, name string) error {
	out, err := o.opkg(ctx, "remove", name)
	if err != nil {
		return fmt.Errorf("opkg remove %q: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// opkgKnown reports whether opkg answered with a record for the package.
// opkg reports a name it does not know with empty output and exit code 0.
func opkgKnown(out []byte) bool {
	return len(bytes.TrimSpace(out)) > 0
}

// opkgInstalled reports whether an opkg status record marks the package installed.
// A record without a Status line means opkg does not know the package.
func opkgInstalled(out []byte) bool {
	for line := range strings.Lines(string(out)) {
		status, ok := strings.CutPrefix(strings.TrimSpace(line), "Status:")
		if !ok {
			continue
		}
		return statusTripleInstalled(status)
	}
	return false
}

func (o *Opkg) opkg(ctx context.Context, args ...string) ([]byte, error) {
	//nolint:gosec // args are fixed verbs plus the package name
	return exec.CommandContext(ctx, "opkg", args...).CombinedOutput()
}

func (o *Opkg) isAvailable() bool {
	if o.available != nil {
		return o.available()
	}
	_, err := exec.LookPath("opkg")
	return err == nil
}
