package dfu

import (
	"fmt"
	"testing"
	"time"

	"github.com/freemyipod/wInd3x/pkg/devices"
)

type fakeCleanUsb struct {
	state      State
	aborts     int
	clrstats   int
	clrstatErr error
}

func (f *fakeCleanUsb) UseDefaultInterface() error { return nil }

func (f *fakeCleanUsb) UseDiskInterface() (devices.UsbMsEndpoints, error) {
	return devices.UsbMsEndpoints{}, nil
}

func (f *fakeCleanUsb) Control(rType, request uint8, val, idx uint16, data []byte) (int, error) {
	switch Request(request) {
	case RequestGetState:
		if len(data) < 1 {
			return 0, nil
		}
		data[0] = uint8(f.state)
		return 1, nil
	case RequestAbort:
		f.aborts++
		f.state = StateIdle
		return 0, nil
	case RequestClrStatus:
		f.clrstats++
		if f.clrstatErr != nil {
			return 0, f.clrstatErr
		}
		f.state = StateIdle
		return 0, nil
	}
	return 0, nil
}

func (f *fakeCleanUsb) SetControlTimeout(time.Duration) error   { return nil }
func (f *fakeCleanUsb) GetStringDescriptor(int) (string, error) { return "", nil }
func (f *fakeCleanUsb) Close() error                            { return nil }

func TestCleanRecoversFromUploadIdleWithAbort(t *testing.T) {
	usb := &fakeCleanUsb{state: StateUploadIdle}
	if err := Clean(usb); err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if usb.aborts != 1 {
		t.Errorf("aborts = %d, want 1", usb.aborts)
	}
	if usb.state != StateIdle {
		t.Errorf("state = %s, want dfuIDLE", usb.state)
	}
}

func TestCleanRecoversFromErrorWithClrStatus(t *testing.T) {
	usb := &fakeCleanUsb{state: StateError}
	if err := Clean(usb); err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if usb.clrstats != 1 {
		t.Errorf("clrstats = %d, want 1", usb.clrstats)
	}
	if usb.state != StateIdle {
		t.Errorf("state = %s, want dfuIDLE", usb.state)
	}
}

func TestCleanNoopWhenIdle(t *testing.T) {
	usb := &fakeCleanUsb{state: StateIdle}
	if err := Clean(usb); err != nil {
		t.Fatalf("Clean: %v", err)
	}
	if usb.aborts != 0 || usb.clrstats != 0 {
		t.Errorf("Clean sent aborts=%d clrstats=%d in dfuIDLE, want none", usb.aborts, usb.clrstats)
	}
}

func TestCleanToleratesRequestFailures(t *testing.T) {
	usb := &fakeCleanUsb{state: StateError, clrstatErr: fmt.Errorf("pipe error")}
	if err := Clean(usb); err == nil {
		t.Fatal("Clean succeeded despite CLRSTATUS never taking effect")
	}
	if usb.clrstats != 5 {
		t.Errorf("clrstats = %d, want 5 retries", usb.clrstats)
	}
}
