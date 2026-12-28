package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gw2cli/internal/inventory"
	"gw2cli/pkg/gw2api"
)

func TestNormalizeLegacyFlags(t *testing.T) {
	for _, name := range []string{"type", "character", "status", "format", "short", "verbose", "help", "version"} {
		t.Run(name, func(t *testing.T) {
			for _, suffix := range []string{"", "=value", "="} {
				arg := "-" + name + suffix
				input := []string{arg}
				if got := normalizeLegacyFlags(input); !slices.Equal(got, []string{"-" + arg}) || input[0] != arg {
					t.Fatalf("normalize %q = %q, input = %q", arg, got, input)
				}
			}
		})
	}

	for _, flag := range []string{"type", "character", "status", "format"} {
		for _, prefix := range []string{"-", "--"} {
			input := []string{prefix + flag, "-short", "-verbose=false"}
			want := []string{"--" + flag, "-short", "--verbose=false"}
			if got := normalizeLegacyFlags(input); !slices.Equal(got, want) {
				t.Errorf("normalize %q = %q, want %q", input, got, want)
			}
		}
	}

	input := []string{"search", "literal -type", "-type-extra", "-type=-status", "--character=-format", "-sh", "--", "-type", "-verbose=true"}
	want := []string{"search", "literal -type", "-type-extra", "--type=-status", "--character=-format", "-sh", "--", "-type", "-verbose=true"}
	if got := normalizeLegacyFlags(input); !slices.Equal(got, want) {
		t.Errorf("normalize %q = %q, want %q", input, got, want)
	}
}

func TestDocumentedCommands(t *testing.T) {
	useCommandCaches(t)
	tests := []struct {
		args []string
		want string
	}{
		{nil, "Available Commands:"},
		{[]string{"version"}, "GW2CLI version " + Version},
		{[]string{"--version"}, "GW2CLI version " + Version},
		{[]string{"-version=true"}, "GW2CLI version " + Version},
		{[]string{"--help"}, "Available Commands:"},
		{[]string{"search", "-help"}, "--type"},
		{[]string{"account"}, "Fixture.1234"},
		{[]string{"-verbose", "account"}, "Fixture.1234"},
		{[]string{"search", "Sword"}, "Silver Sword"},
		{[]string{"search", "-character", fixtureCharacter}, fixtureCharacter},
		{[]string{"list", "types"}, "Armor"},
		{[]string{"list", "characters"}, fixtureCharacter},
		{[]string{"list", "account"}, "Fixture.1234"},
		{[]string{"wallet"}, "Fine Rift"},
		{[]string{"wallet", "Fine", "Rift"}, "Fine Rift"},
		{[]string{"wallet", "78"}, "Fine Rift"},
		{[]string{"tp", "delivery"}, "Ready for Pickup"},
		{[]string{"tp", "orders"}, "Active Orders"},
		{[]string{"tp", "history"}, "Recent Transactions"},
		{[]string{"tp", "price", "Silver", "Sword"}, "Highest Buy Order"},
		{[]string{"tp", "price", "1"}, "Silver Sword"},
		{[]string{"exchange"}, "Current Gem Exchange Rates"},
		{[]string{"exchange", "gems", "400"}, "400"},
		{[]string{"exchange", "coins", "1000000"}, "100"},
		{[]string{"legendary"}, "Silver Sword"},
		{[]string{"legendary", "Silver"}, "Silver Sword"},
		{[]string{"cache", "update"}, "cached 3 items"},
		{[]string{"cache", "find", "Silver", "Sword"}, "Silver Sword"},
		{[]string{"recipes"}, "Silver Sword"},
		{[]string{"recipes", "find", "Silver", "Sword"}, "Silver Sword"},
		{[]string{"recipes", "ingredient", "Sword Pattern"}, "Using Ingredient"},
		{[]string{"collection"}, "Account Collections Summary"},
		{[]string{"collection", "skins", "Dragon"}, "Dragon Skin"},
		{[]string{"collection", "dyes"}, "no dyes unlocked"},
		{[]string{"collection", "minis"}, "no minis unlocked"},
		{[]string{"collection", "mounts"}, "no mounts unlocked"},
		{[]string{"collection", "outfits"}, "no outfits unlocked"},
		{[]string{"collection", "novelties"}, "no novelties unlocked"},
		{[]string{"collection", "finishers"}, "no finishers unlocked"},
		{[]string{"daily"}, "Wizard's Vault: Daily"},
		{[]string{"daily", "fractals"}, "Daily Fractals"},
		{[]string{"daily", "bosses"}, "behemoth"},
		{[]string{"daily", "wizardsvault"}, "Wizard's Vault: Daily"},
		{[]string{"weekly"}, "Wizard's Vault: Weekly"},
		{[]string{"achievements"}, "Achievement Summary"},
		{[]string{"achievements", "all"}, "Completed Fixture"},
		{[]string{"achievements", "update-cache"}, "cached 2 achievements"},
		{[]string{"achievements", "find", "Pending Fixture"}, "Pending Fixture"},
		{[]string{"achievements", "masteries"}, "Total Luck"},
		{[]string{"achievements", "convergences"}, "Pending Fixture"},
		{[]string{"achievements", "raids"}, "Pending Fixture"},
		{[]string{"achievements", "fractals"}, "Pending Fixture"},
		{[]string{"achievements", "strikes"}, "Pending Fixture"},
		{[]string{"achievements", "pvp"}, "Pending Fixture"},
		{[]string{"achievements", "wvw"}, "Pending Fixture"},
		{[]string{"equipment", "list", fixtureCharacter}, "Fixture Tab"},
		{[]string{"equipment", "show", fixtureCharacter, "1"}, "| Slot | Item |"},
		{[]string{"equipment", "show", "-format=notion", fixtureCharacter, "1", "-short"}, "- Gears:"},
		{[]string{"build", "list", fixtureCharacter, "--format", "notion"}, "| Tab | Title | Active | Build code |"},
		{[]string{"build", "show", fixtureCharacter, "1", "-format", "notion"}, "```\n[&DQ"},
		{[]string{"template", "dump", fixtureCharacter, "--short", "--format", "notion"}, "| Fixture Tab | 1 | 1 (active) |"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			apiKey := "fixture-token"
			if slices.Contains([]string{"tp price", "daily bosses", "daily fractals", "cache update", "cache find", "achievements update-cache"},
				strings.Join(tt.args[:min(len(tt.args), 2)], " ")) || len(tt.args) > 0 && tt.args[0] == "exchange" {
				apiKey = ""
			}
			got, err := runFixtureCommand(t, apiKey, tt.args...)
			if err != nil || !strings.Contains(got, tt.want) {
				t.Fatalf("output = %q, error = %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestPositionalFilters(t *testing.T) {
	useCommandCaches(t)
	tests := []struct {
		args     []string
		want     string
		unwanted string
	}{
		{[]string{"search", "sword", "-type", "Weapon"}, "Silver Sword", "Sword Pattern"},
		{[]string{"search", "sword", "--character", fixtureCharacter, "-type=Weapon"}, "Silver Sword", "Second Sword"},
		{[]string{"search", "--character", "-type"}, "No items found", "unknown"},
		{[]string{"search", "--", "-type"}, "No items found", "unknown"},
		{[]string{"achievements", "all", "--status=incomplete"}, "Pending Fixture", "Completed Fixture"},
		{[]string{"achievements", "-status", "completed", "all"}, "Completed Fixture", "Pending Fixture"},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			got, err := runFixtureCommand(t, "fixture-token", tt.args...)
			if err != nil || !strings.Contains(got, tt.want) || strings.Contains(got, tt.unwanted) {
				t.Fatalf("output = %q, error = %v, want %q without %q", got, err, tt.want, tt.unwanted)
			}
		})
	}
}

func TestCobraHelpShowsDoubleDashFlags(t *testing.T) {
	for _, args := range [][]string{{"-help"}, {"search", "-h"}, {"achievements", "all", "--help"}, {"equipment", "show", "--help"}} {
		got, err := runFixtureCommand(t, "", args...)
		if err != nil || !strings.Contains(got, "--help") {
			t.Fatalf("help for %q = %q, %v", args, got, err)
		}
		for _, legacy := range []string{"-h", "-v", "-help", "-verbose", "-version", "-type", "-character", "-status", "-format", "-short"} {
			if slices.Contains(strings.Fields(got), legacy) {
				t.Errorf("help for %q exposes %s", args, legacy)
			}
		}
	}
}

func TestCobraTemplateValidation(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"build", "show", fixtureCharacter, "0"}, "positive tab number"},
		{[]string{"equipment", "show", fixtureCharacter, "99"}, "tab 99 is unavailable"},
		{[]string{"build", "list", fixtureCharacter, "--short"}, "unknown flag: --short"},
		{[]string{"build", "list", fixtureCharacter, "--details"}, "unknown flag: --details"},
		{[]string{"equipment", "show", fixtureCharacter, "1", "--details"}, "unknown flag: --details"},
		{[]string{"template", "dump", fixtureCharacter, "--details"}, "unknown flag: --details"},
		{[]string{"build", "list", fixtureCharacter, "--format", "json"}, "unknown format"},
		{[]string{"template", "dump"}, "usage"},
	} {
		_, err := runFixtureCommand(t, "fixture-token", test.args...)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%q error = %v, want %q", test.args, err, test.want)
		}
	}
}

func TestCobraBuildShowDetails(t *testing.T) {
	const code = "[&DQgAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=]"
	for _, tt := range []struct {
		name string
		args []string
		link string
	}{
		{"markdown", nil, "`" + code + "`"},
		{"notion", []string{"--format", "notion"}, "```\n" + code + "\n```"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"build", "show", fixtureCharacter, "1"}, tt.args...)
			want := "# Build tab 1 — Fixture Tab\n\n" + tt.link + "\n"
			got, err := runFixtureCommand(t, "fixture-token", args...)
			if err != nil || got != want {
				t.Fatalf("plain build show = %q, %v; want %q", got, err, want)
			}
			got, err = runFixtureCommand(t, "fixture-token", append(args, "--details")...)
			if err != nil || !strings.HasPrefix(got, want+"\n## Skills\n") || !strings.Contains(got, "\n## Specializations\n") {
				t.Fatalf("detailed build show = %q, %v", got, err)
			}
		})
	}
}

const fixtureCharacter = "Éloïse d'Arc"

const fixtureItems = `[{"id":1,"name":"Silver Sword","type":"Weapon"},{"id":2,"name":"Sword Pattern","type":"Armor"},{"id":3,"name":"Second Sword","type":"Weapon"}]`
const fixtureAchievements = `[{"id":21,"name":"Completed Fixture"},{"id":22,"name":"Pending Fixture"}]`

func useCommandCaches(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	config := filepath.Join(dir, ".config", "gw2cli")
	if err := os.MkdirAll(config, 0700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"items.json":        `{"items":` + fixtureItems + `}`,
		"achievements.json": `{"achievements":` + fixtureAchievements + `}`,
	} {
		if err := os.WriteFile(filepath.Join(config, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

type commandFixtureTransport struct{ t *testing.T }

func (transport commandFixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	path := strings.TrimPrefix(req.URL.Path, "/v2")
	body, ok := commandResponse(path, req.URL.Query().Get("ids"))
	if !ok {
		transport.t.Errorf("unexpected API request: %s", req.URL)
		return &http.Response{StatusCode: http.StatusBadRequest, Body: io.NopCloser(strings.NewReader(""))}, nil
	}
	authenticated := path == "/account" || strings.HasPrefix(path, "/account/") ||
		strings.HasPrefix(path, "/characters") || strings.HasPrefix(path, "/commerce/transactions/") ||
		path == "/tokeninfo" || path == "/commerce/delivery"
	if authenticated && req.Header.Get("Authorization") != "Bearer fixture-token" {
		transport.t.Errorf("request to %s missing fixture authorization", path)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

func commandResponse(path, ids string) (string, bool) {
	switch path {
	case "/items":
		if ids == "" {
			return `[1,2,3]`, true
		}
		return fixtureItems, true
	case "/achievements":
		if ids == "" {
			return `[21,22]`, true
		}
		return fixtureAchievements, true
	case "/commerce/exchange/gems", "/commerce/exchange/coins":
		return `{"quantity":100,"coins_per_gem":10000}`, true
	}
	body, ok := commandResponses[path]
	return body, ok
}

var commandResponses = map[string]string{
	"/account":                             `{"name":"Fixture.1234"}`,
	"/account/inventory":                   `[]`,
	"/account/bank":                        `[]`,
	"/account/materials":                   `[]`,
	"/characters":                          `[{"name":"` + fixtureCharacter + `","equipment":[{"id":1},{"id":2}]},{"name":"Other","equipment":[{"id":3}]}]`,
	"/account/wallet":                      `[{"id":78,"value":10}]`,
	"/currencies":                          `[{"id":78,"name":"Fine Rift"}]`,
	"/commerce/delivery":                   `{"coins":100}`,
	"/commerce/transactions/current/buys":  `[]`,
	"/commerce/transactions/current/sells": `[]`,
	"/commerce/transactions/history/buys":  `[]`,
	"/commerce/transactions/history/sells": `[]`,
	"/commerce/prices":                     `[{"id":1,"buys":{"unit_price":100},"sells":{"unit_price":200}}]`,
	"/account/legendaryarmory":             `[{"id":1,"count":1}]`,
	"/account/recipes":                     `[7]`,
	"/recipes/search":                      `[7]`,
	"/recipes":                             `[{"id":7,"output_item_id":1,"ingredients":[{"item_id":2,"count":1}]}]`,
	"/account/skins":                       `[1]`,
	"/skins":                               `[{"id":1,"name":"Dragon Skin"}]`,
	"/account/dyes":                        `[]`,
	"/account/minis":                       `[]`,
	"/account/mounts/skins":                `[]`,
	"/account/mounts/types":                `[]`,
	"/account/outfits":                     `[]`,
	"/account/novelties":                   `[]`,
	"/account/finishers":                   `[]`,
	"/worldbosses":                         `["behemoth"]`,
	"/account/worldbosses":                 `[]`,
	"/account/dungeons":                    `[]`,
	"/dungeons":                            `[]`,
	"/achievements/daily":                  `{}`,
	"/account/wizardsvault/daily":          `{}`,
	"/account/wizardsvault/weekly":         `{}`,
	"/account/raids":                       `[]`,
	"/raids":                               `[]`,
	"/account/achievements":                `[{"id":21,"done":true}]`,
	"/achievements/categories":             `[{"id":1,"name":"Fixture category","achievements":[22]}]`,
	"/achievements/groups":                 `[{"name":"Convergences Raids Fractals Strikes PvP WvW","categories":[1]}]`,
	"/account/mastery/points":              `{}`,
	"/account/luck":                        `[]`,
	"/tokeninfo":                           `{"permissions":["account","builds","characters"]}`,
	"/characters/" + fixtureCharacter + "/equipmenttabs": `[{"tab":1,"name":"Fixture Tab","is_active":true}]`,
	"/characters/" + fixtureCharacter + "/buildtabs": `[{"tab":1,"build":{"name":"Fixture Tab","profession":"Necromancer",
		"specializations":[{},{},{}],"skills":{"utilities":[null,null,null]},"aquatic_skills":{"utilities":[null,null,null]}}}]`,
	"/professions": `[{"id":"Necromancer","code":8}]`,
}

func runFixtureCommand(t *testing.T, apiKey string, args ...string) (string, error) {
	t.Helper()
	output, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	stdout := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = stdout }()

	client := gw2api.NewClientWithHTTPClient(apiKey, &http.Client{Transport: commandFixtureTransport{t}})
	root := newRootCommand(&app{apiKey: apiKey, client: client, service: inventory.NewService(client)}, completionProvider{})
	root.SetOut(output)
	root.SetArgs(normalizeLegacyFlags(args))
	runErr := root.Execute()
	if _, err := output.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if runErr != nil {
		return string(data), fmt.Errorf("run %q: %w", args, runErr)
	}
	return string(data), nil
}
