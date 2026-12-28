package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"gw2cli/internal/inventory"
	"gw2cli/pkg/gw2api"
)

const (
	completionTTL     = 10 * time.Minute
	completionTimeout = 2 * time.Second
)

type completionAPI interface {
	GetCharacterNames(context.Context) ([]string, error)
	GetEquipmentTabsContext(context.Context, string) ([]gw2api.EquipmentTab, error)
	GetBuildTabsContext(context.Context, string) ([]gw2api.BuildTab, error)
}

type completionProvider struct {
	apiKey, cacheDir string
	api              completionAPI
}

type completionChoice struct {
	Value       string
	Description string `json:",omitempty"`
}

func newCompletionProvider(apiKey string) completionProvider {
	if apiKey == "" {
		return completionProvider{}
	}
	itemCache, err := inventory.GetCachePath()
	if err != nil {
		return completionProvider{}
	}
	return completionProvider{apiKey, filepath.Join(filepath.Dir(itemCache), "completion"), gw2api.NewCompletionClient(apiKey)}
}

func completionCommand(root *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{Use: "completion", Short: "Generate shell completion scripts"}
	for _, shell := range []struct {
		name     string
		generate func(io.Writer) error
	}{
		{"bash", func(w io.Writer) error { return generateBashCompletion(root, w) }},
		{"zsh", root.GenZshCompletion},
		{"fish", func(w io.Writer) error { return root.GenFishCompletion(w, true) }},
		{"powershell", root.GenPowerShellCompletionWithDesc},
	} {
		cmd.AddCommand(&cobra.Command{
			Use:   shell.name,
			Short: "Generate completion for " + shell.name,
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, _ []string) error { return shell.generate(cmd.OutOrStdout()) },
		})
	}
	return cmd
}

func generateBashCompletion(root *cobra.Command, w io.Writer) error {
	var script bytes.Buffer
	if err := root.GenBashCompletionV2(&script, true); err != nil {
		return err
	}
	// Strip the directive at the last colon, preserving any colons in tab titles.
	generated := strings.Replace(script.String(), "${out%%:*}", "${out%:*}", 1)
	if _, err := io.WriteString(w, generated); err != nil {
		return err
	}
	_, err := io.WriteString(w, `
if ! declare -F _get_comp_words_by_ref >/dev/null; then
    # Git Bash and clean Bash installations may lack bash-completion's helpers.
    __gw2cli_init_completion() {
        local i
        words=("${COMP_WORDS[@]}")
        cword=$COMP_CWORD
        for ((i=1; i<=cword; i++)); do
            if [[ ${words[i]} == = && ${words[i-1]} == --* ]]; then
                words[i-1]="${words[i-1]}=${words[i+1]-}"
                if ((i < cword)); then
                    words=("${words[@]:0:i}" "${words[@]:i+2}")
                    cword=$((cword-2))
                else
                    words=("${words[@]:0:i}" "${words[@]:i+1}")
                    cword=$((cword-1))
                fi
            fi
        done
        cur=${words[cword]-}
        prev=${words[cword-1]}
    }
fi

# Bash 3 cannot change filename fallback from inside a completion function.
if ! type -t compopt >/dev/null; then
    complete -o nospace -F __start_gw2cli gw2cli
fi
`)
	return err
}

func registerCompletions(root *cobra.Command, provider completionProvider) {
	root.AddCommand(completionCommand(root))
	disableFileCompletion(root)
	search, _, _ := root.Find([]string{"search"})
	_ = search.RegisterFlagCompletionFunc("character", func(cmd *cobra.Command, _ []string, prefix string) ([]string, cobra.ShellCompDirective) {
		return provider.characters(cmd.Context(), prefix), cobra.ShellCompDirectiveNoFileComp
	})
	// Types returned by the GW2 /v2/items endpoint.
	_ = search.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]string{
		"Armor", "Back", "Bag", "Consumable", "Container", "CraftingMaterial",
		"Gathering", "Gizmo", "JadeTechModule", "Key", "MiniPet", "PowerCore", "Relic",
		"Tool", "Trait", "Trinket", "Trophy", "UpgradeComponent", "Weapon",
	}, cobra.ShellCompDirectiveNoFileComp))
	achievements, _, _ := root.Find([]string{"achievements"})
	_ = achievements.RegisterFlagCompletionFunc("status", cobra.FixedCompletions(
		[]string{"any", "completed", "incomplete"}, cobra.ShellCompDirectiveNoFileComp))

	for _, path := range [][]string{
		{"build", "list"}, {"build", "show"}, {"equipment", "list"}, {"equipment", "show"}, {"template", "dump"},
	} {
		cmd, _, _ := root.Find(path)
		_ = cmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions(
			[]string{"markdown", "notion"}, cobra.ShellCompDirectiveNoFileComp))
		cmd.ValidArgsFunction = func(cmd *cobra.Command, args []string, prefix string) ([]string, cobra.ShellCompDirective) {
			switch {
			case len(args) == 0:
				return provider.characters(cmd.Context(), prefix), cobra.ShellCompDirectiveNoFileComp
			case len(args) == 1 && path[1] == "show":
				return provider.tabs(cmd.Context(), path[0], args[0], prefix), cobra.ShellCompDirectiveNoFileComp
			default:
				return cobra.NoFileCompletions(cmd, args, prefix)
			}
		}
	}
}

func disableFileCompletion(cmd *cobra.Command) {
	cmd.ValidArgsFunction = cobra.NoFileCompletions
	for _, child := range cmd.Commands() {
		disableFileCompletion(child)
	}
}

func (p completionProvider) characters(ctx context.Context, prefix string) []string {
	choices := p.cached(ctx, "characters", func(ctx context.Context) ([]completionChoice, error) {
		names, err := p.api.GetCharacterNames(ctx)
		var choices []completionChoice
		for _, name := range names {
			choices = append(choices, completionChoice{Value: name})
		}
		slices.SortFunc(choices, func(a, b completionChoice) int { return strings.Compare(a.Value, b.Value) })
		return choices, err
	})
	return matchingChoices(choices, prefix)
}

func (p completionProvider) tabs(ctx context.Context, kind, character, prefix string) []string {
	if character == "" || kind != "equipment" && kind != "build" {
		return nil
	}
	entry := fmt.Sprintf("%s-%x", kind, sha256.Sum256([]byte(character)))
	choices := p.cached(ctx, entry, func(ctx context.Context) ([]completionChoice, error) {
		var choices []completionChoice
		if kind == "equipment" {
			tabs, err := p.api.GetEquipmentTabsContext(ctx, character)
			for _, tab := range tabs {
				if tab.Tab > 0 {
					choices = append(choices, completionChoice{strconv.Itoa(tab.Tab), tab.Name})
				}
			}
			return choices, err
		}
		tabs, err := p.api.GetBuildTabsContext(ctx, character)
		for _, tab := range tabs {
			if tab.Tab > 0 {
				choices = append(choices, completionChoice{strconv.Itoa(tab.Tab), tab.Build.Name})
			}
		}
		return choices, err
	})
	return matchingChoices(choices, prefix)
}

func matchingChoices(choices []completionChoice, prefix string) []string {
	prefix = strings.ToLower(prefix)
	var matches []string
	for _, choice := range choices {
		if choice.Value == "" || strings.ContainsFunc(choice.Value, unicode.IsControl) ||
			!strings.HasPrefix(strings.ToLower(choice.Value), prefix) {
			continue
		}
		description := strings.Join(strings.FieldsFunc(choice.Description, unicode.IsControl), " ")
		if description != "" {
			matches = append(matches, choice.Value+"\t"+description)
		} else {
			matches = append(matches, choice.Value)
		}
	}
	return matches
}

func (p completionProvider) cached(ctx context.Context, entry string, fetch func(context.Context) ([]completionChoice, error)) []completionChoice {
	if p.apiKey == "" || p.cacheDir == "" || ctx.Err() != nil {
		return nil
	}
	path := filepath.Join(p.cacheDir, fmt.Sprintf("%x-%s.json", sha256.Sum256([]byte(p.apiKey)), entry))
	if choices, ok := readCompletionCache(path); ok {
		return choices
	}
	ctx, cancel := context.WithTimeout(ctx, completionTimeout)
	defer cancel()
	choices, err := fetch(ctx)
	if err != nil || ctx.Err() != nil || writeCompletionCache(path, choices) != nil {
		return nil
	}
	return choices
}

func readCompletionCache(path string) ([]completionChoice, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	age := time.Since(info.ModTime())
	if age < 0 || age >= completionTTL {
		return nil, false
	}
	var choices []completionChoice
	err = json.NewDecoder(f).Decode(&choices)
	return choices, err == nil
}

func writeCompletionCache(path string, choices []completionChoice) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// A private temporary file and atomic rename keep parallel completions consistent.
	f, err := os.CreateTemp(dir, ".completion-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	encodeErr := json.NewEncoder(f).Encode(choices)
	closeErr := f.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
