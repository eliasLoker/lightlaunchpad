package sound

import (
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func available(names ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, availableName := range names {
			if name == availableName {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestWAVClickAndThumpAreBoundedAndShort(t *testing.T) {
	cases := []struct {
		kind    Kind
		minimum time.Duration
		maximum time.Duration
		peakMin int
		peakMax int
	}{
		{KindSuccess, 35 * time.Millisecond, 55 * time.Millisecond, 9500, 11500},
		{KindError, 160 * time.Millisecond, 230 * time.Millisecond, 11500, 14500},
	}
	peaks := map[Kind]int{}
	for _, tc := range cases {
		data := WAV(tc.kind)
		if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" || string(data[36:40]) != "data" {
			t.Fatalf("kind %d has an invalid WAV header", tc.kind)
		}
		if got := int(binary.LittleEndian.Uint32(data[40:44])); got != len(data)-wavHeaderSize {
			t.Fatalf("kind %d data length = %d, want %d", tc.kind, got, len(data)-wavHeaderSize)
		}
		if binary.LittleEndian.Uint16(data[22:24]) != 1 || binary.LittleEndian.Uint32(data[24:28]) != sampleRate {
			t.Fatalf("kind %d is not mono at %d Hz", tc.kind, sampleRate)
		}
		samples := (len(data) - wavHeaderSize) / bytesPerSample
		duration := time.Duration(float64(samples) / sampleRate * float64(time.Second))
		if duration < tc.minimum || duration > tc.maximum {
			t.Errorf("kind %d duration = %v, want %v..%v", tc.kind, duration, tc.minimum, tc.maximum)
		}
		peak := 0
		for i := 0; i < samples; i++ {
			value := int(int16(binary.LittleEndian.Uint16(data[wavHeaderSize+i*bytesPerSample:])))
			if value < 0 {
				value = -value
			}
			if value > peak {
				peak = value
			}
		}
		peaks[tc.kind] = peak
		if peak < tc.peakMin || peak > tc.peakMax {
			t.Errorf("kind %d peak = %d, want %d..%d", tc.kind, peak, tc.peakMin, tc.peakMax)
		}
		first := int16(binary.LittleEndian.Uint16(data[wavHeaderSize:]))
		last := int16(binary.LittleEndian.Uint16(data[len(data)-bytesPerSample:]))
		if first != 0 || last != 0 {
			t.Errorf("kind %d edges = %d..%d, want silence to avoid clicks", tc.kind, first, last)
		}
	}
	if string(WAV(KindSuccess)) == string(WAV(KindError)) {
		t.Fatal("success and error sounds must differ")
	}
}

func TestCandidatesAreFilteredAndOrdered(t *testing.T) {
	linux := candidatesFor("linux", available("aplay", "pw-play"))
	if len(linux) != 2 || linux[0].name != "pw-play" || linux[1].name != "aplay" {
		t.Fatalf("linux candidates = %+v", linux)
	}
	darwin := candidatesFor("darwin", available("afplay"))
	if len(darwin) != 1 || darwin[0].name != "afplay" {
		t.Fatalf("darwin candidates = %+v", darwin)
	}
	windows := candidatesFor("windows", available("powershell.exe"))
	if len(windows) != 1 || windows[0].name != "powershell.exe" {
		t.Fatalf("windows candidates = %+v", windows)
	}
	if got := candidatesFor("plan9", available("afplay")); len(got) != 0 {
		t.Fatalf("unsupported platform candidates = %+v", got)
	}
}

func TestCommandForPassesTheWavePath(t *testing.T) {
	name, args, env := commandFor(candidate{name: "aplay", args: []string{"-q"}}, "/tmp/tone.wav")
	if name != "aplay" || strings.Join(args, " ") != "-q /tmp/tone.wav" || env != "" {
		t.Fatalf("aplay command = %q %v %q", name, args, env)
	}
	windows := candidateSpecs("windows")[0]
	name, args, env = commandFor(windows, "/tmp/tone.wav")
	if name != "powershell.exe" || strings.Contains(strings.Join(args, " "), "/tmp/tone.wav") {
		t.Fatalf("windows command must not interpolate the path into arguments: %q %v", name, args)
	}
	if env != "LIGHTLAUNCHPAD_SOUND=/tmp/tone.wav" {
		t.Fatalf("windows environment = %q", env)
	}
}

func TestPlayFallsBackAndRemovesTheTemporaryFile(t *testing.T) {
	var paths []string
	run := func(option candidate, path string) error {
		paths = append(paths, option.name+" "+path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("read temp wave: %v", err)
		}
		if len(data) < wavHeaderSize || string(data[0:4]) != "RIFF" {
			t.Errorf("temp file is not a wave: %q", data)
		}
		if option.name == "paplay" {
			return errors.New("server unavailable")
		}
		return nil
	}
	err := play(KindSuccess, "linux", available("paplay", "pw-play"), run)
	if err != nil {
		t.Fatalf("play: %v", err)
	}
	if len(paths) != 2 || !strings.HasPrefix(paths[0], "paplay ") || !strings.HasPrefix(paths[1], "pw-play ") {
		t.Fatalf("played commands = %v", paths)
	}
	path := strings.TrimPrefix(paths[0], "paplay ")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("temporary wave still exists after playback: %v", err)
	}
}

func TestPlayWithoutPlayerIsUnavailable(t *testing.T) {
	called := false
	run := func(candidate, string) error {
		called = true
		return nil
	}
	err := play(KindError, "linux", available(), run)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("play error = %v, want ErrUnavailable", err)
	}
	if called {
		t.Fatal("run must not be called without a player")
	}
}
