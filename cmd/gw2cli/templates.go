package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gw2cli/internal/templates"
	"gw2cli/pkg/gw2api"
)

var templateUsages = map[string]string{
	"equipment": "equipment list <character> [--format markdown|notion]\nequipment show <character> <tab> [--short] [--format markdown|notion]",
	"build":     "build list <character> [--format markdown|notion]\nbuild show <character> <tab> [--format markdown|notion]",
	"template":  "template dump <character> [--short] [--format markdown|notion]",
}

func templateCommand(kind string) command {
	usage := func() { fmt.Println(templateUsages[kind]) }
	return command{
		usage: usage,
		handle: func(a *app, args []string) error {
			if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
				usage()
				return nil
			}
			options, err := parseTemplateOptions(kind, args)
			if err == flag.ErrHelp {
				usage()
				return nil
			}
			if err != nil {
				return err
			}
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
			return options.renderer.Render(os.Stdout, doc)
		},
	}
}

type templateOptions struct {
	action    string
	character string
	tab       int
	short     bool
	renderer  templates.Renderer
}

func parseTemplateOptions(kind string, args []string) (templateOptions, error) {
	action := args[0]
	options := templateOptions{action: action}
	if kind == "template" && action != "dump" || kind != "template" && action != "show" && action != "list" {
		return options, fmt.Errorf("unknown %s subcommand %q", kind, action)
	}

	flags := flag.NewFlagSet(kind+" "+action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	format := flags.String("format", "markdown", "document format")
	if kind == "template" || kind == "equipment" && action == "show" {
		flags.BoolVar(&options.short, "short", false, "summarize equipment")
	}

	// flag.FlagSet stops at the first positional argument.
	var flagArgs, positional []string
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagArgs = append(flagArgs, arg)
			if (arg == "--format" || arg == "-format") && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			positional = append(positional, arg)
		}
	}
	if err := flags.Parse(flagArgs); err != nil {
		return options, err
	}

	expected := 1
	if action == "show" {
		expected = 2
	}
	if len(positional) != expected || strings.TrimSpace(positional[0]) == "" {
		return options, fmt.Errorf("usage: %s", templateUsages[kind])
	}
	options.character = positional[0]
	if action == "show" {
		tab, err := strconv.Atoi(positional[1])
		if err != nil || tab < 1 {
			return options, fmt.Errorf("invalid tab %q (expected a positive tab number)", positional[1])
		}
		options.tab = tab
	}
	renderer, err := templates.NewRenderer(*format)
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
