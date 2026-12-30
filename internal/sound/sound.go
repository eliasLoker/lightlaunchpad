package sound

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand"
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

//go:embed assets/mouse_click.wav
var mouseClickWAV []byte

var ErrUnavailable = errors.New("no sound player available")

const (
	sampleRate     = 44100
	playTimeout    = 10 * time.Second
	bytesPerSample = 2
	wavHeaderSize  = 44
)

func ms(value float64) time.Duration {
	return time.Duration(value * float64(time.Millisecond))
}

type toneLayer struct {
	start     time.Duration
	duration  time.Duration
	frequency float64
	slide     float64
	amplitude float64
	attack    time.Duration
	release   time.Duration
	decay     time.Duration
	second    float64
	third     float64
}

type noiseLayer struct {
	start     time.Duration
	duration  time.Duration
	amplitude float64
	attack    time.Duration
	release   time.Duration
	decay     time.Duration
	smooth    float64
	lowCut    float64
	seed      int64
}

type composition struct {
	duration   time.Duration
	targetPeak float64
	tones      []toneLayer
	noises     []noiseLayer
}

func compositionFor(kind Kind) composition {
	return composition{
		duration:   ms(195),
		targetPeak: 0.40,
		tones: []toneLayer{
			{
				start:     0,
				duration:  ms(170),
				frequency: 145,
				slide:     0.62,
				amplitude: 0.80,
				attack:    ms(3),
				release:   ms(55),
				decay:     ms(46),
				second:    0.12,
				third:     0.03,
			},
			{
				start:     0,
				duration:  ms(130),
				frequency: 245,
				slide:     0.86,
				amplitude: 0.32,
				attack:    ms(3),
				release:   ms(38),
				decay:     ms(30),
				second:    0.18,
				third:     0.04,
			},
			{
				start:     0,
				duration:  ms(55),
				frequency: 620,
				slide:     0.88,
				amplitude: 0.15,
				attack:    ms(1.8),
				release:   ms(16),
				decay:     ms(10),
				second:    0.1,
			},
			{
				start:     30 * time.Millisecond,
				duration:  ms(18),
				frequency: 1850,
				amplitude: 0.055,
				attack:    ms(0.4),
				release:   ms(6),
				decay:     ms(2.6),
				second:    0.15,
			},
		},
		noises: []noiseLayer{
			{
				start:     0,
				duration:  ms(95),
				amplitude: 0.32,
				attack:    ms(2.5),
				release:   ms(32),
				decay:     ms(17),
				smooth:    0.10,
				seed:      21,
			},
			{
				start:     0,
				duration:  ms(50),
				amplitude: 0.11,
				attack:    ms(1.5),
				release:   ms(16),
				decay:     ms(6.5),
				smooth:    0.28,
				seed:      22,
			},
			{
				start:     30 * time.Millisecond,
				duration:  ms(12),
				amplitude: 0.08,
				attack:    ms(0.3),
				release:   ms(4),
				decay:     ms(1.6),
				smooth:    0.55,
				seed:      23,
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

func envelope(local, duration, attack, release, decay float64) float64 {
	value := math.Exp(-local / decay)
	if attack > 0 {
		value *= smoothRamp(local / attack)
	}
	if release > 0 {
		value *= smoothRamp((duration - local) / release)
	}
	return value
}

func addTone(samples []float64, layer toneLayer) {
	start := int(layer.start.Seconds() * sampleRate)
	count := int(layer.duration.Seconds() * sampleRate)
	duration := layer.duration.Seconds()
	attack := layer.attack.Seconds()
	release := layer.release.Seconds()
	decay := layer.decay.Seconds()
	slide := layer.slide
	if slide <= 0 {
		slide = 1
	}
	for i := 0; i < count && start+i < len(samples); i++ {
		local := float64(i) / sampleRate
		progress := local / duration
		phase := 2 * math.Pi * layer.frequency * local * (1 + (slide-1)*progress/2)
		wave := math.Sin(phase) + layer.second*math.Sin(2*phase) + layer.third*math.Sin(3*phase)
		samples[start+i] += layer.amplitude * envelope(local, duration, attack, release, decay) * wave
	}
}

func addNoise(samples []float64, layer noiseLayer) {
	start := int(layer.start.Seconds() * sampleRate)
	count := int(layer.duration.Seconds() * sampleRate)
	duration := layer.duration.Seconds()
	attack := layer.attack.Seconds()
	release := layer.release.Seconds()
	decay := layer.decay.Seconds()
	random := rand.New(rand.NewSource(layer.seed))
	filtered := 0.0
	removed := 0.0
	for i := 0; i < count && start+i < len(samples); i++ {
		white := random.Float64()*2 - 1
		value := white
		if layer.smooth > 0 && layer.smooth < 1 {
			filtered += layer.smooth * (white - filtered)
			value = filtered
		}
		if layer.lowCut > 0 && layer.lowCut < 1 {
			removed += layer.lowCut * (white - removed)
			value -= removed
		}
		local := float64(i) / sampleRate
		samples[start+i] += layer.amplitude * envelope(local, duration, attack, release, decay) * value
	}
}

func mixedSamples(comp composition) []float64 {
	samples := make([]float64, int(comp.duration.Seconds()*sampleRate))
	for _, layer := range comp.tones {
		addTone(samples, layer)
	}
	for _, layer := range comp.noises {
		addNoise(samples, layer)
	}
	peak := 0.0
	for _, value := range samples {
		if abs := math.Abs(value); abs > peak {
			peak = abs
		}
	}
	target := comp.targetPeak
	if target <= 0 {
		target = 0.5
	}
	if peak > 0 {
		scale := target / peak
		for i := range samples {
			samples[i] = math.Max(-1, math.Min(1, samples[i]*scale))
		}
	}
	samples[0] = 0
	samples[len(samples)-1] = 0
	return samples
}

func WAV(kind Kind) []byte {
	if kind != KindError {
		return append([]byte(nil), mouseClickWAV...)
	}
	comp := compositionFor(kind)
	mix := mixedSamples(comp)
	dataBytes := len(mix) * bytesPerSample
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

	for i, sample := range mix {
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
