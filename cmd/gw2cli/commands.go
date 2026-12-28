package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"gw2cli/internal/inventory"
	"gw2cli/pkg/gw2api"
)

func run(args []string, apiKey string) error {
	client := gw2api.NewClient(apiKey)
	a := &app{apiKey: apiKey, client: client, service: inventory.NewService(client)}
	root := newRootCommand(a, newCompletionProvider(apiKey))
	if len(args) > 0 && (args[0] == cobra.ShellCompRequestCmd || args[0] == cobra.ShellCompNoDescRequestCmd) {
		root.SetErr(io.Discard)
		// The last argument is the unfinished word, so preserve it as typed.
		root.SetArgs(append(normalizeLegacyFlags(args[:len(args)-1]), args[len(args)-1]))
	} else {
		root.SetArgs(normalizeLegacyFlags(args))
	}
	return root.Execute()
}

func newRootCommand(a *app, completer completionProvider) *cobra.Command {
	root := &cobra.Command{
		Use:           "gw2cli",
		Short:         "Query Guild Wars 2 account and game data",
		Version:       Version,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.SetVersionTemplate("GW2CLI version {{.Version}}\n")
	root.Flags().Bool("version", false, "Show the GW2CLI version")
	root.PersistentFlags().Bool("help", false, "Show help")
	root.PersistentFlags().BoolVar(&a.service.Verbose, "verbose", false, "Show diagnostic and progress details")

	var itemType, character string
	search := command("search [term]", "Search account inventory", func(args []string) error {
		return a.runSearch(args, itemType, character)
	})
	search.Flags().StringVar(&itemType, "type", "", "Filter by item type")
	search.Flags().StringVar(&character, "character", "", "Filter by character name or location")

	var status string
	achievements := commandGroup("achievements", "Track achievement progress and masteries", func(args []string) error {
		return a.runAchievements(args, status)
	},
		subcommand{"all", "List achievement progress"},
		subcommand{"find <term>", "Find achievements by name"},
		subcommand{"update-cache", "Refresh the achievement cache"},
		subcommand{"masteries", "Show mastery points and luck"},
		subcommand{"convergences", "Show convergence achievements"},
		subcommand{"raids", "Show raid achievements"},
		subcommand{"fractals", "Show fractal achievements"},
		subcommand{"strikes", "Show strike achievements"},
		subcommand{"pvp", "Show PvP achievements"},
		subcommand{"wvw", "Show WvW achievements"},
	)
	// Accept the filter on either side of the subcommand.
	achievements.PersistentFlags().StringVar(&status, "status", "any", "Filter by status (any, completed, incomplete)")

	root.AddCommand(
		&cobra.Command{
			Use:   "version",
			Short: "Show the GW2CLI version",
			Run:   func(cmd *cobra.Command, _ []string) { fmt.Fprintf(cmd.OutOrStdout(), "GW2CLI version %s\n", Version) },
		},
		command("account", "Show the account summary", a.runAccount),
		search,
		command("wallet [term]", "Show wallet balances", a.runWallet),
		command("legendary [term]", "Show items in the Legendary Armory", a.runLegendary),
		command("weekly", "Show weekly raid and Wizard's Vault status", a.runWeekly),
		achievements,
		commandGroup("list", "List account information", a.runList,
			subcommand{"types", "List item types in the account inventory"},
			subcommand{"characters", "List characters"},
			subcommand{"account", "Show the account summary"},
		),
		commandGroup("tp", "Query the Trading Post", a.runTP,
			subcommand{"delivery", "Show items and coins waiting for pickup"},
			subcommand{"orders", "Show active orders"},
			subcommand{"history", "Show transaction history"},
			subcommand{"price <name or ID>", "Look up current prices"},
		),
		commandGroup("recipes", "List and search unlocked recipes", a.runRecipes,
			subcommand{"find <term>", "Find recipes by name"},
			subcommand{"ingredient <term>", "Find recipes that use an ingredient"},
		),
		commandGroup("collection", "Show account collections", a.runCollection,
			subcommand{"skins [filter]", "List unlocked skins"},
			subcommand{"dyes [filter]", "List unlocked dyes"},
			subcommand{"minis [filter]", "List unlocked miniatures"},
			subcommand{"mounts [filter]", "List unlocked mount skins"},
			subcommand{"outfits [filter]", "List unlocked outfits"},
			subcommand{"novelties [filter]", "List unlocked novelties"},
			subcommand{"finishers [filter]", "List unlocked finishers"},
		),
		commandGroup("daily", "Show daily objectives", a.runDaily,
			subcommand{"bosses", "List world bosses"},
			subcommand{"fractals", "Show fractal dailies"},
			subcommand{"wizardsvault", "Show daily Wizard's Vault objectives"},
		),
		commandGroup("exchange", "Check gem and coin exchange rates", a.runExchange,
			subcommand{"gems <amount>", "Convert gems to coins"},
			subcommand{"coins <amount>", "Convert copper to gems"},
		),
		commandGroup("cache", "Manage the item cache", a.runCache,
			subcommand{"update", "Refresh the item cache"},
			subcommand{"find <term>", "Find cached items"},
		),
		a.templateCommands("equipment", "List and show equipment tabs",
			subcommand{"list <character>", "List equipment tabs"},
			subcommand{"show <character> <tab>", "Show equipment in a tab"},
		),
		a.templateCommands("build", "List and show build tabs",
			subcommand{"list <character>", "List build tabs"},
			subcommand{"show <character> <tab>", "Show a build tab's chat code"},
		),
		a.templateCommands("template", "Export character templates",
			subcommand{"dump <character>", "Export build and equipment tabs"},
		),
	)
	registerCompletions(root, completer)
	return root
}

type subcommand struct {
	use, short string
}

func (s subcommand) name() string {
	name, _, _ := strings.Cut(s.use, " ")
	return name
}

func command(use, short string, run func([]string) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		RunE:  func(_ *cobra.Command, args []string) error { return run(args) },
	}
}

func commandGroup(use, short string, run func([]string) error, children ...subcommand) *cobra.Command {
	group := command(use, short, run)
	for _, child := range children {
		group.AddCommand(command(child.use, child.short, func(args []string) error {
			return run(append([]string{child.name()}, args...))
		}))
	}
	return group
}

func normalizeLegacyFlags(args []string) []string {
	normalized := append([]string{}, args...)
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			break
		}
		name, _, inline := strings.Cut(args[i], "=")
		switch name {
		case "-type", "-character", "-status", "-format", "-short", "-verbose", "-help", "-version":
			normalized[i] = "-" + args[i]
		case "-h":
			normalized[i] = "--help" + args[i][len(name):]
		}

		// A string flag can consume a value that looks like a legacy flag.
		switch name {
		case "-type", "--type", "-character", "--character", "-status", "--status", "-format", "--format":
			if !inline && i+1 < len(args) && args[i+1] != "--" {
				i++
			}
		}
	}
	return normalized
}
