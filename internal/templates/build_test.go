package templates

import (
	"strings"
	"testing"

	"gw2cli/pkg/gw2api"
)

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
		{"missing weapons", "Guardian", "weapon and skill-variant arrays", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.weapons = nil
		}},
		{"missing variants", "Guardian", "weapon and skill-variant arrays", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.skillVariants = nil
		}},
		{"unknown pet", "Ranger", "pet 999", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Pets.Aquatic[1] = 999
		}},
		{"unknown legend", "Revenant", "legend", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			b.Legends[0] = "Unknown"
		}},
		{"missing inactive utilities", "Revenant", "inactive Revenant legend", func(b *gw2api.CharacterBuild, c *buildCatalog, s *buildSelections) {
			s.inactiveAquaticSkills = nil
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
