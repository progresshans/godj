package modcache

import (
	"context"
	"os"
)

// Linux retains the private module cache populated by Go's file proxy.
func (Source) Seed(context.Context, *os.File, string) error { return nil }
