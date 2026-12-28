package templates

import (
	"encoding/json"
	"strings"
	"testing"

	"gw2cli/pkg/gw2api"
)

func TestEquipmentGrouping(t *testing.T) {
	catalog := equipmentCatalog{
		items:  make(map[int]gw2api.EquipmentItem),
		stats:  map[int]string{10: "Berserker's", 11: "Viper's"},
		skins:  map[int]string{20: "Applied Skin"},
		colors: map[int]string{30: "Black"},
	}
	var items []gw2api.EquipmentItem
	if err := json.Unmarshal([]byte(`[
		{"id":1,"name":"Fixture Helm","details":{"infix_upgrade":{"id":10}}},
		{"id":2,"name":"Fixture Axe","details":{"type":"Axe","infix_upgrade":{"id":10}}},
		{"id":3,"name":"Fixture Rune"},{"id":4,"name":"Fixture Infusion"},{"id":5,"name":"Fixture Relic"}
	]`), &items); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		catalog.items[item.ID] = item
	}

	tests := []struct {
		name, payload, relic string
		gear, weapons        int
		first                Slot
	}{
		{
			"empty", `{"tab":1,"name":"Empty","equipment":[]}`, "API does not expose a relic for this tab",
			7, 4, Slot{Name: "Helm"},
		},
		{
			"fixed and selected stats",
			`{"tab":2,"equipment":[
				{"id":2,"slot":"WeaponA1","stats":{"id":11}},
				{"id":2,"slot":"WeaponAquaticB"},{"id":5,"slot":"Relic"},
				{"id":1,"slot":"Helm","skin":20,"dyes":[30,null,999],"upgrades":[3],"infusions":[4]}
			]}`,
			"Fixture Relic", 7, 4,
			Slot{Name: "Helm", Item: "Fixture Helm", Stat: "Berserker's", Skin: "Applied Skin", Dyes: "Black, -, Unknown (ID 999)", Infusions: "Fixture Infusion", KnownStat: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tab gw2api.EquipmentTab
			if err := json.Unmarshal([]byte(tt.payload), &tab); err != nil {
				t.Fatal(err)
			}
			e := catalog.group(tab)
			if e.Relic != tt.relic || len(e.Gears) != tt.gear || len(e.Trinkets) != 6 || len(e.Weapons) != tt.weapons {
				t.Fatalf("unexpected groups: %+v", e)
			}
			first := e.Gears[0]
			upgrades := strings.Join(first.Upgrades, ", ")
			first.Upgrades = nil
			if first.Name != tt.first.Name || first.Item != tt.first.Item || first.Stat != tt.first.Stat ||
				first.Skin != tt.first.Skin || first.Dyes != tt.first.Dyes || first.Infusions != tt.first.Infusions || first.KnownStat != tt.first.KnownStat {
				t.Errorf("first gear slot = %+v, want %+v", first, tt.first)
			}
			if tt.name == "fixed and selected stats" {
				if e.Weapons[0].Slots[0].Stat != "Viper's" || e.Weapons[0].Slots[0].WeaponType != "Axe" ||
					e.Weapons[3].Name != "Aquatic Set2" || e.Weapons[3].Slots[0].Stat != "Berserker's" ||
					upgrades != "Fixture Rune" {
					t.Errorf("unexpected weapons or rune: %+v, %q", e.Weapons, upgrades)
				}
			}
		})
	}
}

func TestStatSummary(t *testing.T) {
	helm := Slot{Name: "Helm", Item: "Item", Stat: "Berserker's", KnownStat: true}
	coat := Slot{Name: "Coat", Item: "Item", Stat: "Berserker's", KnownStat: true}
	tests := []struct {
		name  string
		slots []Slot
		want  string
	}{
		{"full", []Slot{helm, coat}, "Gears: Full Berserker's"},
		{"empty exception", []Slot{helm, coat, {Name: "Gloves"}}, "Gears: Mostly Berserker's; exceptions: Gloves (empty)"},
		{"unknown exception", []Slot{helm, coat, {Name: "Gloves", Item: "Item"}}, "Gears: Mostly Berserker's; exceptions: Gloves (unknown)"},
		{"unresolved exception", []Slot{helm, coat, {Name: "Gloves", Item: "Item", Stat: "Unknown (ID 42)"}}, "Gears: Mostly Berserker's; exceptions: Gloves (Unknown (ID 42))"},
		{"different exception", []Slot{helm, coat, {Name: "Gloves", Item: "Item", Stat: "Viper's", KnownStat: true}}, "Gears: Mostly Berserker's; exceptions: Gloves (Viper's)"},
		{"tie", []Slot{helm, {Name: "Coat", Item: "Item", Stat: "Viper's", KnownStat: true}}, "Gears: Helm (Berserker's), Coat (Viper's)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statSummary("Gears", tt.slots); got != tt.want {
				t.Errorf("summary = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRuneSummary(t *testing.T) {
	var gears []Slot
	for range 6 {
		gears = append(gears, Slot{Upgrades: []string{"Superior Rune of the Scholar"}})
	}
	gears = append(gears, Slot{Upgrades: []string{"Superior Rune of the Eagle", "-"}})
	if got := runeSummary(gears); got != "6x Superior Rune of the Scholar, Superior Rune of the Eagle" {
		t.Errorf("rune summary = %q", got)
	}
}
