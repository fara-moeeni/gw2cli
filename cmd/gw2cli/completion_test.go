package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"gw2cli/internal/inventory"
	"gw2cli/pkg/gw2api"
)

type mockCompletionAPI struct {
	calls     []string
	failure   error
	alternate bool
}

func (m *mockCompletionAPI) called(ctx context.Context, call string) error {
	m.calls = append(m.calls, call)
	if errors.Is(m.failure, context.DeadlineExceeded) {
		<-ctx.Done()
		return ctx.Err()
	}
	return m.failure
}

func (m *mockCompletionAPI) GetCharacterNames(ctx context.Context) ([]string, error) {
	names := []string{"Other Character", fixtureCharacter}
	if m.alternate {
		names = []string{"Second Account"}
	}
	return names, m.called(ctx, "characters")
}

func (m *mockCompletionAPI) GetEquipmentTabsContext(ctx context.Context, name string) ([]gw2api.EquipmentTab, error) {
	title := "Equipment: Éloïse's gear"
	if m.alternate {
		title = "Second equipment"
	}
	return []gw2api.EquipmentTab{{Tab: 2, Name: title}}, m.called(ctx, "equipment "+name)
}

func (m *mockCompletionAPI) GetBuildTabsContext(ctx context.Context, name string) ([]gw2api.BuildTab, error) {
	title := "Build: Éloïse's setup"
	if m.alternate {
		title = "Second build"
	}
	return []gw2api.BuildTab{{Tab: 1, Build: gw2api.CharacterBuild{Name: title}}}, m.called(ctx, "build "+name)
}

func TestDynamicCompletionCache(t *testing.T) {
	for _, tt := range []struct {
		name        string
		first       []string
		second      []string
		requestName string
		complete    func(completionProvider, context.Context) []string
	}{
		{"characters", []string{fixtureCharacter}, nil, "characters",
			func(p completionProvider, ctx context.Context) []string { return p.characters(ctx, "é") }},
		{"equipment", []string{"2\tEquipment: Éloïse's gear"}, []string{"2\tSecond equipment"}, "equipment " + fixtureCharacter,
			func(p completionProvider, ctx context.Context) []string {
				return p.tabs(ctx, "equipment", fixtureCharacter, "2")
			}},
		{"build", []string{"1\tBuild: Éloïse's setup"}, []string{"1\tSecond build"}, "build " + fixtureCharacter,
			func(p completionProvider, ctx context.Context) []string {
				return p.tabs(ctx, "build", fixtureCharacter, "")
			}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "completion")
			api := &mockCompletionAPI{}
			p := completionProvider{"first-fixture-key", dir, api}
			ctx := context.Background()

			withoutKey := p
			withoutKey.apiKey = ""
			if got := tt.complete(withoutKey, ctx); len(got) > 0 || len(api.calls) > 0 {
				t.Fatalf("no-key completion = %q, calls = %q", got, api.calls)
			}
			if got := tt.complete(p, ctx); !slices.Equal(got, tt.first) {
				t.Fatalf("first completion = %q, want %q", got, tt.first)
			}
			api.failure = errors.New("missing permission")
			if got := tt.complete(p, ctx); !slices.Equal(got, tt.first) || !slices.Equal(api.calls, []string{tt.requestName}) {
				t.Fatalf("fresh cache = %q, calls = %q", got, api.calls)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("cache entries = %v, %v", entries, err)
			}
			hash := fmt.Sprintf("%x", sha256.Sum256([]byte(p.apiKey)))
			name := entries[0].Name()
			if !strings.HasPrefix(name, hash+"-") || strings.Contains(name, p.apiKey) {
				t.Fatalf("cache filename = %q, want only a hash for the key", name)
			}
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if err != nil || bytes.Contains(data, []byte(p.apiKey)) {
				t.Fatalf("cache data should be readable and omit the API key: %v", err)
			}
			if runtime.GOOS != "windows" {
				for _, path := range []string{dir, path} {
					info, err := os.Stat(path)
					if err != nil || info.Mode().Perm()&0077 != 0 {
						t.Fatalf("expected a private cache path: %s (%v, %v)", path, info, err)
					}
				}
			}

			expired := time.Now().Add(-completionTTL - time.Second)
			if err := os.Chtimes(path, expired, expired); err != nil {
				t.Fatal(err)
			}
			if got := tt.complete(p, ctx); len(got) > 0 || len(api.calls) != 2 {
				t.Fatalf("expired cache with API error = %q, calls = %q", got, api.calls)
			}
			api.failure = context.DeadlineExceeded
			timeout, cancel := context.WithTimeout(ctx, 25*time.Millisecond)
			defer cancel()
			if got := tt.complete(p, timeout); len(got) > 0 || len(api.calls) != 3 {
				t.Fatalf("expired cache with timeout = %q, calls = %q", got, api.calls)
			}
			api.failure = nil
			api.alternate = true
			if got := tt.complete(p, ctx); !slices.Equal(got, tt.second) || len(api.calls) != 4 {
				t.Fatalf("refreshed cache = %q, calls = %q, want %q", got, api.calls, tt.second)
			}
			otherAPI := &mockCompletionAPI{}
			other := completionProvider{"different-fixture-key", dir, otherAPI}
			if got := tt.complete(other, ctx); !slices.Equal(got, tt.first) || len(otherAPI.calls) != 1 {
				t.Fatalf("second key = %q, calls = %q, want %q", got, otherAPI.calls, tt.first)
			}
			if got := tt.complete(p, ctx); !slices.Equal(got, tt.second) || len(api.calls) != 4 {
				t.Fatalf("first key after second key lookup = %q, calls = %q", got, api.calls)
			}
		})
	}
}

func TestCompletionProtocol(t *testing.T) {
	completer := completionProvider{"fixture-token", t.TempDir(), &mockCompletionAPI{}}
	for _, tt := range []struct {
		args       []string
		contains   string
		noFileComp bool
	}{
		{[]string{"bu"}, "build\tList and show build tabs", false},
		{[]string{"build", ""}, "show\tShow a build tab's chat code", true},
		{[]string{"build", "show", "--f"}, "--format", false},
		{[]string{"build", "show", "--format", ""}, "notion\n", true},
		{[]string{"achievements", "all", "--status", ""}, "incomplete\n", true},
		{[]string{"search", "--type", ""}, "Weapon\n", true},
		{[]string{"search", "--character", "é"}, fixtureCharacter + "\n", true},
		{[]string{"equipment", "list", "é"}, fixtureCharacter + "\n", true},
		{[]string{"equipment", "show", "é"}, fixtureCharacter + "\n", true},
		{[]string{"equipment", "show", fixtureCharacter, ""}, "2\tEquipment: Éloïse's gear\n", true},
		{[]string{"build", "list", "é"}, fixtureCharacter + "\n", true},
		{[]string{"build", "show", "é"}, fixtureCharacter + "\n", true},
		{[]string{"build", "show", fixtureCharacter, ""}, "1\tBuild: Éloïse's setup\n", true},
		{[]string{"template", "dump", "é"}, fixtureCharacter + "\n", true},
		{[]string{"cache", "find", ""}, ":4\n", true},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			var output bytes.Buffer
			root := newRootCommand(&app{service: inventory.NewService(nil)}, completer)
			root.SetOut(&output)
			root.SetErr(io.Discard)
			root.SetArgs(append([]string{cobra.ShellCompRequestCmd}, tt.args...))
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			got := output.String()
			if !strings.Contains(got, tt.contains) || tt.noFileComp && !strings.HasSuffix(got, ":4\n") {
				t.Fatalf("completion output = %q, want %q with no-file directive = %t", got, tt.contains, tt.noFileComp)
			}
		})
	}
}
