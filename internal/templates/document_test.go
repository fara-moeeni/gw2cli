package templates

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestPairTabs(t *testing.T) {
	tests := []struct {
		name      string
		builds    []Build
		equipment []Equipment
		want      []string
	}{
		{
			"title matching",
			[]Build{{Tab: 2, Title: "Raid"}, {Tab: 1, Title: "  TRAINING "}},
			[]Equipment{{Tab: 1, Title: " training"}, {Tab: 3, Title: "Open World"}},
			[]string{"TRAINING:1/1", "Raid:2/0", "Open World:0/3"},
		},
		{
			"duplicates and blank titles",
			[]Build{{Tab: 4, Title: "raid"}, {Tab: 2, Title: " RAID "}, {Tab: 3, Title: " "}, {Tab: 1, Title: "Raid"}},
			[]Equipment{{Tab: 8, Title: "Raid"}, {Tab: 2, Title: "RAID"}, {Tab: 3, Title: ""}},
			[]string{"Raid:1/2", "RAID:2/8", ":3/0", "raid:4/0", ":0/3"},
		},
		{
			"extra equipment",
			[]Build{{Tab: 2, Title: "Équipement"}},
			[]Equipment{{Tab: 5, Title: "éQUIPEMENT"}, {Tab: 1, Title: "équipement"}},
			[]string{"Équipement:2/1", "éQUIPEMENT:0/5"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, row := range PairTabs(tt.builds, tt.equipment) {
				var b, e int
				if row.Build != nil {
					b = row.Build.Tab
				}
				if row.Equipment != nil {
					e = row.Equipment.Tab
				}
				got = append(got, fmt.Sprintf("%s:%d/%d", row.Title, b, e))
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("paired tabs = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTemplateRenderers(t *testing.T) {
	const code = "[&DQQ=]"
	b := Build{Tab: 2, Title: "Raid | Practice", Active: true, Code: code}
	e := Equipment{
		Tab: 1, Title: "raid | practice", Active: true,
		Gears: []Slot{
			{Name: "Helm", Item: "Fixture | Helm", Stat: "Berserker's", Skin: "Fixture Skin", KnownStat: true},
			{Name: "Shoulders", Item: "Fixture Mantle", Stat: "Berserker's", KnownStat: true},
		},
		Trinkets: []Slot{{Name: "Ring 1", Item: "Fixture Ring", Stat: "Viper's", Skin: "Trinket Skin", KnownStat: true}},
		Weapons: []WeaponSet{{Name: "Set1", Slots: []Slot{
			{Name: "Set1 Main Hand", Item: "Fixture Axe", WeaponType: "Axe", Stat: "Berserker's", Upgrades: []string{"Fixture Sigil"}},
			{Name: "Set1 Off Hand", Item: "Fixture Axe", WeaponType: "Axe", Stat: "Viper's", Skin: "Weapon Skin"},
		}}},
		Relic: "Fixture Relic",
	}

	tests := []struct {
		name               string
		doc                Document
		contains, excludes []string
	}{
		{"equipment list", EquipmentList("Fixture", []Equipment{e}),
			[]string{"| Tab | Title | Active |", "| 1 | raid \\| practice | Active |"}, nil},
		{"build list", BuildList("Fixture", []Build{b, {Tab: 3, Reason: "missing selections"}}),
			[]string{"| 2 | Raid \\| Practice | Active | `" + code + "` |", "| 3 | - | - | Unavailable: missing selections |"}, nil},
		{"build show", ShowBuild(b),
			[]string{"# Build tab 2 — Raid \\| Practice (active)", code}, nil},
		{"full dump", Dump("Fixture", []Build{b}, []Equipment{e}, false),
			[]string{
				"| Title | Build tab | Equipment tab | Build code |",
				"| Raid \\| Practice | 2 (active) | 1 (active) | `" + code + "` |",
				"### Gears", "### Trinkets", "### Weapons",
				"| Slot | Item | Stat | Skin | Dyes | Runes/Sigils | Infusions |",
				"| Helm | Fixture \\| Helm | Berserker's | Fixture Skin | - | - | - |",
				"- Relic: Fixture Relic",
			}, []string{"Full"}},
		{"short equipment", ShowEquipment(e, true),
			[]string{
				"Gears: Full Berserker's", "Helm skin: Fixture Skin", "Trinkets: Full Viper's",
				"Set1: Axe / Axe (Berserker's / Viper's; sigils: Fixture Sigil / -)", "Relic: Fixture Relic",
			}, []string{"Shoulders skin", "Trinket Skin", "Weapon Skin", "| Slot |"}},
	}
	for _, tt := range tests {
		for _, format := range []string{"markdown", "notion"} {
			t.Run(tt.name+"/"+format, func(t *testing.T) {
				r, err := NewRenderer(format)
				if err != nil {
					t.Fatal(err)
				}
				var out strings.Builder
				if err := r.Render(&out, tt.doc); err != nil {
					t.Fatal(err)
				}
				got := out.String()
				for _, want := range tt.contains {
					if !strings.Contains(got, want) {
						t.Errorf("missing %q in:\n%s", want, got)
					}
				}
				for _, unwanted := range tt.excludes {
					if strings.Contains(got, unwanted) {
						t.Errorf("unexpected %q in:\n%s", unwanted, got)
					}
				}
				if tt.name == "build show" {
					want := "`" + code + "`\n"
					if format == "notion" {
						want = "```\n" + code + "\n```\n"
					}
					if !strings.HasSuffix(got, want) {
						t.Errorf("expected standalone code %q, got:\n%s", want, got)
					}
				}
			})
		}
	}
}
