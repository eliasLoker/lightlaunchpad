package ui

func (m Model) selectedRunItem() (runItem, bool) {
	if m.runSel < 0 || m.runSel >= len(m.runTargets) {
		return runItem{}, false
	}
	return m.runTargets[m.runSel], true
}

func runItemDisplayName(item runItem) string {
	if item.kind == runItemAVD {
		return sanitizeText(item.avd)
	}
	if item.avd != "" {
		return sanitizeText(item.avd)
	}
	return sanitizeText(item.serial)
}

func (m Model) targetDrawerContent(cw int) ([]styledText, int, string) {
	entries := m.targetDrawerEntries()
	if len(entries) == 0 {
		rows := []styledText{{text: "  No targets discovered yet", kind: textWarning}}
		return rows, -1, "Targets"
	}
	cursor := clamp(m.targetCursor, 0, len(entries)-1)
	rows := make([]styledText, 0, len(entries))
	for i, entry := range entries {
		selected := entry.selectable && entry.target == m.selection
		label := entry.label()
		if entry.selectable {
			label += " · " + m.targetSyncStatus(entry.target)
		} else {
			label += " · not launchable"
		}
		prefix := "    "
		if i == cursor {
			prefix = "  › "
		}
		mark := "  "
		if selected {
			mark = "● "
		}
		kind := textNormal
		switch {
		case i == cursor:
			kind = textSelected
		case selected:
			kind = textAccent
		case !entry.selectable:
			kind = textMuted
		}
		rows = append(rows, styledText{text: prefix + mark + label, kind: kind})
	}
	return rows, cursor, "Targets"
}

func (m Model) deviceDrawerContent(cw int) ([]styledText, int, string) {
	rows := make([]styledText, 0, len(m.runTargets)+2)
	cursorRow := -1
	if len(m.runTargets) == 0 {
		rows = append(rows,
			styledText{text: "  No devices or AVDs", kind: textWarning},
			styledText{text: "  Connect a device or start an emulator, then press R to refresh", kind: textMuted},
		)
	}
	cursor := 0
	if len(m.runTargets) > 0 {
		cursor = clamp(m.deviceCursor, 0, len(m.runTargets)-1)
	}
	for i, item := range m.runTargets {
		selected := i == m.runSel
		prefix := "  "
		if i == cursor {
			prefix = "  › "
		}
		var icon string
		var line string
		kind := textNormal
		if item.kind == runItemAVD {
			icon = "◌"
			line = prefix + icon + " " + runItemDisplayName(item) + " (AVD) · stopped · enter starts it"
			kind = textMuted
		} else {
			switch item.state {
			case "device":
				icon = "●"
				line = prefix + icon + " " + m.runItemLabel(item)
				kind = textOK
				if selected {
					line += " · selected"
				}
			case "unauthorized":
				icon = "!"
				line = prefix + icon + " " + m.runItemLabel(item)
				kind = textWarning
			case "offline":
				icon = "✗"
				line = prefix + icon + " " + m.runItemLabel(item)
				kind = textError
			default:
				icon = "?"
				line = prefix + icon + " " + m.runItemLabel(item)
				kind = textMuted
			}
		}
		if i == cursor {
			kind = textSelected
			cursorRow = len(rows)
		}
		rows = append(rows, styledText{text: sanitizeText(line), kind: kind})
	}
	if m.deviceNotice != "" {
		wrapped := wrapStyledLine("  ! "+sanitizeText(m.deviceNotice), max(cw, 4), "", textWarning)
		rows = append(rows, wrapped...)
	}
	return rows, cursorRow, "Devices"
}
