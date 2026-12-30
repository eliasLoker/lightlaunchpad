package sound

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"time"
)

type Kind int

const (
	KindSuccess Kind = iota
	KindError
)

var ErrUnavailable = errors.New("no sound player available")

const (
	sampleRate     = 44100
	playTimeout    = 10 * time.Second
	bytesPerSample = 2
	wavHeaderSize  = 44
)

type note struct {
	start     time.Duration
	duration  time.Duration
	frequency float64
	amplitude float64
	attack    time.Duration
	release   time.Duration
	decay     time.Duration
	second    float64
	third     float64
}

type composition struct {
	duration time.Duration
	notes    []note
}

func compositionFor(kind Kind) composition {
	if kind == KindError {
		return composition{
			duration: 460 * time.Millisecond,
			notes: []note{
				{
					start:     0,
					duration:  210 * time.Millisecond,
					frequency: 392.00,
					amplitude: 0.24,
					attack:    12 * time.Millisecond,
					release:   30 * time.Millisecond,
					decay:     95 * time.Millisecond,
					second:    0.07,
					third:     0.015,
				},
				{
					start:     130 * time.Millisecond,
					duration:  330 * time.Millisecond,
					frequency: 293.66,
					amplitude: 0.23,
					attack:    14 * time.Millisecond,
					release:   45 * time.Millisecond,
					decay:     150 * time.Millisecond,
					second:    0.05,
					third:     0.01,
				},
			},
		}
	}
	return composition{
		duration: 400 * time.Millisecond,
		notes: []note{
			{
				start:     0,
				duration:  200 * time.Millisecond,
				frequency: 587.33,
				amplitude: 0.27,
				attack:    8 * time.Millisecond,
				release:   25 * time.Millisecond,
				decay:     85 * time.Millisecond,
				second:    0.12,
				third:     0.035,
			},
			{
				start:     115 * time.Millisecond,
				duration:  285 * time.Millisecond,
				frequency: 783.99,
				amplitude: 0.24,
				attack:    9 * time.Millisecond,
				release:   35 * time.Millisecond,
				decay:     130 * time.Millisecond,
				second:    0.1,
				third:     0.025,
			},
		},
	}
}

func smoothRamp(value float64) float64 {
	if value <= 0 {
		return 0
	}
	if value >= 1 {
		return 1
	}
	return 0.5 - 0.5*math.Cos(math.Pi*value)
}

func noteSample(current time.Duration, n note) float64 {
	local := (current - n.start).Seconds()
	duration := n.duration.Seconds()
	if local < 0 || local > duration {
		return 0
	}
	attack := n.attack.Seconds()
	release := n.release.Seconds()
	decay := n.decay.Seconds()
	envelope := math.Exp(-local / decay)
	if attack > 0 {
		envelope *= smoothRamp(local / attack)
	}
	if release > 0 {
		envelope *= smoothRamp((duration - local) / release)
	}
	phase := 2 * math.Pi * n.frequency * local
	wave := math.Sin(phase) + n.second*math.Sin(2*phase) + n.third*math.Sin(3*phase)
	return n.amplitude * envelope * wave
}

func WAV(kind Kind) []byte {
	comp := compositionFor(kind)
	samples := int(comp.duration.Seconds() * sampleRate)
	dataBytes := samples * bytesPerSample
	data := make([]byte, wavHeaderSize+dataBytes)
	copy(data[0:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:12], "WAVE")
	copy(data[12:16], "fmt ")
	binary.LittleEndian.PutUint32(data[16:20], 16)
	binary.LittleEndian.PutUint16(data[20:22], 1)
	binary.LittleEndian.PutUint16(data[22:24], 1)
	binary.LittleEndian.PutUint32(data[24:28], sampleRate)
	binary.LittleEndian.PutUint32(data[28:32], sampleRate*bytesPerSample)
	binary.LittleEndian.PutUint16(data[32:34], bytesPerSample)
	binary.LittleEndian.PutUint16(data[34:36], 16)
	copy(data[36:40], "data")
	binary.LittleEndian.PutUint32(data[40:44], uint32(dataBytes))

	for i := 0; i < samples; i++ {
		current := time.Duration(float64(i) / sampleRate * float64(time.Second))
		sample := 0.0
		for _, n := range comp.notes {
			sample += noteSample(current, n)
		}
		sample = math.Max(-1, math.Min(1, sample))
		binary.LittleEndian.PutUint16(data[wavHeaderSize+i*bytesPerSample:], uint16(int16(math.Round(sample*32767))))
	}
	return data
}

func writeTempWAV(data []byte) (string, error) {
	file, err := os.CreateTemp("", "lightlaunchpad-sound-*.wav")
	if err != nil {
		return "", err
	}
	path := file.Name()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return "", err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return path, nil
}

func Play(kind Kind) error {
	return play(kind, runtime.GOOS, exec.LookPath, runCommand)
}

func play(
	kind Kind,
	goos string,
	lookPath func(string) (string, error),
	run func(candidate, string) error,
) error {
	candidates := candidatesFor(goos, lookPath)
	if len(candidates) == 0 {
		return ErrUnavailable
	}
	path, err := writeTempWAV(WAV(kind))
	if err != nil {
		return fmt.Errorf("write sound: %w", err)
	}
	defer os.Remove(path)
	var errs []error
	for _, option := range candidates {
		if err := run(option, path); err != nil {
			errs = append(errs, err)
			continue
		}
		return nil
	}
	return fmt.Errorf("play sound: %w", errors.Join(errs...))
}

type candidate struct {
	name    string
	args    []string
	pathEnv string
}

func commandFor(option candidate, path string) (string, []string, string) {
	if option.pathEnv != "" {
		return option.name, append([]string(nil), option.args...), option.pathEnv + "=" + path
	}
	args := append([]string(nil), option.args...)
	args = append(args, path)
	return option.name, args, ""
}

func runCommand(option candidate, path string) error {
	name, args, env := commandFor(option, path)
	ctx, cancel := context.WithTimeout(context.Background(), playTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if env != "" {
		cmd.Env = append(os.Environ(), env)
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", option.name, err)
	}
	return nil
}

func candidateSpecs(goos string) []candidate {
	switch goos {
	case "darwin":
		return []candidate{{name: "afplay"}}
	case "linux":
		return []candidate{
			{name: "paplay"},
			{name: "pw-play"},
			{name: "aplay", args: []string{"-q"}},
		}
	case "windows":
		script := "(New-Object System.Media.SoundPlayer $env:LIGHTLAUNCHPAD_SOUND).PlaySync()"
		return []candidate{{
			name:    "powershell.exe",
			args:    []string{"-NoProfile", "-NonInteractive", "-Command", script},
			pathEnv: "LIGHTLAUNCHPAD_SOUND",
		}}
	}
	return nil
}

func candidatesFor(goos string, lookPath func(string) (string, error)) []candidate {
	var found []candidate
	for _, option := range candidateSpecs(goos) {
		if _, err := lookPath(option.name); err == nil {
			found = append(found, option)
		}
	}
	return found
}
