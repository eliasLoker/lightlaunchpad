package androidcli

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"lightlaunchpad/internal/runner"
)

type Template struct {
	Name        string
	Description string
	Tags        []string
	Default     bool
}

type CreateOptions struct {
	Path          string
	Dir           string
	Env           []string
	Template      string
	Name          string
	ApplicationID string
	Namespace     string
	SDKPath       string
}

func DefaultTemplates() []Template {
	return []Template{{Default: true}}
}

type CreateProbe struct {
	OK        bool
	Templates []Template
	Output    string
	Reason    string
}

func ProbeCreate(env Env, path string) CreateProbe {
	if strings.TrimSpace(path) == "" {
		return CreateProbe{Reason: "android create --list: empty Android CLI path"}
	}
	if env.Run == nil {
		return CreateProbe{Reason: "android create --list: command runner is not configured"}
	}
	out, err := env.Run(path, "--no-metrics", "create", "--list")
	probe := CreateProbe{Output: strings.TrimSpace(out)}
	if err != nil {
		reason := strings.TrimSpace(err.Error())
		if reason == "" {
			reason = "android create --list failed"
		}
		probe.Reason = reason
		return probe
	}
	templates, parseErr := ParseTemplateList(out)
	if parseErr != nil || len(templates) == 0 {
		probe.Templates = DefaultTemplates()
	} else {
		probe.Templates = templates
	}
	probe.OK = true
	return probe
}

func ListTemplates(env Env, path string) ([]Template, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("android create --list: empty Android CLI path")
	}
	if env.Run == nil {
		return nil, errors.New("android create --list: command runner is not configured")
	}
	out, err := env.Run(path, "--no-metrics", "create", "--list")
	if err != nil {
		reason := strings.TrimSpace(out)
		if detail := commandErrorDetail(err); detail != "" {
			if reason != "" {
				reason += ": " + detail
			} else {
				reason = detail
			}
		}
		if reason == "" {
			reason = err.Error()
		}
		return nil, fmt.Errorf("android create --list: %s", reason)
	}
	templates, parseErr := ParseTemplateList(out)
	if parseErr != nil || len(templates) == 0 {
		return DefaultTemplates(), nil
	}
	return templates, nil
}

func commandErrorDetail(err error) string {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return strings.TrimSpace(string(exitErr.Stderr))
	}
	return ""
}

type listColumns struct {
	name        int
	description int
	tags        int
}

func detectColumns(line string) (listColumns, bool) {
	lower := strings.ToLower(line)
	name := strings.Index(lower, "template name")
	if name < 0 {
		return listColumns{}, false
	}
	columns := listColumns{name: name, description: -1, tags: -1}
	if idx := strings.Index(lower, "template description"); idx >= 0 {
		columns.description = idx
	}
	if idx := strings.Index(lower, "tags"); idx >= 0 {
		columns.tags = idx
	}
	if columns.description < 0 && columns.tags < 0 {
		return listColumns{}, false
	}
	return columns, true
}

func parseColumnsLine(line string, columns listColumns) (string, string, string) {
	slice := func(start, end int) string {
		if start < 0 || start >= len(line) {
			return ""
		}
		if end < 0 || end > len(line) {
			end = len(line)
		}
		if end < start {
			return ""
		}
		return strings.TrimSpace(line[start:end])
	}
	descriptionEnd := columns.tags
	if descriptionEnd < 0 {
		descriptionEnd = -1
	}
	name := slice(columns.name, columns.description)
	if columns.description < 0 {
		name = slice(columns.name, columns.tags)
	}
	description := ""
	if columns.description >= 0 {
		description = slice(columns.description, descriptionEnd)
	}
	tags := ""
	if columns.tags >= 0 {
		tags = slice(columns.tags, -1)
	}
	return name, description, tags
}

func splitTemplateRow(line string, columns listColumns) (string, string, string) {
	name, description, tags := parseColumnsLine(line, columns)
	if name == "" || (columns.description >= 0 && description == "" && columns.tags >= 0 && tags == "") {
		fields := splitGappedFields(line)
		if len(fields) >= 3 {
			return fields[0], fields[1], fields[2]
		}
		if len(fields) == 2 {
			return fields[0], fields[1], ""
		}
	}
	return name, description, tags
}

func splitGappedFields(line string) []string {
	line = strings.TrimSpace(line)
	var fields []string
	start := 0
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' || i+1 >= len(line) || line[i+1] != ' ' {
			continue
		}
		if field := strings.TrimSpace(line[start:i]); field != "" {
			fields = append(fields, field)
		}
		for i < len(line) && line[i] == ' ' {
			i++
		}
		start = i
	}
	if field := strings.TrimSpace(line[start:]); field != "" {
		fields = append(fields, field)
	}
	return fields
}

func ParseTemplateList(output string) ([]Template, error) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	headerIndex := -1
	var columns listColumns
	for i, line := range lines {
		if cols, ok := detectColumns(line); ok {
			headerIndex = i
			columns = cols
			break
		}
	}
	if headerIndex < 0 {
		return nil, errors.New("unexpected Android CLI template list output")
	}
	var templates []Template
	for _, line := range lines[headerIndex+1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "-") {
			continue
		}
		name, description, tags := splitTemplateRow(line, columns)
		if name == "" {
			continue
		}
		template := Template{Description: description}
		if strings.HasSuffix(strings.ToLower(name), " (default)") {
			template.Name = strings.TrimSpace(name[:len(name)-len(" (default)")])
			template.Default = true
		} else {
			template.Name = name
		}
		for _, tag := range strings.Split(tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				template.Tags = append(template.Tags, tag)
			}
		}
		templates = append(templates, template)
	}
	if len(templates) == 0 {
		return nil, errors.New("unexpected Android CLI template list output")
	}
	return templates, nil
}

func (t Template) Title() string {
	if t.Name != "" {
		return t.Name
	}
	return "default"
}

func CreateArgs(opts CreateOptions) []string {
	args := []string{"--no-metrics"}
	if sdk := strings.TrimSpace(opts.SDKPath); sdk != "" {
		args = append(args, "--sdk="+sdk)
	}
	args = append(args, "create")
	if template := strings.TrimSpace(opts.Template); template != "" {
		args = append(args, template)
	}
	args = append(args, "--name="+opts.Name)
	args = append(args, "--application-id="+opts.ApplicationID)
	namespace := strings.TrimSpace(opts.Namespace)
	if namespace == "" {
		namespace = opts.ApplicationID
	}
	args = append(args, "--namespace="+namespace)
	if output := strings.TrimSpace(opts.Dir); output != "" {
		args = append(args, "--output="+output)
	}
	return args
}

func CreateSpec(opts CreateOptions) (runner.Spec, error) {
	if strings.TrimSpace(opts.Path) == "" {
		return runner.Spec{}, errors.New("create project: empty Android CLI path")
	}
	if strings.TrimSpace(opts.Name) == "" {
		return runner.Spec{}, errors.New("create project: empty project name")
	}
	if strings.TrimSpace(opts.ApplicationID) == "" {
		return runner.Spec{}, errors.New("create project: empty application id")
	}
	return runner.Spec{
		Name: "Create project",
		Path: opts.Path,
		Args: CreateArgs(opts),
		Dir:  opts.Dir,
		Env:  opts.Env,
	}, nil
}

func StartCreate(opts CreateOptions) (*runner.Session, error) {
	spec, err := CreateSpec(opts)
	if err != nil {
		return nil, err
	}
	session, err := runner.Start(spec)
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	return session, nil
}
