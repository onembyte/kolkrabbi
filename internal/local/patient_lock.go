package local

import (
	"context"
	"sync"
)

// patientLock is a lock for what can take minutes, such as starting a server or setting one up.
// Whoever waits for it can stop waiting. The zero value is open.
type patientLock struct {
	once sync.Once
	held chan struct{}
}

func (l *patientLock) place() chan struct{} {
	l.once.Do(func() { l.held = make(chan struct{}, 1) })
	return l.held
}

// Lock waits for as long as it takes.
func (l *patientLock) Lock() { l.place() <- struct{}{} }

// TryLock does not wait.
func (l *patientLock) TryLock() bool {
	select {
	case l.place() <- struct{}{}:
		return true
	default:
		return false
	}
}

// LockFor waits for as long as ctx lasts, and returns its error when it does not have the lock.
// One that is open is had also when ctx is over.
func (l *patientLock) LockFor(ctx context.Context) error {
	if l.TryLock() {
		return nil
	}
	select {
	case l.place() <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *patientLock) Unlock() { <-l.held }
