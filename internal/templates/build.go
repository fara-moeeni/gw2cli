package templates

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strings"

	"gw2cli/pkg/gw2api"
)

type Build struct {
	Tab    int
	Title  string
	Active bool
	Code   string
	Reason string
}

type buildCatalog struct {
	professions map[string]gw2api.Profession
	specs       map[int]gw2api.Specialization
	legends     map[string]gw2api.Legend
	pets        map[int]string
}

type buildSelections struct {
	weapons, skillVariants                    []int
	inactiveLandSkills, inactiveAquaticSkills []int
}

type buildCatalogClient interface {
	ResolveProfessions([]string) ([]gw2api.Profession, error)
	ResolveSpecializations([]int) ([]gw2api.Specialization, error)
	ResolveLegends([]string) ([]gw2api.Legend, error)
	ResolvePets([]int) ([]gw2api.NamedEntity, error)
}

type buildIDs struct {
	specs, pets []int
	legends     []string
}

func (ids *buildIDs) add(build gw2api.CharacterBuild) {
	for _, spec := range build.Specializations {
		ids.specs = appendID(ids.specs, spec.ID)
	}
	switch build.Profession {
	case "Revenant":
		for _, environment := range [][]string{build.Legends, build.AquaticLegends} {
			for _, legend := range environment {
				if legend != "" {
					ids.legends = append(ids.legends, legend)
				}
			}
		}
	case "Ranger":
		if build.Pets != nil {
			for _, environment := range [][]int{build.Pets.Terrestrial, build.Pets.Aquatic} {
				for _, pet := range environment {
					ids.pets = appendID(ids.pets, pet)
				}
			}
		}
	}
}

func resolveBuildCatalog(client buildCatalogClient, ids buildIDs) (buildCatalog, error) {
	specData, err := client.ResolveSpecializations(ids.specs)
	if err != nil {
		return buildCatalog{}, err
	}
	legendData, err := client.ResolveLegends(ids.legends)
	if err != nil {
		return buildCatalog{}, err
	}
	petData, err := client.ResolvePets(ids.pets)
	if err != nil {
		return buildCatalog{}, err
	}
	catalog := buildCatalog{
		specs:   make(map[int]gw2api.Specialization, len(specData)),
		legends: make(map[string]gw2api.Legend, len(legendData)),
		pets:    namesByID(petData),
	}
	for _, spec := range specData {
		catalog.specs[spec.ID] = spec
	}
	for _, legend := range legendData {
		catalog.legends[legend.ID] = legend
	}
	return catalog, nil
}

func resolveBuildProfessions(client buildCatalogClient, ids []string) (map[string]gw2api.Profession, error) {
	data, err := client.ResolveProfessions(ids)
	if err != nil {
		return nil, err
	}
	professions := make(map[string]gw2api.Profession, len(data))
	for _, profession := range data {
		professions[profession.ID] = profession
	}
	return professions, nil
}

func newBuild(tab gw2api.BuildTab) Build {
	build := Build{Tab: tab.Tab, Title: tab.Build.Name, Active: tab.Active}
	if missing := (buildSelections{}).missingLegendFields(tab.Build); len(missing) > 0 {
		build.Reason = "missing selections (" + strings.Join(missing, ", ") + ")"
	} else if tab.Build.Profession == "" {
		build.Reason = "missing profession"
	}
	return build
}

func (b *Build) encodeCode(catalog buildCatalog, build gw2api.CharacterBuild) {
	data, err := catalog.encodeCore(build, buildSelections{})
	if err != nil {
		b.Reason = err.Error()
		return
	}
	// The legacy 0x0D format ends before the weapon and skill-override counts.
	b.Code = formatBuildCode(data)
}

func ResolveBuilds(client buildCatalogClient, tabs []gw2api.BuildTab) ([]Build, error) {
	var ids buildIDs
	var professions []string
	builds := make([]Build, len(tabs))
	for i, tab := range tabs {
		builds[i] = newBuild(tab)
		if builds[i].Reason != "" {
			continue
		}
		professions = append(professions, tab.Build.Profession)
		ids.add(tab.Build)
	}
	if len(professions) == 0 {
		return builds, nil
	}
	professionData, err := resolveBuildProfessions(client, professions)
	if err != nil {
		return nil, err
	}
	catalog, err := resolveBuildCatalog(client, ids)
	if err != nil {
		return nil, err
	}
	catalog.professions = professionData
	for i, tab := range tabs {
		if builds[i].Reason == "" {
			builds[i].encodeCode(catalog, tab.Build)
		}
	}
	return builds, nil
}

func (s buildSelections) missingFields(build gw2api.CharacterBuild) []string {
	var missing []string
	if s.weapons == nil {
		missing = append(missing, "terrestrial weapon types")
	}
	if s.skillVariants == nil {
		missing = append(missing, "weapon skill overrides")
	}
	return append(missing, s.missingLegendFields(build)...)
}

func (s buildSelections) missingLegendFields(build gw2api.CharacterBuild) []string {
	var missing []string
	if build.Profession == "Revenant" {
		for _, environment := range []struct {
			name    string
			legends []string
			order   []int
		}{
			{"terrestrial", build.Legends, s.inactiveLandSkills},
			{"aquatic", build.AquaticLegends, s.inactiveAquaticSkills},
		} {
			if len(environment.legends) != 2 {
				missing = append(missing, environment.name+" Revenant legend slots")
			} else if environment.legends[1] != "" && environment.order == nil {
				missing = append(missing, "inactive "+environment.name+" Revenant legend utility order")
			}
		}
	}
	return missing
}

func (c buildCatalog) encode(build gw2api.CharacterBuild, selections buildSelections) (string, error) {
	if missing := selections.missingFields(build); len(missing) > 0 {
		return "", fmt.Errorf("missing selections (%s)", strings.Join(missing, ", "))
	}
	data, err := c.encodeCore(build, selections)
	if err != nil {
		return "", err
	}
	if len(selections.weapons) > 8 {
		return "", fmt.Errorf("too many terrestrial weapon types (maximum 8)")
	}
	if len(selections.skillVariants) > math.MaxUint8 {
		return "", fmt.Errorf("too many weapon skill overrides")
	}
	data = append(data, byte(len(selections.weapons)))
	for _, weapon := range selections.weapons {
		if weapon < 0 || weapon > math.MaxUint16 {
			return "", fmt.Errorf("weapon selection %d is out of range", weapon)
		}
		data = binary.LittleEndian.AppendUint16(data, uint16(weapon))
	}
	data = append(data, byte(len(selections.skillVariants)))
	for _, variant := range selections.skillVariants {
		if variant < 0 || uint64(variant) > math.MaxUint32 {
			return "", fmt.Errorf("skill variant %d is out of range", variant)
		}
		data = binary.LittleEndian.AppendUint32(data, uint32(variant))
	}
	return formatBuildCode(data), nil
}

func formatBuildCode(data []byte) string {
	return "[&" + base64.StdEncoding.EncodeToString(data) + "]"
}

func (c buildCatalog) encodeCore(build gw2api.CharacterBuild, selections buildSelections) ([]byte, error) {
	profession, ok := c.professions[build.Profession]
	if !ok || profession.Code < 1 || profession.Code > math.MaxUint8 {
		return nil, fmt.Errorf("profession %q has no build code mapping", build.Profession)
	}
	if len(build.Specializations) != 3 {
		return nil, fmt.Errorf("build does not contain three specialization slots")
	}

	// Land and aquatic palettes alternate for each skill slot.
	data := []byte{0x0d, byte(profession.Code)}
	for _, spec := range build.Specializations {
		traits, err := c.traitPositions(build.Profession, spec)
		if err != nil {
			return nil, err
		}
		data = append(data, byte(spec.ID), traits)
	}
	land, err := orderedSkills(build.Skills)
	if err != nil {
		return nil, fmt.Errorf("terrestrial skills: %w", err)
	}
	aquatic, err := orderedSkills(build.AquaticSkills)
	if err != nil {
		return nil, fmt.Errorf("aquatic skills: %w", err)
	}
	for i := range land {
		for _, skill := range []int{land[i], aquatic[i]} {
			palette, err := paletteID(profession, skill)
			if err != nil {
				return nil, err
			}
			data = binary.LittleEndian.AppendUint16(data, palette)
		}
	}

	switch build.Profession {
	case "Ranger":
		extra, err := c.encodePets(build.Pets)
		if err != nil {
			return nil, err
		}
		data = append(data, extra...)
	case "Revenant":
		extra, err := c.encodeLegends(build, profession, selections)
		if err != nil {
			return nil, err
		}
		data = append(data, extra...)
	default:
		data = append(data, make([]byte, 16)...)
	}

	return data, nil
}

func (c buildCatalog) traitPositions(profession string, selected gw2api.SelectedSpec) (byte, error) {
	if selected.ID == 0 && len(selected.Traits) == 0 {
		return 0, nil
	}
	if len(selected.Traits) != 3 {
		return 0, fmt.Errorf("specialization %d does not contain three trait slots", selected.ID)
	}
	spec, ok := c.specs[selected.ID]
	if selected.ID != 0 && (!ok || selected.ID < 0 || selected.ID > math.MaxUint8 || spec.Profession != profession || len(spec.MajorTraits) != 9) {
		return 0, fmt.Errorf("specialization %d has no usable trait mapping for %s", selected.ID, profession)
	}
	var positions byte
	for tier, trait := range selected.Traits {
		if trait == 0 {
			continue
		}
		if selected.ID == 0 {
			return 0, fmt.Errorf("trait %d has no specialization", trait)
		}
		position := slices.Index(spec.MajorTraits[tier*3:tier*3+3], trait)
		if position < 0 {
			return 0, fmt.Errorf("trait %d is not in tier %d of specialization %d", trait, tier+1, selected.ID)
		}
		positions |= byte(position+1) << (2 * tier)
	}
	return positions, nil
}

func orderedSkills(bar *gw2api.SkillBar) ([5]int, error) {
	if bar == nil || len(bar.Utilities) != 3 {
		return [5]int{}, fmt.Errorf("missing skill bar slots")
	}
	return skillSlots(bar), nil
}

func skillSlots(bar *gw2api.SkillBar) [5]int {
	var slots [5]int
	if bar != nil {
		slots[0], slots[4] = bar.Heal, bar.Elite
		copy(slots[1:4], bar.Utilities)
	}
	return slots
}

func paletteID(profession gw2api.Profession, skill int) (uint16, error) {
	if skill == 0 {
		return 0, nil
	}
	var palette int
	for _, pair := range profession.SkillsByPalette {
		if len(pair) != 2 || pair[1] != skill {
			continue
		}
		if palette != 0 && palette != pair[0] {
			return 0, fmt.Errorf("skill %d has multiple palette IDs for %s", skill, profession.ID)
		}
		palette = pair[0]
	}
	if palette < 1 || palette > math.MaxUint16 {
		return 0, fmt.Errorf("skill %d has no palette ID for %s", skill, profession.ID)
	}
	return uint16(palette), nil
}

func (c buildCatalog) encodePets(pets *gw2api.SelectedPets) ([]byte, error) {
	if pets == nil || len(pets.Terrestrial) != 2 || len(pets.Aquatic) != 2 {
		return nil, fmt.Errorf("missing Ranger pet slots")
	}
	extra := make([]byte, 0, 16)
	for _, environment := range [][]int{pets.Terrestrial, pets.Aquatic} {
		for _, pet := range environment {
			if pet != 0 && (pet < 0 || pet > math.MaxUint8 || c.pets[pet] == "") {
				return nil, fmt.Errorf("pet %d has no usable pet ID", pet)
			}
			extra = append(extra, byte(pet))
		}
	}
	return append(extra, make([]byte, 12)...), nil
}

func (c buildCatalog) encodeLegends(build gw2api.CharacterBuild, profession gw2api.Profession, selections buildSelections) ([]byte, error) {
	extra := make([]byte, 0, 16)
	for _, environment := range [][]string{build.Legends, build.AquaticLegends} {
		for _, id := range environment {
			legend := c.legends[id]
			if id != "" && (legend.Code < 1 || legend.Code > math.MaxUint8) {
				return nil, fmt.Errorf("legend %q has no build code mapping", id)
			}
			extra = append(extra, byte(legend.Code))
		}
	}
	for i, skills := range [][]int{selections.inactiveLandSkills, selections.inactiveAquaticSkills} {
		if extra[2*i+1] == 0 {
			if slices.ContainsFunc(skills, func(skill int) bool { return skill != 0 }) {
				return nil, fmt.Errorf("inactive Revenant utility skills have no selected legend")
			}
			extra = append(extra, make([]byte, 6)...)
			continue
		}
		if len(skills) != 3 {
			return nil, fmt.Errorf("inactive Revenant legend utility order must contain three slots")
		}
		for _, skill := range skills {
			palette, err := paletteID(profession, skill)
			if err != nil {
				return nil, err
			}
			extra = binary.LittleEndian.AppendUint16(extra, palette)
		}
	}
	return extra, nil
}
