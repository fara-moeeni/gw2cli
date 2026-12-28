package templates

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"gw2cli/pkg/gw2api"
)

type buildDetailsClient interface {
	buildCatalogClient
	ResolveSkills([]int) ([]gw2api.NamedEntity, error)
	ResolveTraits([]int) ([]gw2api.Trait, error)
}

func ShowBuildDetails(client buildDetailsClient, tab gw2api.BuildTab) (Document, error) {
	build := tab.Build
	var ids buildIDs
	ids.add(build)
	catalog, err := resolveBuildCatalog(client, ids)
	if err != nil {
		return Document{}, err
	}

	land, aquatic := skillSlots(build.Skills), skillSlots(build.AquaticSkills)
	var skillIDs, traitIDs []int
	for i := range land {
		skillIDs = appendID(skillIDs, land[i])
		skillIDs = appendID(skillIDs, aquatic[i])
	}
	for _, legend := range ids.legends {
		skillIDs = appendID(skillIDs, catalog.legends[legend].Swap)
	}
	for _, spec := range build.Specializations {
		for _, trait := range spec.Traits {
			traitIDs = appendID(traitIDs, trait)
		}
	}
	skillData, err := client.ResolveSkills(skillIDs)
	if err != nil {
		return Document{}, err
	}
	traitData, err := client.ResolveTraits(traitIDs)
	if err != nil {
		return Document{}, err
	}
	skills := namesByID(skillData)
	traits := make(map[int]gw2api.Trait, len(traitData))
	for _, trait := range traitData {
		traits[trait.ID] = trait
	}

	result := newBuild(tab)
	if result.Reason == "" {
		catalog.professions, err = resolveBuildProfessions(client, []string{build.Profession})
		if err != nil {
			result.Reason = err.Error()
		} else {
			result.encodeCode(catalog, build)
		}
	}
	doc := ShowBuild(result)
	skillTable := [][]Cell{cells("Slot", "Land", "Aquatic")}
	for i, slot := range []string{"Heal", "Utility 1", "Utility 2", "Utility 3", "Elite"} {
		skillTable = append(skillTable, cells(slot, buildDetailName(land[i], skills[land[i]]), buildDetailName(aquatic[i], skills[aquatic[i]])))
	}
	specLines := make([]string, 0, max(3, len(build.Specializations)))
	for i := range max(3, len(build.Specializations)) {
		spec := slotAt(build.Specializations, i)
		name := buildDetailName(spec.ID, catalog.specs[spec.ID].Name)
		specLines = append(specLines, specializationLine(name, spec, traits))
	}
	doc.Blocks = append(doc.Blocks,
		Block{Heading: "Skills", Table: skillTable},
		Block{Heading: "Specializations", Lines: specLines},
	)
	switch build.Profession {
	case "Ranger":
		var pets gw2api.SelectedPets
		if build.Pets != nil {
			pets = *build.Pets
		}
		doc.Blocks = append(doc.Blocks, buildCompanions("Pets", "Pet", pets.Terrestrial, pets.Aquatic, func(id int) string {
			return buildDetailName(id, catalog.pets[id])
		}))
	case "Revenant":
		doc.Blocks = append(doc.Blocks, buildCompanions("Legends", "Legend", build.Legends, build.AquaticLegends, func(id string) string {
			if id == "" {
				return "-"
			}
			swap := catalog.legends[id].Swap
			if swap == 0 {
				return fmt.Sprintf("unknown (%s)", id)
			}
			return buildDetailName(swap, skills[swap])
		}))
	}
	return doc, nil
}

func specializationLine(name string, spec gw2api.SelectedSpec, traits map[int]gw2api.Trait) string {
	positions := [3]string{"-", "-", "-"}
	names := [3]string{"-", "-", "-"}
	for _, id := range spec.Traits {
		trait := traits[id]
		if trait.Tier < 1 || trait.Tier > len(names) {
			continue
		}
		i := trait.Tier - 1
		names[i] = buildDetailName(id, trait.Name)
		if trait.Order != nil && *trait.Order >= 0 && *trait.Order < 3 {
			positions[i] = strconv.Itoa(*trait.Order + 1)
		}
	}
	// Fall back to the build tab's order when the catalog cannot supply a tier.
	for i, id := range spec.Traits {
		trait := traits[id]
		if id == 0 || trait.Tier >= 1 && trait.Tier <= len(names) {
			continue
		}
		if i >= len(names) || names[i] != "-" {
			i = slices.Index(names[:], "-")
		}
		if i >= 0 {
			names[i] = buildDetailName(id, trait.Name)
		}
	}
	return fmt.Sprintf("%s: %s (%s)", name, strings.Join(positions[:], " "), strings.Join(names[:], ", "))
}

func buildCompanions[T any](heading, slot string, land, aquatic []T, name func(T) string) Block {
	table := [][]Cell{cells("Slot", "Land", "Aquatic")}
	for i := range 2 {
		table = append(table, cells(fmt.Sprintf("%s %d", slot, i+1), name(slotAt(land, i)), name(slotAt(aquatic, i))))
	}
	return Block{Heading: heading, Table: table}
}

func slotAt[T any](slots []T, i int) T {
	if i < len(slots) {
		return slots[i]
	}
	var empty T
	return empty
}

func buildDetailName(id int, name string) string {
	if id == 0 {
		return "-"
	}
	if name == "" {
		return fmt.Sprintf("unknown (%d)", id)
	}
	return name
}
