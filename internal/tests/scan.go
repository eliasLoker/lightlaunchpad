package tests

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	packagePattern = regexp.MustCompile(`(?m)^\s*package[ \t]+([A-Za-z_][A-Za-z0-9_.]*)`)
	classPattern   = regexp.MustCompile(`\b(?:class|object)[ \t]+([A-Za-z_][A-Za-z0-9_]*)`)
)

func scanTestSources(sources []string) ([]string, error) {
	seen := make(map[string]bool)
	var classes []string
	for _, source := range sources {
		root := strings.TrimSpace(source)
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("inspect test sources %s: %w", root, err)
		}
		if !info.IsDir() {
			continue
		}
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != root && strings.HasPrefix(entry.Name(), ".") {
					return fs.SkipDir
				}
				return nil
			}
			extension := filepath.Ext(path)
			if extension != ".kt" && extension != ".java" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, className := range declaredClasses(data) {
				if seen[className] {
					continue
				}
				seen[className] = true
				classes = append(classes, className)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("inspect test sources %s: %w", root, err)
		}
	}
	sort.Strings(classes)
	return classes, nil
}

func declaredClasses(source []byte) []string {
	cleaned := stripSource(source)
	pkg := ""
	if match := packagePattern.FindSubmatch(cleaned); match != nil {
		pkg = string(match[1])
	}
	seen := make(map[string]bool)
	var classes []string
	matches := classPattern.FindAllSubmatchIndex(cleaned, -1)
	cursor := 0
	depth := 0
	for _, match := range matches {
		for _, b := range cleaned[cursor:match[0]] {
			switch b {
			case '{':
				depth++
			case '}':
				if depth > 0 {
					depth--
				}
			}
		}
		cursor = match[1]
		if depth != 0 {
			continue
		}
		name := string(cleaned[match[2]:match[3]])
		qualified := name
		if pkg != "" {
			qualified = pkg + "." + name
		}
		if seen[qualified] {
			continue
		}
		seen[qualified] = true
		classes = append(classes, qualified)
	}
	return classes
}

func stripSource(source []byte) []byte {
	const (
		stateCode = iota
		stateLineComment
		stateBlockComment
		stateString
		stateChar
		stateRawString
	)
	out := make([]byte, 0, len(source))
	state := stateCode
	commentDepth := 0
	for i := 0; i < len(source); i++ {
		c := source[i]
		switch state {
		case stateCode:
			switch {
			case c == '/' && i+1 < len(source) && source[i+1] == '/':
				out = append(out, ' ', ' ')
				i++
				state = stateLineComment
			case c == '/' && i+1 < len(source) && source[i+1] == '*':
				out = append(out, ' ', ' ')
				i++
				commentDepth = 1
				state = stateBlockComment
			case c == '"' && i+2 < len(source) && source[i+1] == '"' && source[i+2] == '"':
				out = append(out, ' ', ' ', ' ')
				i += 2
				state = stateRawString
			case c == '"':
				out = append(out, ' ')
				state = stateString
			case c == '\'':
				out = append(out, ' ')
				state = stateChar
			default:
				out = append(out, c)
			}
		case stateLineComment:
			if c == '\n' {
				out = append(out, '\n')
				state = stateCode
			} else {
				out = append(out, ' ')
			}
		case stateBlockComment:
			switch {
			case c == '/' && i+1 < len(source) && source[i+1] == '*':
				out = append(out, ' ', ' ')
				i++
				commentDepth++
			case c == '*' && i+1 < len(source) && source[i+1] == '/':
				out = append(out, ' ', ' ')
				i++
				commentDepth--
				if commentDepth == 0 {
					state = stateCode
				}
			case c == '\n':
				out = append(out, '\n')
			default:
				out = append(out, ' ')
			}
		case stateRawString:
			if c == '"' && i+2 < len(source) && source[i+1] == '"' && source[i+2] == '"' {
				out = append(out, ' ', ' ', ' ')
				i += 2
				state = stateCode
			} else if c == '\n' {
				out = append(out, '\n')
			} else {
				out = append(out, ' ')
			}
		case stateString, stateChar:
			if c == '\\' && i+1 < len(source) {
				out = append(out, ' ', ' ')
				i++
				continue
			}
			if (state == stateString && c == '"') || (state == stateChar && c == '\'') {
				out = append(out, ' ')
				state = stateCode
				continue
			}
			if c == '\n' {
				out = append(out, '\n')
				state = stateCode
				continue
			}
			out = append(out, ' ')
		}
	}
	return out
}
