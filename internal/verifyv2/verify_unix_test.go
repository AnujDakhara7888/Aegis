//go:build darwin || linux

package verifyv2

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestNamedPipesAreRejectedWithoutOpening(t *testing.T) {
	for _, blob := range []bool{false, true} {
		dir, digest := linkedRun(t, []byte("payload"), nil)
		path := filepath.Join(dir, "events-000001.aegislog")
		if blob {
			path = filepath.Join(dir, "blobs", "sha256", digest.String())
		}
		must(t, os.Remove(path))
		must(t, syscall.Mkfifo(path, 0o600))
		// Opening a read-only FIFO would block without a peer. The verifier
		// must reject the type at Lstat, before issuing that open.
		requireFailureUnchanged(t, dir, "run-1", ErrCorrupt)
	}
}
