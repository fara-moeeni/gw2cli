package templates

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math"
	"slices"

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

func ResolveBuilds(client *gw2api.Client, tabs []gw2api.BuildTab) ([]Build, error) {
	var professions, legends []string
	var specs, pets []int
	for _, tab := range tabs {
		b := tab.Build
		if b.Profession != "" {
			professions = append(professions, b.Profession)
		}
		for _, spec := range b.Specializations {
			specs = appendID(specs, spec.ID)
		}
		for _, environment := range [][]string{b.Legends, b.AquaticLegends} {
			for _, legend := range environment {
				if legend != "" {
					legends = append(legends, legend)
				}
			}
		}
		if b.Pets != nil {
			for _, environment := range [][]int{b.Pets.Terrestrial, b.Pets.Aquatic} {
				for _, pet := range environment {
					pets = appendID(pets, pet)
				}
			}
		}
	}

	professionData, err := client.ResolveProfessions(professions)
	if err != nil {
		return nil, err
	}
	specData, err := client.ResolveSpecializations(specs)
	if err != nil {
		return nil, err
	}
	legendData, err := client.ResolveLegends(legends)
	if err != nil {
		return nil, err
	}
	petData, err := client.ResolvePets(pets)
	if err != nil {
		return nil, err
	}

	catalog := buildCatalog{
		professions: make(map[string]gw2api.Profession, len(professionData)),
		specs:       make(map[int]gw2api.Specialization, len(specData)),
		legends:     make(map[string]gw2api.Legend, len(legendData)),
		pets:        namesByID(petData),
	}
	for _, p := range professionData {
		catalog.professions[p.ID] = p
	}
	for _, s := range specData {
		catalog.specs[s.ID] = s
	}
	for _, l := range legendData {
		catalog.legends[l.ID] = l
	}

	builds := make([]Build, 0, len(tabs))
	for _, tab := range tabs {
		b := Build{Tab: tab.Tab, Title: tab.Build.Name, Active: tab.Active}
		// Build tabs omit the trailing selections and the inactive legend's utility order.
		b.Code, err = catalog.encode(tab.Build, buildSelections{})
		if err != nil {
			b.Reason = err.Error()
		}
		builds = append(builds, b)
	}
	return builds, nil
}

func (c buildCatalog) encode(build gw2api.CharacterBuild, selections buildSelections) (string, error) {
	profession, ok := c.professions[build.Profession]
	if !ok || profession.Code < 1 || profession.Code > math.MaxUint8 {
		return "", fmt.Errorf("profession %q has no build code mapping", build.Profession)
	}
	if len(build.Specializations) != 3 {
		return "", fmt.Errorf("build does not contain three specialization slots")
	}

	// Land and aquatic palettes alternate for each skill slot.
	data := []byte{0x0d, byte(profession.Code)}
	for _, spec := range build.Specializations {
		traits, err := c.traitPositions(build.Profession, spec)
		if err != nil {
			return "", err
		}
		data = append(data, byte(spec.ID), traits)
	}
	land, err := orderedSkills(build.Skills)
	if err != nil {
		return "", fmt.Errorf("terrestrial skills: %w", err)
	}
	aquatic, err := orderedSkills(build.AquaticSkills)
	if err != nil {
		return "", fmt.Errorf("aquatic skills: %w", err)
	}
	for i := range land {
		for _, skill := range []int{land[i], aquatic[i]} {
			palette, err := paletteID(profession, skill)
			if err != nil {
				return "", err
			}
			data = binary.LittleEndian.AppendUint16(data, palette)
		}
	}

	switch build.Profession {
	case "Ranger":
		extra, err := c.encodePets(build.Pets)
		if err != nil {
			return "", err
		}
		data = append(data, extra...)
	case "Revenant":
		extra, err := c.encodeLegends(build, profession, selections)
		if err != nil {
			return "", err
		}
		data = append(data, extra...)
	default:
		data = append(data, make([]byte, 16)...)
	}

	if selections.weapons == nil || selections.skillVariants == nil {
		return "", fmt.Errorf("the build tab API does not expose selected weapon and skill-variant arrays")
	}
	if len(selections.weapons) > math.MaxUint8 || len(selections.skillVariants) > math.MaxUint8 {
		return "", fmt.Errorf("too many weapon or skill-variant selections")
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

	return "[&" + base64.StdEncoding.EncodeToString(data) + "]", nil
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

func orderedSkills(bar *gw2api.SkillBar) ([]int, error) {
	if bar == nil || len(bar.Utilities) != 3 {
		return nil, fmt.Errorf("missing skill bar slots")
	}
	return []int{bar.Heal, bar.Utilities[0], bar.Utilities[1], bar.Utilities[2], bar.Elite}, nil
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
	if len(build.Legends) != 2 || len(build.AquaticLegends) != 2 {
		return nil, fmt.Errorf("missing Revenant legend slots")
	}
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
		legend := extra[2*i+1]
		if legend == 0 && skills == nil {
			skills = []int{0, 0, 0}
		}
		if len(skills) != 3 {
			return nil, fmt.Errorf("the build tab API does not expose the inactive Revenant legend's utility skill order")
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
