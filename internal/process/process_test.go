package process

import (
	"errors"
	"syscall"
	"testing"
)

type mockProcess struct {
	signalsSent []syscall.Signal
	signalErr   error
	alive       bool
}

func (m *mockProcess) Signal(sig syscall.Signal) error {
	m.signalsSent = append(m.signalsSent, sig)
	return m.signalErr
}

func TestKill_SendsSIGTERM(t *testing.T) {
	mock := &mockProcess{alive: true}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := Kill(1234, finder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.signalsSent) == 0 {
		t.Fatal("expected at least one signal sent")
	}
	if mock.signalsSent[0] != syscall.SIGTERM {
		t.Errorf("expected SIGTERM, got %v", mock.signalsSent[0])
	}
}

func TestKill_ProcessNotFound(t *testing.T) {
	finder := func(pid int) (Process, error) {
		return nil, errors.New("no such process")
	}

	err := Kill(1234, finder)
	if err == nil {
		t.Fatal("expected error for missing process")
	}
}

func TestKill_PermissionDenied(t *testing.T) {
	mock := &mockProcess{signalErr: syscall.EPERM}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := Kill(1234, finder)
	if err == nil {
		t.Fatal("expected permission denied error")
	}
}

func TestForceKill_SendsSIGKILL(t *testing.T) {
	mock := &mockProcess{alive: true}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := ForceKill(1234, finder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.signalsSent) == 0 {
		t.Fatal("expected SIGKILL sent")
	}
	if mock.signalsSent[0] != syscall.SIGKILL {
		t.Errorf("expected SIGKILL, got %v", mock.signalsSent[0])
	}
}
