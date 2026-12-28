package main

import (
	"strings"
	"testing"
)

func TestTemplateOptions(t *testing.T) {
	tests := []struct {
		action string
		args   []string
		format string
		short  bool
		tab    int
		err    string
	}{
		{"show", []string{"Fixture Name", "2"}, "notion", true, 2, ""},
		{"list", []string{"Fixture Name"}, "markdown", false, 0, ""},
		{"show", []string{"Fixture Name", "1"}, "markdown", false, 1, ""},
		{"dump", []string{"Fixture Name"}, "markdown", true, 0, ""},
		{"show", []string{"Fixture Name", "0"}, "markdown", false, 0, "positive tab number"},
		{"list", []string{"Fixture Name"}, "json", false, 0, "unknown format"},
		{"dump", nil, "markdown", false, 0, "usage"},
	}
	for _, tt := range tests {
		t.Run(tt.action+" "+strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := parseTemplateOptions(tt.action, tt.args, tt.format, tt.short)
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
