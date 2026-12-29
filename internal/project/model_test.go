package project

import "testing"

func TestKindCapabilities(t *testing.T) {
	tests := []struct {
		kind Kind
		want Capabilities
	}{
		{KindAndroidApp, Capabilities{Launchable: true, Sync: true, Build: true, Run: true}},
		{KindDesktopApp, Capabilities{Launchable: true, Sync: true, Build: true, Run: true}},
		{KindComposeMultiplatform, Capabilities{Launchable: true, Sync: true, Build: true, Run: true}},
		{KindAndroidLibrary, Capabilities{}},
		{KindAndroidDynamicFeature, Capabilities{}},
		{KindOther, Capabilities{}},
	}
	for _, tc := range tests {
		if got := tc.kind.Capabilities(); got != tc.want {
			t.Errorf("%s capabilities = %+v, want %+v", tc.kind, got, tc.want)
		}
	}
}

func TestParseKind(t *testing.T) {
	for _, kind := range []Kind{KindAndroidApp, KindAndroidLibrary, KindAndroidDynamicFeature, KindDesktopApp, KindComposeMultiplatform, KindOther} {
		if got := ParseKind(string(kind)); got != kind {
			t.Errorf("ParseKind(%q) = %q, want %q", kind, got, kind)
		}
	}
	if got := ParseKind("unknown"); got != KindOther {
		t.Errorf("ParseKind(unknown) = %q, want %q", got, KindOther)
	}
}

func TestModuleTargets(t *testing.T) {
	android := NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}, Variant{Name: "release"})
	if got := android.Targets(); len(got) != 2 || got[0].Platform != PlatformAndroid || got[0].Variant != "debug" {
		t.Errorf("android targets = %+v", got)
	}
	desktop := NewModule(":desktop", "desktop", KindDesktopApp)
	if got := desktop.Targets(); len(got) != 1 || got[0] != (Target{Module: ":desktop", Platform: PlatformDesktop}) {
		t.Errorf("desktop targets = %+v", got)
	}
	mixed := NewModule(":composeApp", "composeApp", KindComposeMultiplatform, Variant{Name: "debug"}, Variant{Name: "release"})
	got := mixed.Targets()
	if len(got) != 3 {
		t.Fatalf("mixed targets = %+v", got)
	}
	if got[0] != (Target{Module: ":composeApp", Platform: PlatformDesktop}) ||
		got[1] != (Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "debug"}) ||
		got[2] != (Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "release"}) {
		t.Errorf("mixed targets = %+v", got)
	}
}

func TestNewModelSortsDeduplicatesAndCopies(t *testing.T) {
	modules := []Module{
		NewModule(":z", "z", KindOther),
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}),
		NewModule(":app", "duplicate", KindAndroidLibrary),
		NewModule("", "empty", KindOther),
	}
	model := NewModel(modules)
	if len(model.Modules) != 2 {
		t.Fatalf("modules = %+v", model.Modules)
	}
	if model.Modules[0].Path != ":app" || model.Modules[1].Path != ":z" {
		t.Errorf("order = %q, %q", model.Modules[0].Path, model.Modules[1].Path)
	}
	if !model.Modules[0].Capabilities.Sync {
		t.Error("capabilities should be derived from kind")
	}
	modules[1].Variants[0].Name = "changed"
	if model.Modules[0].Variants[0].Name != "debug" {
		t.Error("variants should be copied")
	}
}

func TestVariantTitle(t *testing.T) {
	tests := map[string]string{
		"debug":     "Debug",
		"freeDebug": "FreeDebug",
		"":          "",
	}
	for name, want := range tests {
		if got := (Variant{Name: name}).Title(); got != want {
			t.Errorf("Title(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestReconcileKeepsPreviousTarget(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}, Variant{Name: "release"}),
		NewModule(":other", "other", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Target{Module: ":other", Platform: PlatformAndroid, Variant: "Debug"}, nil)
	if got != (Target{Module: ":other", Platform: PlatformAndroid, Variant: "debug"}) {
		t.Errorf("selection = %+v", got)
	}
}

func TestReconcileSkipsNonLaunchablePreviousModule(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Target{Module: ":lib", Platform: PlatformAndroid, Variant: "Debug"}, nil)
	if got != (Target{Module: ":app", Platform: PlatformAndroid, Variant: "debug"}) {
		t.Errorf("selection = %+v", got)
	}
}

func TestReconcilePrefersAppModule(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":alpha", "alpha", KindAndroidApp, Variant{Name: "debug"}),
		NewModule(":apps:app", "app", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Target{Module: ":missing", Platform: PlatformAndroid, Variant: "Debug"}, nil)
	if got.Module != ":apps:app" {
		t.Errorf("module = %q", got.Module)
	}
}

func TestReconcilePrefersOnlyLaunchableThenFirstByPath(t *testing.T) {
	only := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":zeta", "zeta", KindDesktopApp),
	})
	if got := ReconcileSelection(only, DefaultSelection(), nil); got.Module != ":zeta" || got.Platform != PlatformDesktop || got.Variant != "" {
		t.Errorf("only launchable selection = %+v", got)
	}

	multiple := NewModel([]Module{
		NewModule(":zeta", "zeta", KindAndroidApp, Variant{Name: "debug"}),
		NewModule(":beta", "beta", KindAndroidApp, Variant{Name: "debug"}),
	})
	if got := ReconcileSelection(multiple, DefaultSelection(), nil); got.Module != ":beta" {
		t.Errorf("first launchable selection = %+v", got)
	}
}

func TestReconcileVariantDefaultsAndMemory(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "release"}, Variant{Name: "debug"}, Variant{Name: "freeDebug"}),
		NewModule(":other", "other", KindAndroidApp, Variant{Name: "staging"}, Variant{Name: "prod"}),
	})
	got := ReconcileSelection(model, Target{Module: ":app", Platform: PlatformAndroid, Variant: "stale"}, map[string]Target{
		":app": {Module: ":app", Platform: PlatformAndroid, Variant: "stale"},
	})
	if got.Variant != "debug" {
		t.Errorf("default variant = %q", got.Variant)
	}

	got = ReconcileSelection(model, Target{Module: ":other"}, map[string]Target{
		":other": {Module: ":other", Platform: PlatformAndroid, Variant: "prod"},
	})
	if got.Variant != "prod" {
		t.Errorf("remembered variant = %q", got.Variant)
	}

	got = ReconcileSelection(model, Target{Module: ":other", Platform: PlatformAndroid, Variant: "prod"}, map[string]Target{
		":other": {Module: ":other", Platform: PlatformAndroid, Variant: "staging"},
	})
	if got.Variant != "prod" {
		t.Errorf("current variant should win over remembered: %q", got.Variant)
	}

	noDebug := NewModel([]Module{
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "release"}, Variant{Name: "staging"}),
	})
	got = ReconcileSelection(noDebug, Target{Module: ":app", Platform: PlatformAndroid}, nil)
	if got.Variant != "release" {
		t.Errorf("first variant = %q", got.Variant)
	}
}

func TestReconcileMixedModuleDefaultsToAndroidDebug(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":composeApp", "composeApp", KindComposeMultiplatform, Variant{Name: "release"}, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Target{}, nil)
	if got != (Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "debug"}) {
		t.Errorf("mixed default = %+v", got)
	}

	remembered := map[string]Target{
		":composeApp": {Module: ":composeApp", Platform: PlatformDesktop},
	}
	got = ReconcileSelection(model, Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "release"}, nil)
	if got.Variant != "release" {
		t.Errorf("previous target = %+v", got)
	}
	got = ReconcileSelection(model, Target{}, remembered)
	if got != (Target{Module: ":composeApp", Platform: PlatformDesktop}) {
		t.Errorf("remembered desktop = %+v", got)
	}
}

func TestReconcileNoLaunchableTarget(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":feature", "feature", KindAndroidDynamicFeature),
	})
	if got := ReconcileSelection(model, DefaultSelection(), nil); got != (Target{}) {
		t.Errorf("selection = %+v", got)
	}
}

func TestTargetCapabilities(t *testing.T) {
	mixed := NewModule(":composeApp", "composeApp", KindComposeMultiplatform, Variant{Name: "debug"})
	if caps := mixed.TargetCapabilities(Target{Module: ":composeApp", Platform: PlatformDesktop}); !caps.Launchable || !caps.Run || !caps.Build {
		t.Errorf("desktop target capabilities = %+v", caps)
	}
	if caps := mixed.TargetCapabilities(Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "debug"}); !caps.Run {
		t.Errorf("android target capabilities = %+v", caps)
	}
	if caps := mixed.TargetCapabilities(Target{Module: ":composeApp", Platform: PlatformAndroid, Variant: "missing"}); caps != (Capabilities{}) {
		t.Errorf("unknown variant capabilities = %+v", caps)
	}
	android := NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"})
	if caps := android.TargetCapabilities(Target{Module: ":app", Platform: PlatformDesktop}); caps != (Capabilities{}) {
		t.Errorf("android app desktop capabilities = %+v", caps)
	}
}
