package ui

type window struct {
	lines  []string
	offset int
	above  bool
	below  bool
}

func windowLines(lines []string, offset, height int) window {
	if height <= 0 || len(lines) == 0 {
		return window{}
	}
	maxOffset := max(len(lines)-height, 0)
	offset = clamp(offset, 0, maxOffset)
	end := min(offset+height, len(lines))
	return window{
		lines:  lines[offset:end],
		offset: offset,
		above:  offset > 0,
		below:  end < len(lines),
	}
}

func selectionOffset(selected, total, height int) int {
	if height <= 0 || selected < 0 || total <= height {
		return 0
	}
	maxOffset := max(total-height, 0)
	if selected < height {
		return 0
	}
	return clamp(selected-height+1, 0, maxOffset)
}
