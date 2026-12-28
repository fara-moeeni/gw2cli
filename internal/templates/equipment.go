package templates

import (
	"fmt"
	"strings"

	"gw2cli/pkg/gw2api"
)

type Equipment struct {
	Tab      int
	Title    string
	Active   bool
	Gears    []Slot
	Trinkets []Slot
	Weapons  []WeaponSet
	Relic    string
}

type Slot struct {
	Name, Item, Stat, Skin, Dyes, Infusions, WeaponType string
	Upgrades                                            []string
	KnownStat                                           bool
}

type WeaponSet struct {
	Name  string
	Slots []Slot
}

type slotName struct {
	id, label string
}

var gearSlots = []slotName{
	{"Helm", "Helm"}, {"Shoulders", "Shoulders"}, {"Coat", "Coat"},
	{"Gloves", "Gloves"}, {"Leggings", "Leggings"}, {"Boots", "Boots"}, {"HelmAquatic", "Aquatic Helm"},
}

var trinketSlots = []slotName{
	{"Backpack", "Backpack"}, {"Accessory1", "Accessory 1"}, {"Accessory2", "Accessory 2"},
	{"Amulet", "Amulet"}, {"Ring1", "Ring 1"}, {"Ring2", "Ring 2"},
}

var weaponSlots = []struct {
	name  string
	slots []slotName
}{
	{"Set1", []slotName{{"WeaponA1", "Set1 Main Hand"}, {"WeaponA2", "Set1 Off Hand"}}},
	{"Set2", []slotName{{"WeaponB1", "Set2 Main Hand"}, {"WeaponB2", "Set2 Off Hand"}}},
	{"Aquatic Set1", []slotName{{"WeaponAquaticA", "Aquatic Set1"}}},
	{"Aquatic Set2", []slotName{{"WeaponAquaticB", "Aquatic Set2"}}},
}

type equipmentCatalog struct {
	items                map[int]gw2api.EquipmentItem
	stats, skins, colors map[int]string
}

func ResolveEquipment(client *gw2api.Client, tabs []gw2api.EquipmentTab, details bool) ([]Equipment, error) {
	catalog := equipmentCatalog{}
	if details {
		var err error
		catalog, err = loadEquipmentCatalog(client, tabs)
		if err != nil {
			return nil, err
		}
	}
	result := make([]Equipment, 0, len(tabs))
	for _, tab := range tabs {
		if details {
			result = append(result, catalog.group(tab))
		} else {
			result = append(result, Equipment{Tab: tab.Tab, Title: tab.Name, Active: tab.Active})
		}
	}
	return result, nil
}

func loadEquipmentCatalog(client *gw2api.Client, tabs []gw2api.EquipmentTab) (equipmentCatalog, error) {
	var itemIDs, skinIDs, colorIDs, statIDs []int
	for _, tab := range tabs {
		for _, entry := range tab.Equipment {
			if !templateSlot(entry.Slot) {
				continue
			}
			itemIDs = appendID(itemIDs, entry.ID)
			for _, ids := range [][]int{entry.Upgrades, entry.Infusions} {
				for _, id := range ids {
					itemIDs = appendID(itemIDs, id)
				}
			}
			skinIDs = appendID(skinIDs, entry.Skin)
			for _, dye := range entry.Dyes {
				colorIDs = appendID(colorIDs, dye)
			}
		}
	}

	catalog := equipmentCatalog{items: make(map[int]gw2api.EquipmentItem), skins: make(map[int]string)}
	items, err := client.GetEquipmentItems(itemIDs)
	if err != nil {
		return catalog, err
	}
	for _, item := range items {
		catalog.items[item.ID] = item
	}
	for _, tab := range tabs {
		for _, entry := range tab.Equipment {
			if templateSlot(entry.Slot) {
				statIDs = appendID(statIDs, equipmentStat(entry, catalog.items[entry.ID]))
			}
		}
	}
	stats, err := client.ResolveItemStats(statIDs)
	if err != nil {
		return catalog, err
	}
	catalog.stats = namesByID(stats)

	skins, err := client.ResolveSkins(skinIDs)
	if err != nil {
		return catalog, err
	}
	for _, skin := range skins {
		catalog.skins[skin.ID] = skin.Name
	}
	colors, err := client.ResolveColors(colorIDs)
	if err != nil {
		return catalog, err
	}
	catalog.colors = namesByID(colors)
	return catalog, nil
}

func templateSlot(id string) bool {
	for _, group := range [][]slotName{gearSlots, trinketSlots} {
		for _, slot := range group {
			if slot.id == id {
				return true
			}
		}
	}
	for _, set := range weaponSlots {
		for _, slot := range set.slots {
			if slot.id == id {
				return true
			}
		}
	}
	return id == "Relic"
}

func appendID(ids []int, id int) []int {
	if id > 0 {
		return append(ids, id)
	}
	return ids
}

func namesByID(entities []gw2api.NamedEntity) map[int]string {
	names := make(map[int]string, len(entities))
	for _, entity := range entities {
		names[entity.ID] = entity.Name
	}
	return names
}

func equipmentStat(entry gw2api.TemplateEquipment, item gw2api.EquipmentItem) int {
	if entry.Stats != nil && entry.Stats.ID > 0 {
		return entry.Stats.ID
	}
	return item.Details.InfixUpgrade.ID
}

func (c equipmentCatalog) group(tab gw2api.EquipmentTab) Equipment {
	entries := make(map[string]gw2api.TemplateEquipment, len(tab.Equipment))
	for _, entry := range tab.Equipment {
		entries[entry.Slot] = entry
	}

	result := Equipment{
		Tab: tab.Tab, Title: tab.Name, Active: tab.Active,
		Gears: c.slots(entries, gearSlots), Trinkets: c.slots(entries, trinketSlots),
		Relic: "API does not expose a relic for this tab",
	}
	if relic := entries["Relic"]; relic.ID > 0 {
		result.Relic = c.itemName(relic.ID)
	}
	for _, set := range weaponSlots {
		result.Weapons = append(result.Weapons, WeaponSet{set.name, c.slots(entries, set.slots)})
	}
	return result
}

func (c equipmentCatalog) slots(entries map[string]gw2api.TemplateEquipment, names []slotName) []Slot {
	slots := make([]Slot, 0, len(names))
	for _, name := range names {
		entry := entries[name.id]
		slot := Slot{Name: name.label}
		if entry.ID > 0 {
			item := c.items[entry.ID]
			slot.Item = c.itemName(entry.ID)
			slot.WeaponType = item.Details.Type
			statID := equipmentStat(entry, item)
			slot.Stat = resolvedName(statID, c.stats[statID])
			slot.KnownStat = statID > 0 && c.stats[statID] != ""
			slot.Skin = resolvedName(entry.Skin, c.skins[entry.Skin])
			slot.Dyes = strings.Join(resolvedNames(entry.Dyes, func(id int) string {
				return resolvedName(id, c.colors[id])
			}), ", ")
			slot.Upgrades = resolvedNames(entry.Upgrades, c.itemName)
			slot.Infusions = strings.Join(resolvedNames(entry.Infusions, c.itemName), ", ")
		}
		slots = append(slots, slot)
	}
	return slots
}

func (c equipmentCatalog) itemName(id int) string {
	return resolvedName(id, c.items[id].Name)
}

func resolvedName(id int, name string) string {
	if name == "" && id > 0 {
		return fmt.Sprintf("Unknown (ID %d)", id)
	}
	return name
}

func resolvedNames(ids []int, resolve func(int) string) []string {
	var names []string
	for _, id := range ids {
		if id > 0 {
			names = append(names, resolve(id))
		} else {
			names = append(names, "-")
		}
	}
	return names
}
