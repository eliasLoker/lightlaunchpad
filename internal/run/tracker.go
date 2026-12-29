package run

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"

	"lightlaunchpad/internal/runner"
)

const maxTrackFrameBytes = 2 * 1024 * 1024

type Tracker struct {
	stream *runner.Stream
	reader *bufio.Reader
}

func StartTracker(adbPath string, env []string) (*Tracker, error) {
	if adbPath == "" {
		return nil, errors.New("start device tracker: adb path is empty")
	}
	stream, err := runner.StartStream(runner.Spec{
		Name: "adb track-devices",
		Path: adbPath,
		Args: []string{"track-devices"},
		Env:  env,
	})
	if err != nil {
		return nil, err
	}
	return &Tracker{stream: stream, reader: bufio.NewReader(stream.Stdout())}, nil
}

func (t *Tracker) Next() ([]Device, error) {
	payload, err := readTrackFrame(t.reader)
	if err != nil {
		_ = t.stream.Wait()
		return nil, err
	}
	return ParseDevices(payload), nil
}

func (t *Tracker) Cancel() {
	t.stream.Cancel()
}

func readTrackFrame(r io.Reader) (string, error) {
	var head [4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return "", err
	}
	length, err := strconv.ParseUint(string(head[:]), 16, 32)
	if err != nil {
		return "", fmt.Errorf("parse track-devices frame length %q: %w", string(head[:]), err)
	}
	if length > maxTrackFrameBytes {
		return "", fmt.Errorf("track-devices frame too large: %d bytes", length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return "", err
	}
	return string(payload), nil
}
