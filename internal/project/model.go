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
	KindComposeMultiplatform  Kind = "compose_multiplatform"
	KindOther                 Kind = "other"
)

type Platform string

const (
	PlatformAndroid Platform = "android"
	PlatformDesktop Platform = "desktop"
)

func ParsePlatform(value string) Platform {
	switch Platform(value) {
	case PlatformAndroid, PlatformDesktop:
		return Platform(value)
	default:
		return PlatformAndroid
	}
}

type Capabilities struct {
	Launchable bool
	Sync       bool
	Build      bool
	Run        bool
}

func ParseKind(value string) Kind {
	switch Kind(value) {
	case KindAndroidApp, KindAndroidLibrary, KindAndroidDynamicFeature, KindDesktopApp, KindComposeMultiplatform:
		return Kind(value)
	default:
		return KindOther
	}
}

func (k Kind) Capabilities() Capabilities {
	switch k {
	case KindAndroidApp, KindDesktopApp, KindComposeMultiplatform:
		return Capabilities{Launchable: true, Sync: true, Build: true, Run: true}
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

func (m Module) HasAndroid() bool {
	return m.Kind == KindAndroidApp || m.Kind == KindComposeMultiplatform
}

func (m Module) HasDesktop() bool {
	return m.Kind == KindDesktopApp || m.Kind == KindComposeMultiplatform
}

func (m Module) Targets() []Target {
	var targets []Target
	if m.HasDesktop() {
		targets = append(targets, Target{Module: m.Path, Platform: PlatformDesktop})
	}
	if m.HasAndroid() {
		for _, variant := range m.Variants {
			targets = append(targets, Target{Module: m.Path, Platform: PlatformAndroid, Variant: variant.Name})
		}
	}
	return targets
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

func (m Module) TargetCapabilities(target Target) Capabilities {
	if target.Module != m.Path {
		return Capabilities{}
	}
	switch target.Platform {
	case PlatformDesktop:
		if m.HasDesktop() {
			return Capabilities{Launchable: true, Sync: true, Build: true, Run: true}
		}
	case PlatformAndroid:
		if m.HasAndroid() && target.Variant != "" {
			if _, ok := matchesVariant(m, target.Variant); ok {
				return Capabilities{Launchable: true, Sync: true, Build: true, Run: true}
			}
		}
	}
	return Capabilities{}
}

func (m Model) TargetCapabilities(target Target) Capabilities {
	module, ok := m.Module(target.Module)
	if !ok {
		return Capabilities{}
	}
	return module.TargetCapabilities(target)
}

func (m Model) TargetValid(target Target) bool {
	return m.TargetCapabilities(target).Launchable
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

func normalizeTarget(module Module, target Target) (Target, bool) {
	if target.Module != module.Path {
		return Target{}, false
	}
	switch target.Platform {
	case PlatformDesktop:
		if module.HasDesktop() {
			return Target{Module: module.Path, Platform: PlatformDesktop}, true
		}
	case PlatformAndroid:
		if !module.HasAndroid() {
			return Target{}, false
		}
		if name, ok := matchesVariant(module, target.Variant); ok {
			return Target{Module: module.Path, Platform: PlatformAndroid, Variant: name}, true
		}
	}
	return Target{}, false
}

func preferredTarget(module Module, previous Target, remembered Target) Target {
	if target, ok := normalizeTarget(module, previous); ok {
		return target
	}
	if target, ok := normalizeTarget(module, remembered); ok {
		return target
	}
	if module.HasAndroid() {
		if name, ok := matchesVariant(module, "Debug"); ok {
			return Target{Module: module.Path, Platform: PlatformAndroid, Variant: name}
		}
	}
	if module.HasDesktop() {
		return Target{Module: module.Path, Platform: PlatformDesktop}
	}
	if module.HasAndroid() && len(module.Variants) > 0 {
		return Target{Module: module.Path, Platform: PlatformAndroid, Variant: module.Variants[0].Name}
	}
	return Target{}
}

type Target struct {
	Module   string
	Platform Platform
	Variant  string
}

func DefaultSelection() Target {
	return Target{Module: ":app", Platform: PlatformAndroid, Variant: "Debug"}
}

func ReconcileSelection(model Model, previous Target, remembered map[string]Target) Target {
	launchable := model.Launchable()
	if len(launchable) == 0 {
		return Target{}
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

	var rememberedTarget Target
	if remembered != nil {
		rememberedTarget = remembered[selected.Path]
	}
	previousTarget := Target{}
	if previous.Module == selected.Path {
		previousTarget = previous
	}
	return preferredTarget(selected, previousTarget, rememberedTarget)
}
