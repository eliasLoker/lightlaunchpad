package run

import (
	"strings"
	"testing"
)

func TestParseDevices(t *testing.T) {
	output := "List of devices attached\n" +
		"* daemon not running; starting now at tcp:5037\n" +
		"emulator-5554\tdevice\n" +
		"R58M12345\tunauthorized\n" +
		"offline-device\toffline\n" +
		"\n"
	devices := ParseDevices(output)
	if len(devices) != 3 {
		t.Fatalf("devices = %+v", devices)
	}
	want := []Device{
		{Serial: "R58M12345", State: "unauthorized"},
		{Serial: "emulator-5554", State: "device"},
		{Serial: "offline-device", State: "offline"},
	}
	for i, device := range devices {
		if device != want[i] {
			t.Errorf("device[%d] = %+v, want %+v", i, device, want[i])
		}
	}
	if !devices[1].Ready() || !devices[1].Emulator() {
		t.Errorf("emulator device should be ready and emulator: %+v", devices[1])
	}
	if devices[0].Ready() || devices[2].Ready() {
		t.Errorf("unauthorized and offline devices are not ready: %+v", devices)
	}
}

func TestParseAVDs(t *testing.T) {
	output := "INFO | something\nPixel_8_API_34\nMedium_Phone\nPixel_8_API_34\n\n"
	avds := ParseAVDs(output)
	if len(avds) != 2 || avds[0].Name != "Medium_Phone" || avds[1].Name != "Pixel_8_API_34" {
		t.Fatalf("avds = %+v", avds)
	}
}

func TestInstallCommandLine(t *testing.T) {
	target := structSelection(":mobile:client", "freeDebug")
	if got := InstallTask(target); got != ":mobile:client:installFreeDebug" {
		t.Errorf("task = %q", got)
	}
	if got := InstallCommandLine(target); got != "./gradlew :mobile:client:installFreeDebug --console=plain" {
		t.Errorf("command line = %q", got)
	}
}

func TestReadTrackFrame(t *testing.T) {
	payload := "emulator-5554\tdevice\nR58M12345\tunauthorized\n"
	frame := strings.ToLower(leftPadHex(len(payload))) + payload
	got, err := readTrackFrame(strings.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	if got != payload {
		t.Fatalf("payload = %q, want %q", got, payload)
	}
}

func leftPadHex(value int) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 4)
	for i := 3; i >= 0; i-- {
		out[i] = digits[value&0xf]
		value >>= 4
	}
	return string(out)
}
