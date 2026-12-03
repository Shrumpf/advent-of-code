// Package shell builds subprocesses that can be cancelled cleanly, including
// any grandchildren (just -> node/cargo/dotnet).
package shell

import (
	"context"
	"os"
	"os/exec"
	"time"
)

// Command returns an exec.Cmd that runs in dir and is killed (with its whole
// process group on unix) when ctx is cancelled.
//
// For non-cancellable contexts (context.Background) the child stays in the
// caller's process group, so Ctrl+C in a plain CLI run still reaches it.
func Command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	cmd.WaitDelay = 3 * time.Second
	if ctx.Done() != nil {
		setProcessGroup(cmd)
	}
	return cmd
}
