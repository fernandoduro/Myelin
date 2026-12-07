package environment

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const defaultLockWait = 10 * time.Second

var errActionRunning = errors.New("another myelin action is running; try again when it finishes")

func (e *Env) lockActions() (func(), error) {
	dir := filepath.Dir(e.Backups.Root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	fh, err := os.OpenFile(filepath.Join(dir, "actions.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	wait := e.lockWait
	if wait <= 0 {
		wait = defaultLockWait
	}
	step := min(50*time.Millisecond, wait)
	deadline := time.Now().Add(wait)
	for {
		err := syscall.Flock(int(fh.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { syscall.Flock(int(fh.Fd()), syscall.LOCK_UN); fh.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			fh.Close()
			return nil, err
		}
		if time.Now().After(deadline) {
			fh.Close()
			return nil, errActionRunning
		}
		time.Sleep(step)
	}
}

// Exclusive runs fn under the same lock as environment actions.
func (e *Env) Exclusive(fn func() error) error {
	unlock, err := e.lockActions()
	if err != nil {
		return err
	}
	defer unlock()
	return fn()
}
