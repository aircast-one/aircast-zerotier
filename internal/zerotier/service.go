package zerotier

import (
	"context"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const stopWait = 5 * time.Second

func Serve(ctx context.Context, binary, home string, log io.Writer) error {
	if err := os.MkdirAll(home, 0o700); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, binary, home) //nolint:gosec // G204: the ZeroTier program this extension ships with
	cmd.Stdout, cmd.Stderr = log, log
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = stopWait
	return cmd.Run()
}
