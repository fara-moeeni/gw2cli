package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"gw2cli/internal/templates"
	"gw2cli/pkg/gw2api"
)

func (a *app) templateCommands(kind, short string, actions ...subcommand) *cobra.Command {
	group := &cobra.Command{Use: kind, Short: short}
	for _, action := range actions {
		cmd := &cobra.Command{Use: action.use, Short: action.short}
		cmd.Flags().String("format", "markdown", "Document format (markdown or notion)")
		supportsShort := kind == "template" || kind == "equipment" && action.name() == "show"
		var shortOutput, details bool
		if supportsShort {
			cmd.Flags().BoolVar(&shortOutput, "short", false, "Summarize equipment")
		}
		if kind == "build" && action.name() == "show" {
			cmd.Flags().BoolVar(&details, "details", false, "Show skills, traits, and profession details")
		}
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			format, err := cmd.Flags().GetString("format")
			if err != nil {
				return err
			}
			options, err := parseTemplateOptions(action.name(), args, format, shortOutput)
			if err != nil {
				return err
			}
			options.details = details
			if err := a.requireAPIKey(); err != nil {
				return err
			}
			if err := a.client.CheckTemplatePermissions(); err != nil {
				return err
			}
			doc, err := characterTemplates(a, kind, options)
			if err != nil {
				return err
			}
			return options.renderer.Render(cmd.OutOrStdout(), doc)
		}
		group.AddCommand(cmd)
	}
	return group
}

type templateOptions struct {
	action    string
	character string
	tab       int
	short     bool
	details   bool
	renderer  templates.Renderer
}

func parseTemplateOptions(action string, args []string, format string, short bool) (templateOptions, error) {
	options := templateOptions{action: action, short: short}
	usage := action + " <character>"
	required := 1
	if action == "show" {
		usage += " <tab>"
		required++
	}
	if len(args) != required || strings.TrimSpace(args[0]) == "" {
		return options, fmt.Errorf("usage: %s", usage)
	}
	options.character = args[0]
	if action == "show" {
		tab, err := strconv.Atoi(args[1])
		if err != nil || tab < 1 {
			return options, fmt.Errorf("invalid tab %q (expected a positive tab number)", args[1])
		}
		options.tab = tab
	}
	renderer, err := templates.NewRenderer(format)
	options.renderer = renderer
	return options, err
}

func characterTemplates(a *app, kind string, options templateOptions) (templates.Document, error) {
	var builds []templates.Build
	var equipment []templates.Equipment

	if kind == "equipment" || kind == "template" {
		tabs, err := a.client.GetEquipmentTabs(options.character)
		if err != nil {
			return templates.Document{}, err
		}
		if options.action == "show" {
			tabs, err = selectTab(tabs, options.tab, func(t gw2api.EquipmentTab) int { return t.Tab })
			if err != nil {
				return templates.Document{}, err
			}
		}
		equipment, err = templates.ResolveEquipment(a.client, tabs, options.action != "list")
		if err != nil {
			return templates.Document{}, err
		}
	}

	if kind == "build" || kind == "template" {
		tabs, err := a.client.GetBuildTabs(options.character)
		if err != nil {
			return templates.Document{}, err
		}
		if options.action == "show" {
			tabs, err = selectTab(tabs, options.tab, func(t gw2api.BuildTab) int { return t.Tab })
			if err != nil {
				return templates.Document{}, err
			}
			if options.details {
				return templates.ShowBuildDetails(a.client, tabs[0])
			}
		}
		builds, err = templates.ResolveBuilds(a.client, tabs)
		if err != nil {
			return templates.Document{}, err
		}
	}

	switch {
	case kind == "equipment" && options.action == "list":
		return templates.EquipmentList(options.character, equipment), nil
	case kind == "equipment":
		return templates.ShowEquipment(equipment[0], options.short), nil
	case kind == "build" && options.action == "list":
		return templates.BuildList(options.character, builds), nil
	case kind == "build":
		return templates.ShowBuild(builds[0]), nil
	default:
		return templates.Dump(options.character, builds, equipment, options.short), nil
	}
}

func selectTab[T any](tabs []T, number int, tabNumber func(T) int) ([]T, error) {
	for i, tab := range tabs {
		if tabNumber(tab) == number {
			return tabs[i : i+1], nil
		}
	}
	return nil, fmt.Errorf("tab %d is unavailable for this character", number)
}
