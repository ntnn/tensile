package std

import (
	"context"
	"strings"
)

// PackageManager queries and changes installed packages.
type PackageManager interface {
	// Handles reports whether this manager handles the package.
	Handles(ctx context.Context, name string) (bool, error)
	// Update refreshes the package lists.
	// It does not upgrade packages.
	// A no-op when the manager is not available or has no way of updating package lists.
	Update(ctx context.Context) error
	// Installed returns whether the package is installed.
	Installed(ctx context.Context, name string) (bool, error)
	// Install installs the package.
	Install(ctx context.Context, name string) error
	// Remove removes the package.
	Remove(ctx context.Context, name string) error
}

var packageManagers = registry[PackageManager]{kind: "package manager"}

// RegisterPackageManager registers a package manager.
// Panics when name is already registered.
func RegisterPackageManager(name string, manager PackageManager) {
	packageManagers.register(name, manager)
}

// PackageManagerByName returns the package manager registered under name.
func PackageManagerByName(name string) (PackageManager, error) {
	return packageManagers.byName(name)
}

// DetectPackageManager returns the last registered package manager
// that handles the named package.
func DetectPackageManager(ctx context.Context, name string) (PackageManager, error) {
	return packageManagers.detect(ctx, name)
}

// statusInstalled is the status word of the "<want> <flag> <status>" triple
// dpkg and opkg both report for a package.
const statusInstalled = "installed"

// statusTripleInstalled reports whether a dpkg or opkg status triple marks the package installed.
// Only the status decides: "hold ok installed" and "deinstall ok installed"
// are installed, "install ok half-configured" is not.
func statusTripleInstalled(triple string) bool {
	fields := strings.Fields(triple)
	return len(fields) > 0 && fields[len(fields)-1] == statusInstalled
}
