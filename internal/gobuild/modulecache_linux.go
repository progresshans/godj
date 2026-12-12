package gobuild

import (
	"context"
	"os"
)

// Linux retains the private module cache populated by Go's file proxy.
func (ModuleSource) Seed(context.Context, *os.File, string) error { return nil }
