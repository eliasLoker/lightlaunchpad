package project

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Kind string

const (
	KindAndroidApp            Kind = "android_app"
	KindAndroidLibrary        Kind = "android_library"
	KindAndroidDynamicFeature Kind = "android_dynamic_feature"
	KindDesktopApp            Kind = "desktop_app"
	KindOther                 Kind = "other"
)

type Capabilities struct {
	Launchable bool
	Sync       bool
	Build      bool
	Run        bool
}

func ParseKind(value string) Kind {
	switch Kind(value) {
	case KindAndroidApp, KindAndroidLibrary, KindAndroidDynamicFeature, KindDesktopApp:
		return Kind(value)
	default:
		return KindOther
	}
}

func (k Kind) Capabilities() Capabilities {
	switch k {
	case KindAndroidApp:
		return Capabilities{Launchable: true, Sync: true, Build: true, Run: true}
	case KindDesktopApp:
		return Capabilities{Launchable: true}
	default:
		return Capabilities{}
	}
}

type Variant struct {
	Name string
}

func (v Variant) Title() string {
	if v.Name == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(v.Name)
	return string(unicode.ToUpper(first)) + v.Name[size:]
}

type Module struct {
	Path         string
	Name         string
	Kind         Kind
	Capabilities Capabilities
	Variants     []Variant
}

type Model struct {
	Modules []Module
}

func NewModule(path, name string, kind Kind, variants ...Variant) Module {
	return Module{
		Path:         path,
		Name:         name,
		Kind:         kind,
		Capabilities: kind.Capabilities(),
		Variants:     append([]Variant(nil), variants...),
	}
}

func NewModel(modules []Module) Model {
	out := make([]Module, 0, len(modules))
	seen := make(map[string]bool, len(modules))
	for _, module := range modules {
		if module.Path == "" || seen[module.Path] {
			continue
		}
		seen[module.Path] = true
		module.Capabilities = module.Kind.Capabilities()
		module.Variants = append([]Variant(nil), module.Variants...)
		out = append(out, module)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Path < out[j].Path
	})
	return Model{Modules: out}
}

func (m Model) Module(path string) (Module, bool) {
	for _, module := range m.Modules {
		if module.Path == path {
			return module, true
		}
	}
	return Module{}, false
}

func (m Model) Launchable() []Module {
	var out []Module
	for _, module := range m.Modules {
		if module.Capabilities.Launchable {
			out = append(out, module)
		}
	}
	return out
}

func matchesVariant(module Module, name string) (string, bool) {
	if name == "" {
		return "", false
	}
	for _, variant := range module.Variants {
		if strings.EqualFold(variant.Name, name) {
			return variant.Name, true
		}
	}
	return "", false
}

func preferredVariant(module Module, previous string, remembered string) string {
	if module.Kind != KindAndroidApp {
		return ""
	}
	if name, ok := matchesVariant(module, previous); ok {
		return name
	}
	if name, ok := matchesVariant(module, remembered); ok {
		return name
	}
	if name, ok := matchesVariant(module, "Debug"); ok {
		return name
	}
	if len(module.Variants) == 0 {
		return ""
	}
	return module.Variants[0].Name
}

type Selection struct {
	Module  string
	Variant string
}

func DefaultSelection() Selection {
	return Selection{Module: ":app", Variant: "Debug"}
}

func ReconcileSelection(model Model, previous Selection, remembered map[string]string) Selection {
	launchable := model.Launchable()
	if len(launchable) == 0 {
		return Selection{}
	}

	var selected Module
	found := false
	if previous.Module != "" {
		if module, ok := model.Module(previous.Module); ok && module.Capabilities.Launchable {
			selected = module
			found = true
		}
	}
	if !found {
		for _, module := range launchable {
			if module.Path == ":app" || module.Name == "app" {
				selected = module
				found = true
				break
			}
		}
	}
	if !found && len(launchable) == 1 {
		selected = launchable[0]
		found = true
	}
	if !found {
		selected = launchable[0]
	}

	rememberedVariant := ""
	if remembered != nil {
		rememberedVariant = remembered[selected.Path]
	}
	previousVariant := ""
	if previous.Module == selected.Path {
		previousVariant = previous.Variant
	}
	return Selection{
		Module:  selected.Path,
		Variant: preferredVariant(selected, previousVariant, rememberedVariant),
	}
}
