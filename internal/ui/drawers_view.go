package ui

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
		rows := []styledText{{text: "  " + reasonNoTargets, kind: textWarning}}
		return rows, -1, targetsTitle
	}
	cursor := clamp(m.targetCursor, 0, len(entries)-1)
	rows := make([]styledText, 0, len(entries))
	for i, entry := range entries {
		selected := entry.selectable && entry.target == m.selection
		label := entry.label()
		if entry.selectable {
			label += " · " + m.targetSyncStatus(entry.target)
		} else {
			label += notLaunchableSuffix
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
	return rows, cursor, targetsTitle + targetDrawerKeys
}

func (m Model) deviceDrawerContent(cw int) ([]styledText, int, string) {
	rows := make([]styledText, 0, len(m.runTargets)+2)
	cursorRow := -1
	if len(m.runTargets) == 0 {
		rows = append(rows,
			styledText{text: "  " + noDevicesOrAVDs, kind: textWarning},
			styledText{text: "  " + connectDeviceHint, kind: textMuted},
		)
	}
	cursor := 0
	if len(m.runTargets) > 0 {
		cursor = clamp(m.deviceCursor, 0, len(m.runTargets)-1)
	}
	selectedItem, hasSelected := m.readyRunItem()
	for i, item := range m.runTargets {
		selected := hasSelected && item.key() == selectedItem.key()
		prefix := "  "
		if i == cursor {
			prefix = "  › "
		}
		var icon string
		var line string
		kind := textNormal
		if item.kind == runItemAVD {
			icon = "◌"
			line = prefix + icon + " " + runAVDStoppedHint(runItemDisplayName(item))
			kind = textMuted
		} else {
			switch item.state {
			case "device":
				icon = "●"
				line = prefix + icon + " " + m.runItemLabel(item)
				kind = textOK
				if selected {
					line += deviceSelectedSuffix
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
	return rows, cursorRow, deviceDrawerTitle + deviceDrawerKeys
}
