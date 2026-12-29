package project

import "testing"

func TestShortPath(t *testing.T) {
	home := "/Users/alex"

	tests := []struct {
		name     string
		dir      string
		home     string
		maxWidth int
		want     string
	}{
		{
			name:     "empty dir",
			dir:      "",
			home:     home,
			maxWidth: 80,
			want:     "",
		},
		{
			name:     "home itself",
			dir:      home,
			home:     home,
			maxWidth: 80,
			want:     "~",
		},
		{
			name:     "inside home",
			dir:      home + "/SystemProjects/lightlaunchpad",
			home:     home,
			maxWidth: 80,
			want:     "~/SystemProjects/lightlaunchpad",
		},
		{
			name:     "sibling with shared prefix",
			dir:      "/Users/alexander/app",
			home:     home,
			maxWidth: 80,
			want:     "/Users/alexander/app",
		},
		{
			name:     "outside home",
			dir:      "/opt/projects/app",
			home:     home,
			maxWidth: 80,
			want:     "/opt/projects/app",
		},
		{
			name:     "root",
			dir:      "/",
			home:     home,
			maxWidth: 80,
			want:     "/",
		},
		{
			name:     "fits exactly",
			dir:      home + "/SystemProjects/lightlaunchpad",
			home:     home,
			maxWidth: 31,
			want:     "~/SystemProjects/lightlaunchpad",
		},
		{
			name:     "drops leading segments",
			dir:      home + "/SystemProjects/lightlaunchpad",
			home:     home,
			maxWidth: 30,
			want:     "…/lightlaunchpad",
		},
		{
			name:     "keeps fitting middle segments",
			dir:      home + "/a/b/c",
			home:     home,
			maxWidth: 6,
			want:     "…/b/c",
		},
		{
			name:     "relative path",
			dir:      "projects/app",
			home:     home,
			maxWidth: 5,
			want:     "…/app",
		},
		{
			name:     "truncates long basename",
			dir:      home + "/verylongprojectname",
			home:     home,
			maxWidth: 10,
			want:     "…ojectname",
		},
		{
			name:     "zero max width disables truncation",
			dir:      home + "/SystemProjects/lightlaunchpad",
			home:     home,
			maxWidth: 0,
			want:     "~/SystemProjects/lightlaunchpad",
		},
		{
			name:     "no home",
			dir:      "/opt/projects/app",
			home:     "",
			maxWidth: 80,
			want:     "/opt/projects/app",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShortPath(tt.dir, tt.home, tt.maxWidth)
			if got != tt.want {
				t.Errorf("ShortPath(%q, %q, %d) = %q, want %q", tt.dir, tt.home, tt.maxWidth, got, tt.want)
			}
			if tt.maxWidth > 0 && runeLen(got) > tt.maxWidth && runeLen(tt.want) > tt.maxWidth {
				t.Errorf("ShortPath(%q, %q, %d) width = %d, want <= %d", tt.dir, tt.home, tt.maxWidth, runeLen(got), tt.maxWidth)
			}
		})
	}
}
