package templates

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Document struct {
	Title  string
	Blocks []Block
}

type Block struct {
	Heading string
	Table   [][]Cell
	Lines   []string
	Code    string
}

type Cell struct {
	Text string
	Code bool
}

type OverviewRow struct {
	Title     string
	Build     *Build
	Equipment *Equipment
}

func PairTabs(builds []Build, equipment []Equipment) []OverviewRow {
	builds = slices.Clone(builds)
	equipment = slices.Clone(equipment)
	slices.SortStableFunc(builds, func(a, b Build) int { return cmp.Compare(a.Tab, b.Tab) })
	slices.SortStableFunc(equipment, func(a, b Equipment) int { return cmp.Compare(a.Tab, b.Tab) })

	rows := make([]OverviewRow, 0, len(builds)+len(equipment))
	matched := make([]bool, len(equipment))
	for i := range builds {
		b := &builds[i]
		title := strings.TrimSpace(b.Title)
		row := OverviewRow{Title: title, Build: b}
		if title != "" {
			for j := range equipment {
				if !matched[j] && strings.EqualFold(title, strings.TrimSpace(equipment[j].Title)) {
					row.Equipment = &equipment[j]
					matched[j] = true
					break
				}
			}
		}
		rows = append(rows, row)
	}
	for i := range equipment {
		if !matched[i] {
			rows = append(rows, OverviewRow{Title: strings.TrimSpace(equipment[i].Title), Equipment: &equipment[i]})
		}
	}
	return rows
}

func EquipmentList(character string, equipment []Equipment) Document {
	table := [][]Cell{cells("Tab", "Title", "Active")}
	for _, e := range equipment {
		table = append(table, cells(fmt.Sprint(e.Tab), e.Title, marker(e.Active)))
	}
	return Document{Title: character + " — Equipment tabs", Blocks: []Block{{Table: table}}}
}

func BuildList(character string, builds []Build) Document {
	table := [][]Cell{cells("Tab", "Title", "Active", "Build code")}
	for _, b := range builds {
		row := cells(fmt.Sprint(b.Tab), b.Title, marker(b.Active))
		table = append(table, append(row, buildCell(&b)))
	}
	return Document{Title: character + " — Build tabs", Blocks: []Block{{Table: table}}}
}

func ShowBuild(build Build) Document {
	doc := Document{Title: tabTitle("Build", build.Tab, build.Title, build.Active)}
	if build.Code != "" {
		doc.Blocks = append(doc.Blocks, Block{Code: build.Code})
	} else {
		doc.Blocks = append(doc.Blocks, Block{Lines: []string{buildCell(&build).Text}})
	}
	return doc
}

func ShowEquipment(equipment Equipment, short bool) Document {
	doc := Document{Title: tabTitle("Equipment", equipment.Tab, equipment.Title, equipment.Active)}
	doc.Blocks = equipmentBlocks(equipment, short)
	return doc
}

func Dump(character string, builds []Build, equipment []Equipment, short bool) Document {
	table := [][]Cell{cells("Title", "Build tab", "Equipment tab", "Build code")}
	rows := PairTabs(builds, equipment)
	for _, row := range rows {
		var bTab, eTab string
		if row.Build != nil {
			bTab = overviewTab(row.Build.Tab, row.Build.Active)
		}
		if row.Equipment != nil {
			eTab = overviewTab(row.Equipment.Tab, row.Equipment.Active)
		}
		table = append(table, append(cells(row.Title, bTab, eTab), buildCell(row.Build)))
	}

	doc := Document{Title: character + " — Character templates", Blocks: []Block{{Table: table}}}
	equipment = slices.Clone(equipment)
	slices.SortStableFunc(equipment, func(a, b Equipment) int { return cmp.Compare(a.Tab, b.Tab) })
	for _, e := range equipment {
		doc.Blocks = append(doc.Blocks, Block{Heading: tabTitle("Equipment", e.Tab, e.Title, e.Active)})
		doc.Blocks = append(doc.Blocks, equipmentBlocks(e, short)...)
	}
	return doc
}

func cells(values ...string) []Cell {
	line := make([]Cell, 0, len(values))
	for _, v := range values {
		line = append(line, Cell{Text: v})
	}
	return line
}

func marker(active bool) string {
	if active {
		return "Active"
	}
	return ""
}

func overviewTab(tab int, active bool) string {
	if active {
		return fmt.Sprintf("%d (active)", tab)
	}
	return fmt.Sprint(tab)
}

func tabTitle(kind string, tab int, title string, active bool) string {
	label := fmt.Sprintf("%s tab %d", kind, tab)
	if strings.TrimSpace(title) != "" {
		label += " — " + title
	}
	if active {
		label += " (active)"
	}
	return label
}

func buildCell(build *Build) Cell {
	if build == nil {
		return Cell{}
	}
	if build.Code != "" {
		return Cell{Text: build.Code, Code: true}
	}
	return Cell{Text: "Unavailable: " + build.Reason}
}

func equipmentBlocks(e Equipment, short bool) []Block {
	relic := Block{Lines: []string{"Relic: " + e.Relic}}
	if short {
		gearLines := []string{statSummary("Gears", e.Gears)}
		if runes := runeSummary(e.Gears); runes != "" {
			gearLines = append(gearLines, "Runes: "+runes)
		}
		for _, gear := range e.Gears {
			if gear.Skin != "" {
				gearLines = append(gearLines, gear.Name+" skin: "+gear.Skin)
			}
		}
		weapons := Block{Heading: "Weapons"}
		for _, set := range e.Weapons {
			weapons.Lines = append(weapons.Lines, weaponSummary(set))
		}
		return []Block{
			{Lines: gearLines},
			{Lines: []string{statSummary("Trinkets", e.Trinkets)}},
			relic,
			weapons,
		}
	}

	var weapons []Slot
	for _, set := range e.Weapons {
		weapons = append(weapons, set.Slots...)
	}
	return []Block{
		{Heading: "Gears", Table: slotTable(e.Gears)},
		{Heading: "Trinkets", Table: slotTable(e.Trinkets)},
		relic,
		{Heading: "Weapons", Table: slotTable(weapons)},
	}
}

func slotTable(slots []Slot) [][]Cell {
	table := [][]Cell{cells("Slot", "Item", "Stat", "Skin", "Dyes", "Runes/Sigils", "Infusions")}
	for _, s := range slots {
		table = append(table, cells(s.Name, s.Item, s.Stat, s.Skin, s.Dyes, strings.Join(s.Upgrades, ", "), s.Infusions))
	}
	return table
}

func statSummary(group string, slots []Slot) string {
	counts := make(map[string]int)
	var majority string
	for _, slot := range slots {
		if slot.KnownStat {
			counts[slot.Stat]++
			if counts[slot.Stat] > len(slots)/2 {
				majority = slot.Stat
			}
		}
	}
	if majority != "" && counts[majority] == len(slots) {
		return group + ": Full " + majority
	}
	var details []string
	for _, slot := range slots {
		if majority != "" && slot.KnownStat && slot.Stat == majority {
			continue
		}
		stat := slot.Stat
		switch {
		case slot.Item == "":
			stat = "empty"
		case stat == "":
			stat = "unknown"
		}
		details = append(details, slot.Name+" ("+stat+")")
	}
	if majority != "" {
		return group + ": Mostly " + majority + "; exceptions: " + strings.Join(details, ", ")
	}
	return group + ": " + strings.Join(details, ", ")
}

func runeSummary(gears []Slot) string {
	counts := make(map[string]int)
	var names []string
	for _, gear := range gears {
		for _, rune := range gear.Upgrades {
			if rune == "-" || rune == "" {
				continue
			}
			if counts[rune] == 0 {
				names = append(names, rune)
			}
			counts[rune]++
		}
	}
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(counts[b], counts[a]) })
	var summary []string
	for _, rune := range names {
		if counts[rune] > 1 {
			rune = fmt.Sprintf("%dx %s", counts[rune], rune)
		}
		summary = append(summary, rune)
	}
	return strings.Join(summary, ", ")
}

func weaponSummary(set WeaponSet) string {
	var types, stats, sigils []string
	for _, slot := range set.Slots {
		weaponType := slot.WeaponType
		if weaponType == "" {
			weaponType = slot.Item
		}
		stat := slot.Stat
		if slot.Item != "" && stat == "" {
			stat = "unknown"
		}
		types = append(types, dashIfEmpty(weaponType))
		stats = append(stats, dashIfEmpty(stat))
		sigils = append(sigils, dashIfEmpty(strings.Join(slot.Upgrades, ", ")))
	}
	return set.Name + ": " + strings.Join(types, " / ") + " (" + strings.Join(stats, " / ") +
		"; sigils: " + strings.Join(sigils, " / ") + ")"
}

func dashIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
