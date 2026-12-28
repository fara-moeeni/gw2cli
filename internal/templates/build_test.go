package templates

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"gw2cli/pkg/gw2api"
)

func TestBuildTabsReportMissingLegendSelections(t *testing.T) {
	// Anonymized examples shaped like the documented build-tab response.
	const response = `[
		{"tab":2,"is_active":false,"build":{"name":"Support","profession":"Revenant",
			"legends":["Legend1","Legend2"],"aquatic_legends":["Legend3",null]}},
		{"tab":3,"is_active":false,"build":{"name":"Aquatic","profession":"Revenant",
			"legends":["Legend1",null],"aquatic_legends":["Legend3","Legend4"]}},
		{"tab":4,"is_active":true,"build":{"name":"Incomplete","profession":"Revenant",
			"legends":["Legend1",null]}}
	]`
	var tabs []gw2api.BuildTab
	if err := json.Unmarshal([]byte(response), &tabs); err != nil {
		t.Fatal(err)
	}

	want := []Build{
		{Tab: 2, Title: "Support", Reason: "missing selections (inactive terrestrial Revenant legend utility order)"},
		{Tab: 3, Title: "Aquatic", Reason: "missing selections (inactive aquatic Revenant legend utility order)"},
		{Tab: 4, Title: "Incomplete", Active: true, Reason: "missing selections (aquatic Revenant legend slots)"},
	}
	// All tabs lack required core data, so no catalog calls are needed.
	if got, err := ResolveBuilds(nil, tabs); err != nil || !slices.Equal(got, want) {
		t.Fatalf("builds = %+v, %v, want %+v", got, err, want)
	}
}

func TestEncodeGameCopiedScourgeBuild(t *testing.T) {
	// Anonymized build-tab response paired with Copy Build Template from the same tab.
	const response = `{
		"tab":1,"is_active":false,"build":{
			"name":"Scourge fixture","profession":"Necromancer",
			"specializations":[
				{"id":39,"traits":[2013,816,801]},
				{"id":50,"traits":[875,894,905]},
				{"id":60,"traits":[2074,2067,2164]}
			],
			"skills":{"heal":21762,"utilities":[10544,10622,10562],"elite":10549},
			"aquatic_skills":{"heal":10548,"utilities":[10620,10622,10612],"elite":10549}
		}
	}`
	const copiedCode = "[&DQgnNjI1PCooD6IAgAB3AXUBdQH1AHYBkgCSAAAAAAAAAAAAAAAAAAAAAAADVgBmADYAAA==]"
	var tab gw2api.BuildTab
	if err := json.Unmarshal([]byte(response), &tab); err != nil {
		t.Fatal(err)
	}

	// Public catalog values fetched with the template schema.
	catalog := buildCatalog{
		professions: map[string]gw2api.Profession{
			"Necromancer": {ID: "Necromancer", Code: 8, SkillsByPalette: [][]int{
				{128, 10544}, {146, 10549}, {162, 10548}, {245, 10562},
				{373, 10622}, {374, 10612}, {375, 10620}, {3880, 21762},
			}},
		},
		specs: map[int]gw2api.Specialization{
			39: {ID: 39, Profession: "Necromancer", MajorTraits: []int{1883, 2013, 815, 816, 1693, 812, 813, 1696, 801}},
			50: {ID: 50, Profession: "Necromancer", MajorTraits: []int{875, 898, 888, 894, 861, 892, 889, 893, 905}},
			60: {ID: 60, Profession: "Necromancer", MajorTraits: []int{2167, 2074, 2102, 2059, 2067, 2123, 2112, 2164, 2080}},
		},
	}
	const coreCode = "[&DQgnNjI1PCooD6IAgAB3AXUBdQH1AHYBkgCSAAAAAAAAAAAAAAAAAAAAAAA=]"
	tabBuilds, err := ResolveBuilds(buildCatalogFixtureClient{catalog}, []gw2api.BuildTab{tab})
	want := []Build{{Tab: 1, Title: "Scourge fixture", Code: coreCode}}
	if err != nil || !slices.Equal(tabBuilds, want) {
		t.Fatalf("build tab alone = %+v, %v, want %+v", tabBuilds, err, want)
	}

	// The copied link supplies Scepter, Torch, Pistol and an explicit zero override count.
	selections := buildSelections{weapons: []int{86, 102, 54}, skillVariants: []int{}}
	got, err := catalog.encode(tab.Build, selections)
	if err != nil || got != copiedCode {
		t.Fatalf("encode = %q, %v, want %s", got, err, copiedCode)
	}
}

type buildCatalogFixtureClient struct{ catalog buildCatalog }

func (c buildCatalogFixtureClient) ResolveProfessions([]string) ([]gw2api.Profession, error) {
	return slices.Collect(maps.Values(c.catalog.professions)), nil
}

func (c buildCatalogFixtureClient) ResolveSpecializations([]int) ([]gw2api.Specialization, error) {
	return slices.Collect(maps.Values(c.catalog.specs)), nil
}

func (c buildCatalogFixtureClient) ResolveLegends([]string) ([]gw2api.Legend, error) {
	return slices.Collect(maps.Values(c.catalog.legends)), nil
}

func (c buildCatalogFixtureClient) ResolvePets([]int) ([]gw2api.NamedEntity, error) {
	var pets []gw2api.NamedEntity
	for id, name := range c.catalog.pets {
		pets = append(pets, gw2api.NamedEntity{ID: id, Name: name})
	}
	return pets, nil
}

func TestEncodeBuildProfessions(t *testing.T) {
	// Synthetic vectors cross-checked with @gw2/chatlink; game imports are a separate check.
	tests := []struct{ profession, code string }{
		{"Guardian", "[&DQEROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Warrior", "[&DQIROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Engineer", "[&DQMROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Ranger", "[&DQQROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAg4PEAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Thief", "[&DQUROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Elementalist", "[&DQYROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Mesmer", "[&DQcROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Necromancer", "[&DQgROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAACNBLNqwFAMCAQ]"},
		{"Revenant", "[&DQkROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgECAwQDAQIBAQEBAgMCBAICNBLNqwFAMCAQ]"},
	}
	for i, tt := range tests {
		t.Run(tt.profession, func(t *testing.T) {
			build, catalog, selections := buildFixture(tt.profession, i+1)
			got, err := catalog.encode(build, selections)
			if err != nil || got != tt.code {
				t.Fatalf("encode = %q, %v, want %s", got, err, tt.code)
			}
		})
	}
}

func TestEncodeBuildIncomplete(t *testing.T) {
	tests := []struct {
		name, profession, reason string
		mutate                   func(*gw2api.CharacterBuild, *buildCatalog, *buildSelections)
	}{
		{"unknown profession", "Guardian", "profession", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Profession = "Unknown"
		}},
		{"trait from wrong tier", "Guardian", "not in tier", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Specializations[0].Traits[0] = 9
		}},
		{"unknown skill", "Guardian", "no palette ID", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Skills.Heal = 9999
		}},
		{"ambiguous skill", "Guardian", "multiple palette IDs", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			p := c.professions[b.Profession]
			p.SkillsByPalette = append(p.SkillsByPalette, []int{123, b.Skills.Heal})
			c.professions[b.Profession] = p
		}},
		{"missing aquatic selections", "Guardian", "aquatic skills", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.AquaticSkills = nil
		}},
		{"missing weapons", "Guardian", "missing selections (terrestrial weapon types)", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.weapons = nil
		}},
		{"missing variants", "Guardian", "missing selections (weapon skill overrides)", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.skillVariants = nil
		}},
		{"too many weapons", "Guardian", "maximum 8", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.weapons = []int{5, 35, 47, 49, 50, 51, 53, 54, 85}
		}},
		{"unknown pet", "Ranger", "pet 999", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Pets.Aquatic[1] = 999
		}},
		{"unknown legend", "Revenant", "legend", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Legends[0] = "Unknown"
		}},
		{"missing inactive utilities", "Revenant", "inactive aquatic Revenant legend utility order", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.inactiveAquaticSkills = nil
		}},
		{"empty utility order with an inactive legend", "Revenant", "utility order must contain three slots", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.inactiveLandSkills = []int{}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			build, catalog, selections := buildFixture(tt.profession, 1)
			tt.mutate(&build, &catalog, &selections)
			got, err := catalog.encode(build, selections)
			if got != "" || err == nil || !strings.Contains(err.Error(), tt.reason) {
				t.Fatalf("encode = %q, %v; want no code and %q", got, err, tt.reason)
			}
		})
	}
}

func TestEncodeBuildEmptyTrailingSelections(t *testing.T) {
	build, catalog, selections := buildFixture("Guardian", 1)
	selections.weapons = []int{}
	selections.skillVariants = []int{}
	want := "[&DQEROQAAAAAAAQACAQEBAgIBAAADAQMCBAEEAgAAAAAAAAAAAAAAAAAAAAAAAA==]"
	got, err := catalog.encode(build, selections)
	if err != nil || got != want {
		t.Fatalf("encode = %q, %v, want %s", got, err, want)
	}
}

func buildFixture(profession string, code int) (gw2api.CharacterBuild, buildCatalog, buildSelections) {
	build := gw2api.CharacterBuild{
		Profession:      profession,
		Specializations: []gw2api.SelectedSpec{{ID: 17, Traits: []int{1, 5, 9}}, {}, {}},
		Skills:          &gw2api.SkillBar{Heal: 10, Utilities: []int{11, 12, 13}, Elite: 14},
		AquaticSkills:   &gw2api.SkillBar{Heal: 20, Utilities: []int{21, 0, 23}, Elite: 24},
		Pets:            &gw2api.SelectedPets{Terrestrial: []int{14, 15}, Aquatic: []int{16, 0}},
		Legends:         []string{"Legend1", "Legend2"}, AquaticLegends: []string{"Legend3", "Legend4"},
	}
	catalog := buildCatalog{
		professions: map[string]gw2api.Profession{
			profession: {ID: profession, Code: code, SkillsByPalette: [][]int{
				{0x100, 10}, {0x101, 11}, {0x102, 12}, {0x103, 13}, {0x104, 14},
				{0x200, 20}, {0x201, 21}, {0x203, 23}, {0x204, 24},
			}},
		},
		specs: map[int]gw2api.Specialization{
			17: {ID: 17, Profession: profession, MajorTraits: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
		},
		pets: map[int]string{14: "Pet A", 15: "Pet B", 16: "Pet C"},
		legends: map[string]gw2api.Legend{
			"Legend1": {Code: 1}, "Legend2": {Code: 2}, "Legend3": {Code: 3}, "Legend4": {Code: 4},
		},
	}
	selections := buildSelections{
		weapons: []int{0x1234, 0xabcd}, skillVariants: []int{0x10203040},
		inactiveLandSkills: []int{13, 12, 11}, inactiveAquaticSkills: []int{21, 23, 24},
	}
	return build, catalog, selections
}
