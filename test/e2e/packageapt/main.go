// packageapt installs and removes packages through apt.
package main

import (
	"context"
	"log"

	"github.com/ntnn/tensile"
	"github.com/ntnn/tensile/nodes/std"
	"github.com/ntnn/tensile/pkg/app"
	"github.com/ntnn/tensile/pkg/queue"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	q := queue.New()

	// the lists of a fresh image are empty, without them apt knows
	// nothing that is not installed
	q.Add(&std.PackageManagerUpdate{})

	// already installed, must be a no-op
	preinstalled := &std.Package{Name: "coreutils"}
	// not installed, must be installed
	install := &std.Package{Name: "tree"}
	install2 := &std.Package{Name: "hello"}
	// installed by the test beforehand, must be removed
	remove := &std.Package{Name: "jq", State: tensile.Absent}
	// not installed, must stay absent as a no-op
	absent := &std.Package{Name: "strace", State: tensile.Absent}

	q.Add(preinstalled, install, install2, remove, absent)

	return app.New().Run(ctx, q)
}
