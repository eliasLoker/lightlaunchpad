package androidcli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"lightlaunchpad/internal/runner"
)

type Preview struct {
	FQN  string
	File string
}

type Module struct {
	Path    string
	Variant string
	All     bool
}

type ModuleResult struct {
	Module   string
	Variant  string
	All      bool
	Previews []Preview
	Err      string
}

type ScanEventKind int

const (
	ScanModuleStarted ScanEventKind = iota
	ScanOutput
	ScanModuleFinished
	ScanDone
)

type ScanEvent struct {
	Kind     ScanEventKind
	Index    int
	Total    int
	Module   string
	Line     string
	Result   ModuleResult
	Results  []ModuleResult
	Canceled bool
}

type ScanOptions struct {
	Path    string
	Dir     string
	Env     []string
	Modules []Module
}

type Scan struct {
	opts     ScanOptions
	mu       sync.Mutex
	session  *runner.Session
	canceled bool
	next     int
	results  []ModuleResult
	stdout   []string
	lastErr  string
	done     bool
}

func StartScan(opts ScanOptions) *Scan {
	return &Scan{opts: opts}
}

func (s *Scan) Cancel() {
	s.mu.Lock()
	s.canceled = true
	session := s.session
	s.mu.Unlock()
	if session != nil {
		session.Cancel()
	}
}

func (s *Scan) isCanceled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.canceled
}

func (s *Scan) Next() (ScanEvent, bool) {
	if s.done {
		return ScanEvent{}, false
	}
	for {
		s.mu.Lock()
		session := s.session
		s.mu.Unlock()
		if session == nil {
			if s.isCanceled() || s.next >= len(s.opts.Modules) {
				s.done = true
				total := len(s.opts.Modules)
				return ScanEvent{Kind: ScanDone, Results: s.results, Canceled: s.isCanceled(), Index: s.next, Total: total}, true
			}
			module := s.opts.Modules[s.next]
			index := s.next + 1
			total := len(s.opts.Modules)
			if s.opts.Path == "" {
				s.recordFailure(module, "Android CLI path is empty")
				s.next++
				continue
			}
			started, err := runner.Start(ListSpec(s.opts.Path, s.opts.Dir, module.Path, module.Variant, module.All, s.opts.Env))
			if err != nil {
				s.recordFailure(module, err.Error())
				s.next++
				continue
			}
			s.mu.Lock()
			s.session = started
			s.stdout = nil
			s.lastErr = ""
			s.mu.Unlock()
			return ScanEvent{Kind: ScanModuleStarted, Index: index, Total: total, Module: module.Path}, true
		}

		event, ok := <-session.Events()
		if !ok {
			s.finishModule(moduleAt(s.opts.Modules, s.next), runner.Result{})
			continue
		}
		switch event.Kind {
		case runner.KindLine:
			s.mu.Lock()
			if event.Source == runner.SourceStdout {
				s.stdout = append(s.stdout, event.Line)
			} else if trimmed := strings.TrimSpace(event.Line); trimmed != "" {
				s.lastErr = trimmed
			}
			s.mu.Unlock()
			return ScanEvent{Kind: ScanOutput, Line: event.Line}, true
		case runner.KindExited:
			s.mu.Lock()
			canceled := s.canceled
			s.mu.Unlock()
			if event.Result.Canceled || canceled {
				s.mu.Lock()
				s.session = nil
				s.canceled = true
				s.mu.Unlock()
				s.done = true
				return ScanEvent{Kind: ScanDone, Results: s.results, Canceled: true, Index: s.next, Total: len(s.opts.Modules)}, true
			}
			s.finishModule(moduleAt(s.opts.Modules, s.next), event.Result)
			return ScanEvent{
				Kind:   ScanModuleFinished,
				Index:  s.next,
				Total:  len(s.opts.Modules),
				Module: moduleAt(s.opts.Modules, s.next-1).Path,
				Result: s.results[len(s.results)-1],
			}, true
		}
	}
}

func moduleAt(modules []Module, index int) Module {
	if index < 0 || index >= len(modules) {
		return Module{}
	}
	return modules[index]
}

func (s *Scan) recordFailure(module Module, reason string) {
	s.results = append(s.results, ModuleResult{
		Module:  module.Path,
		Variant: module.Variant,
		All:     module.All,
		Err:     reason,
	})
}

func (s *Scan) finishModule(module Module, result runner.Result) {
	s.mu.Lock()
	stdout := append([]string(nil), s.stdout...)
	lastErr := s.lastErr
	s.session = nil
	s.mu.Unlock()
	s.next++

	if result.Err != nil {
		s.recordFailure(module, result.Err.Error())
		return
	}
	previews, err := ParseListOutput([]byte(strings.Join(stdout, "\n")))
	if err != nil {
		reason := err.Error()
		if result.ExitCode != 0 && lastErr != "" {
			reason = lastErr
		} else if result.ExitCode != 0 && reason == "Unexpected Android CLI output" {
			reason = fmt.Sprintf("Exit code %d", result.ExitCode)
		}
		s.recordFailure(module, reason)
		return
	}
	if result.ExitCode != 0 {
		reason := lastErr
		if reason == "" {
			reason = fmt.Sprintf("Exit code %d", result.ExitCode)
		}
		s.recordFailure(module, reason)
		return
	}
	s.results = append(s.results, ModuleResult{
		Module:   module.Path,
		Variant:  module.Variant,
		All:      module.All,
		Previews: previews,
	})
}

func TargetRef(module, variant string) string {
	ref := strings.TrimSpace(module)
	if !strings.HasPrefix(ref, ":") {
		ref = ":" + ref
	}
	if trimmed := strings.TrimSpace(variant); trimmed != "" {
		ref += "@" + trimmed
	}
	return ref
}

func ListSpec(path, dir, module, variant string, all bool, env []string) runner.Spec {
	args := []string{"--no-metrics", "preview", "list"}
	if all {
		args = append(args, "--all")
	}
	args = append(args, "-f", "json", TargetRef(module, variant))
	return runner.Spec{
		Name: "Scan previews",
		Path: path,
		Args: args,
		Dir:  dir,
		Env:  env,
	}
}

type listOutput struct {
	Success     bool   `json:"success"`
	GlobalError string `json:"globalError"`
	Previews    []struct {
		MethodFqn string `json:"methodFqn"`
	} `json:"previews"`
}

func ParseListOutput(output []byte) ([]Preview, error) {
	raw := extractJSONObject(output)
	if len(raw) == 0 {
		return nil, errors.New("Unexpected Android CLI output")
	}
	var parsed listOutput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("Unexpected Android CLI output: %w", err)
	}
	if !parsed.Success {
		if parsed.GlobalError != "" {
			return nil, errors.New(parsed.GlobalError)
		}
		return nil, errors.New("Preview listing failed")
	}
	seen := map[string]bool{}
	var previews []Preview
	for _, item := range parsed.Previews {
		fqn := strings.TrimSpace(item.MethodFqn)
		if fqn == "" || seen[fqn] {
			continue
		}
		seen[fqn] = true
		previews = append(previews, Preview{FQN: fqn, File: PreviewFile(fqn)})
	}
	return previews, nil
}

func extractJSONObject(output []byte) []byte {
	start := -1
	end := -1
	for i, b := range output {
		if start < 0 {
			if b == '{' {
				start = i
			}
			continue
		}
		if b == '}' {
			end = i
		}
	}
	if start < 0 || end < start {
		return nil
	}
	return output[start : end+1]
}

func PreviewFile(fqn string) string {
	parts := strings.Split(strings.TrimSpace(fqn), ".")
	if len(parts) < 2 {
		if len(parts) == 1 && parts[0] != "" {
			return parts[0] + ".kt"
		}
		return ""
	}
	class := parts[len(parts)-2]
	if i := strings.Index(class, "$"); i >= 0 {
		class = class[:i]
	}
	base := class
	if trimmed := strings.TrimSuffix(class, "Kt"); trimmed != "" {
		base = trimmed
	}
	if base == "" {
		return ""
	}
	return base + ".kt"
}

type FileGroup struct {
	File     string
	Previews []Preview
}

func GroupByFile(previews []Preview) []FileGroup {
	byFile := map[string][]Preview{}
	var files []string
	for _, preview := range previews {
		file := preview.File
		if file == "" {
			file = preview.FQN
		}
		if _, ok := byFile[file]; !ok {
			files = append(files, file)
		}
		byFile[file] = append(byFile[file], preview)
	}
	sort.Strings(files)
	out := make([]FileGroup, 0, len(files))
	for _, file := range files {
		out = append(out, FileGroup{File: file, Previews: byFile[file]})
	}
	return out
}

func DefaultVariant(names []string) string {
	for _, name := range names {
		if strings.EqualFold(strings.TrimSpace(name), "debug") {
			return "debug"
		}
	}
	if len(names) > 0 && strings.TrimSpace(names[0]) != "" {
		return strings.TrimSpace(names[0])
	}
	return "debug"
}

func EnvList(base []string) []string {
	if base == nil {
		return os.Environ()
	}
	return base
}
