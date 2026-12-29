package project

import "testing"

func TestKindCapabilities(t *testing.T) {
	tests := []struct {
		kind Kind
		want Capabilities
	}{
		{KindAndroidApp, Capabilities{Launchable: true, Sync: true, Build: true, Run: true}},
		{KindDesktopApp, Capabilities{Launchable: true}},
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
	for _, kind := range []Kind{KindAndroidApp, KindAndroidLibrary, KindAndroidDynamicFeature, KindDesktopApp, KindOther} {
		if got := ParseKind(string(kind)); got != kind {
			t.Errorf("ParseKind(%q) = %q, want %q", kind, got, kind)
		}
	}
	if got := ParseKind("unknown"); got != KindOther {
		t.Errorf("ParseKind(unknown) = %q, want %q", got, KindOther)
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

func TestReconcileKeepsPreviousLaunchableModule(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}, Variant{Name: "release"}),
		NewModule(":other", "other", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Selection{Module: ":other", Variant: "Debug"}, nil)
	if got != (Selection{Module: ":other", Variant: "debug"}) {
		t.Errorf("selection = %+v", got)
	}
}

func TestReconcileSkipsNonLaunchablePreviousModule(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Selection{Module: ":lib", Variant: "Debug"}, nil)
	if got != (Selection{Module: ":app", Variant: "debug"}) {
		t.Errorf("selection = %+v", got)
	}
}

func TestReconcilePrefersAppModule(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":alpha", "alpha", KindAndroidApp, Variant{Name: "debug"}),
		NewModule(":apps:app", "app", KindAndroidApp, Variant{Name: "debug"}),
	})
	got := ReconcileSelection(model, Selection{Module: ":missing", Variant: "Debug"}, nil)
	if got.Module != ":apps:app" {
		t.Errorf("module = %q", got.Module)
	}
}

func TestReconcilePrefersOnlyLaunchableThenFirstByPath(t *testing.T) {
	only := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":zeta", "zeta", KindDesktopApp),
	})
	if got := ReconcileSelection(only, DefaultSelection(), nil); got.Module != ":zeta" || got.Variant != "" {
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
	got := ReconcileSelection(model, Selection{Module: ":app", Variant: "stale"}, map[string]string{":app": "stale"})
	if got.Variant != "debug" {
		t.Errorf("default variant = %q", got.Variant)
	}

	got = ReconcileSelection(model, Selection{Module: ":other"}, map[string]string{":other": "prod"})
	if got.Variant != "prod" {
		t.Errorf("remembered variant = %q", got.Variant)
	}

	got = ReconcileSelection(model, Selection{Module: ":other", Variant: "prod"}, map[string]string{":other": "staging"})
	if got.Variant != "prod" {
		t.Errorf("current variant should win over remembered: %q", got.Variant)
	}

	noDebug := NewModel([]Module{
		NewModule(":app", "app", KindAndroidApp, Variant{Name: "release"}, Variant{Name: "staging"}),
	})
	got = ReconcileSelection(noDebug, Selection{Module: ":app"}, nil)
	if got.Variant != "release" {
		t.Errorf("first variant = %q", got.Variant)
	}
}

func TestReconcileNoLaunchableTarget(t *testing.T) {
	model := NewModel([]Module{
		NewModule(":lib", "lib", KindAndroidLibrary),
		NewModule(":feature", "feature", KindAndroidDynamicFeature),
	})
	if got := ReconcileSelection(model, DefaultSelection(), nil); got != (Selection{}) {
		t.Errorf("selection = %+v", got)
	}
}
