package main

import (
	"strings"
	"testing"
)

func TestTemplateOptions(t *testing.T) {
	tests := []struct {
		kind  string
		args  []string
		short bool
		tab   int
		err   string
	}{
		{"equipment", []string{"show", "Fixture Name", "2", "--short", "--format", "notion"}, true, 2, ""},
		{"equipment", []string{"list", "--format=markdown", "Fixture Name"}, false, 0, ""},
		{"build", []string{"show", "Fixture Name", "1"}, false, 1, ""},
		{"template", []string{"dump", "--short", "Fixture Name"}, true, 0, ""},
		{"build", []string{"list", "Fixture Name", "--short"}, false, 0, "flag provided but not defined"},
		{"build", []string{"show", "Fixture Name", "0"}, false, 0, "positive tab number"},
		{"build", []string{"list", "Fixture Name", "--format", "json"}, false, 0, "unknown format"},
		{"template", []string{"dump"}, false, 0, "usage"},
	}
	for _, tt := range tests {
		t.Run(tt.kind+" "+strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := parseTemplateOptions(tt.kind, tt.args)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("error = %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil || got.short != tt.short || got.tab != tt.tab || got.character != "Fixture Name" || got.renderer == nil {
				t.Fatalf("options = %+v, error = %v", got, err)
			}
		})
	}
}
