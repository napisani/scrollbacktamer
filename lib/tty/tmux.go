package tty

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type TMux struct {
}

// CaptureError is a failed tmux capture-pane, with what tmux printed about it.
type CaptureError struct {
	Stderr string
	Err    error
}

func (e *CaptureError) Error() string {
	if e.Stderr == "" {
		return fmt.Sprintf("tmux capture-pane: %v", e.Err)
	}
	return fmt.Sprintf("tmux capture-pane: %s: %v", e.Stderr, e.Err)
}

func (e *CaptureError) Unwrap() error { return e.Err }

func (t *TMux) IsInTTY() (bool, error) {
	// get env variable TMUX
	tmuxEnv := os.Getenv("TMUX")
	tmuxPaneEnv := os.Getenv("TMUX_PANE")
	if tmuxEnv == "" || tmuxPaneEnv == "" {
		return false, nil
	}
	return true, nil
}

func (t *TMux) GetScrollbackStream() (io.Reader, error) {
	cmd := exec.Command("tmux", "capture-pane", "-p", "-S", "-", "-e")

	pr, pw := io.Pipe()

	cmd.Stdout = pw
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Start()
	if err != nil {
		return nil, err
	}

	go func() {
		if err := cmd.Wait(); err != nil {
			_ = pw.CloseWithError(&CaptureError{Stderr: strings.TrimSpace(stderr.String()), Err: err})
			return
		}
		_ = pw.Close()
	}()

	return pr, nil
}

func (t *TMux) GetName() string {
	return "tmux"
}
