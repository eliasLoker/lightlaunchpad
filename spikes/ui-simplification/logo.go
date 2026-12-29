package main

import "strings"

const AppVersion = "v0.3.2"

func styledAndroidHead() [3]string {
	return [3]string{
		Brand.Render("╲▄▄▄╱"),
		Brand.Render("▐") + OrangeText.Render("● ●") + Brand.Render("▌"),
		Brand.Render("▀▀▀▀▀"),
	}
}

func renderBrandTitle() string {
	var b strings.Builder
	for _, r := range "LightLaunchpad" {
		if r == 'A' {
			b.WriteString(WordmarkAccent.Render(string(r)))
			continue
		}
		b.WriteString(Title.Render(string(r)))
	}
	return b.String()
}

func renderBrandPath(path string) string {
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return AccentText.Render(path)
	}
	return PathMuted.Render(path[:i+1]) + AccentText.Render(path[i+1:])
}
