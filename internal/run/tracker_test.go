package run

import (
	"fmt"
	"testing"
)

func TestTrackerStreamsFrames(t *testing.T) {
	payload := "emulator-5554\tdevice\n"
	script := writeScript(t, t.TempDir(), "adb", fmt.Sprintf("#!/bin/sh\nprintf '%s%s'\n", leftPadHex(len(payload)), payload))
	tracker, err := StartTracker(script, nil)
	if err != nil {
		t.Fatal(err)
	}
	devices, err := tracker.Next()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].Serial != "emulator-5554" || !devices[0].Ready() {
		t.Fatalf("devices = %+v", devices)
	}
	if _, err := tracker.Next(); err == nil {
		t.Fatal("second Next should fail when track-devices exits")
	}
}
