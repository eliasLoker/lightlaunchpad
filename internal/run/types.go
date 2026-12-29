package run

import (
	"sort"
	"strings"
)

type Device struct {
	Serial string
	State  string
}

func (d Device) Ready() bool {
	return d.State == "device"
}

func (d Device) Emulator() bool {
	return strings.HasPrefix(d.Serial, "emulator-")
}

type AVD struct {
	Name string
}

func ParseDevices(output string) []Device {
	seen := map[string]bool{}
	var devices []Device
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		serial, state := fields[0], fields[1]
		if state == "no" && len(fields) > 2 && fields[2] == "permissions" {
			state = "no permissions"
		}
		if seen[serial] {
			continue
		}
		seen[serial] = true
		devices = append(devices, Device{Serial: serial, State: state})
	}
	sort.SliceStable(devices, func(i, j int) bool {
		return devices[i].Serial < devices[j].Serial
	})
	return devices
}

func ParseAVDs(output string) []AVD {
	seen := map[string]bool{}
	var avds []AVD
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "*") || strings.HasPrefix(line, "INFO") ||
			strings.HasPrefix(line, "WARNING") || strings.HasPrefix(line, "ERROR") ||
			strings.HasPrefix(line, "List of") {
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		avds = append(avds, AVD{Name: line})
	}
	sort.SliceStable(avds, func(i, j int) bool {
		return avds[i].Name < avds[j].Name
	})
	return avds
}
