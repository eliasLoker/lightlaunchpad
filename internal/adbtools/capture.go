package adbtools

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"lightlaunchpad/internal/runner"
)

var pngSignature = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

type CaptureEventKind int

const (
	CaptureOutputLine CaptureEventKind = iota
	CaptureFinished
)

type CaptureEvent struct {
	Kind   CaptureEventKind
	Line   string
	Result CaptureResult
}

type CaptureResult struct {
	Path     string
	FileName string
	Canceled bool
	ExitCode int
	Err      error
}

type CaptureOptions struct {
	AdbPath   string
	Serial    string
	CacheRoot string
	Env       []string
	Now       func() time.Time
}

type Capture struct {
	options CaptureOptions

	mu     sync.Mutex
	binary *runner.Binary

	events chan CaptureEvent
}

func ScreenshotArgs(serial string) []string {
	return []string{"-s", serial, "exec-out", "screencap", "-p"}
}

func ScreenshotSpec(adbPath, serial string, env []string) runner.Spec {
	return runner.Spec{
		Name: "Capture screenshot",
		Path: adbPath,
		Args: ScreenshotArgs(serial),
		Env:  env,
	}
}

func StartCapture(options CaptureOptions) (*Capture, error) {
	options.AdbPath = strings.TrimSpace(options.AdbPath)
	options.Serial = strings.TrimSpace(options.Serial)
	options.CacheRoot = strings.TrimSpace(options.CacheRoot)
	switch {
	case options.AdbPath == "":
		return nil, errors.New("start screenshot: adb path is empty")
	case options.Serial == "":
		return nil, errors.New("start screenshot: device serial is empty")
	case options.CacheRoot == "":
		return nil, errors.New("start screenshot: cache root is empty")
	}
	now := time.Now()
	if options.Now != nil {
		now = options.Now()
	}
	dir := DeviceDir(options.CacheRoot, options.Serial)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create screenshot directory: %w", err)
	}
	finalPath := UniquePath(dir, now)
	temp, err := os.CreateTemp(dir, ".screenshot-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("create screenshot file: %w", err)
	}
	binary, err := runner.StartBinary(ScreenshotSpec(options.AdbPath, options.Serial, options.Env))
	if err != nil {
		_ = temp.Close()
		_ = os.Remove(temp.Name())
		return nil, err
	}
	capture := &Capture{
		options: options,
		binary:  binary,
		events:  make(chan CaptureEvent, 64),
	}
	go capture.execute(temp, finalPath)
	return capture, nil
}

func (c *Capture) Next() (CaptureEvent, bool) {
	event, ok := <-c.events
	return event, ok
}

func (c *Capture) Cancel() {
	c.mu.Lock()
	binary := c.binary
	c.mu.Unlock()
	if binary != nil {
		binary.Cancel()
	}
}

func (c *Capture) execute(temp *os.File, finalPath string) {
	defer close(c.events)
	tempPath := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()

	c.mu.Lock()
	binary := c.binary
	c.mu.Unlock()

	_, copyErr := io.Copy(temp, binary.Stdout())
	closeErr := temp.Close()
	if copyErr != nil {
		binary.Cancel()
	}
	exited := binary.Wait()
	for _, line := range binary.StderrLines() {
		c.events <- CaptureEvent{Kind: CaptureOutputLine, Line: line}
	}

	result := CaptureResult{Canceled: exited.Canceled, ExitCode: exited.ExitCode}
	switch {
	case exited.Canceled:
	case copyErr != nil:
		result.Err = fmt.Errorf("write screenshot: %w", copyErr)
	case closeErr != nil:
		result.Err = fmt.Errorf("write screenshot: %w", closeErr)
	case exited.Err != nil:
		result.Err = exited.Err
	case exited.ExitCode != 0:
		result.Err = errors.New(captureExitReason(binary.StderrLines(), exited.ExitCode))
	default:
		if err := validatePNG(tempPath); err != nil {
			result.Err = err
			break
		}
		if err := os.Rename(tempPath, finalPath); err != nil {
			result.Err = fmt.Errorf("save screenshot: %w", err)
			break
		}
		cleanup = false
		result.Path = finalPath
		result.FileName = filepath.Base(finalPath)
	}
	c.events <- CaptureEvent{Kind: CaptureFinished, Result: result}
}

func captureExitReason(lines []string, exitCode int) string {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" {
			return line
		}
	}
	return fmt.Sprintf("Exit code %d", exitCode)
}

func validatePNG(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read screenshot: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("read screenshot: %w", err)
	}
	if info.Size() == 0 {
		return errors.New("adb returned no screenshot data")
	}
	header := make([]byte, len(pngSignature))
	if _, err := io.ReadFull(file, header); err != nil || !bytes.Equal(header, pngSignature) {
		return errors.New("adb output is not a PNG image")
	}
	return nil
}
