package gw2api

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/go-resty/resty/v2"
)

const templateSchema = "2022-03-23T19:00:00.000Z"

type EquipmentTab struct {
	Tab       int                 `json:"tab"`
	Name      string              `json:"name"`
	Active    bool                `json:"is_active"`
	Equipment []TemplateEquipment `json:"equipment"`
}

type TemplateEquipment struct {
	EquipmentSlot
	Skin      int   `json:"skin"`
	Dyes      []int `json:"dyes"`
	Upgrades  []int `json:"upgrades"`
	Infusions []int `json:"infusions"`
	Stats     *struct {
		ID int `json:"id"`
	} `json:"stats"`
}

type EquipmentItem struct {
	Item
	Details struct {
		Type         string `json:"type"`
		InfixUpgrade struct {
			ID int `json:"id"`
		} `json:"infix_upgrade"`
	} `json:"details"`
}

type BuildTab struct {
	Tab    int            `json:"tab"`
	Active bool           `json:"is_active"`
	Build  CharacterBuild `json:"build"`
}

type CharacterBuild struct {
	Name            string         `json:"name"`
	Profession      string         `json:"profession"`
	Specializations []SelectedSpec `json:"specializations"`
	Skills          *SkillBar      `json:"skills"`
	AquaticSkills   *SkillBar      `json:"aquatic_skills"`
	Legends         []string       `json:"legends"`
	AquaticLegends  []string       `json:"aquatic_legends"`
	Pets            *SelectedPets  `json:"pets"`
}

type SelectedSpec struct {
	ID     int   `json:"id"`
	Traits []int `json:"traits"`
}

type SkillBar struct {
	Heal      int   `json:"heal"`
	Utilities []int `json:"utilities"`
	Elite     int   `json:"elite"`
}

type SelectedPets struct {
	Terrestrial []int `json:"terrestrial"`
	Aquatic     []int `json:"aquatic"`
}

type Profession struct {
	ID              string  `json:"id"`
	Code            int     `json:"code"`
	SkillsByPalette [][]int `json:"skills_by_palette"`
}

type Specialization struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Profession  string `json:"profession"`
	MajorTraits []int  `json:"major_traits"`
}

type Trait struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Tier  int    `json:"tier"`
	Order *int   `json:"order"`
}

type Legend struct {
	ID   string `json:"id"`
	Code int    `json:"code"`
	Swap int    `json:"swap"`
}

func (c *Client) schemaRequest() *resty.Request {
	return c.rest.R().SetHeader("X-Schema-Version", templateSchema)
}

func (c *Client) CheckTemplatePermissions() error {
	var info struct {
		Permissions []string `json:"permissions"`
	}
	if err := c.templateRequest(context.Background(), "/tokeninfo", &info, false); err != nil {
		return err
	}
	var missing []string
	for _, permission := range []string{"account", "characters", "builds"} {
		if !slices.Contains(info.Permissions, permission) {
			missing = append(missing, permission)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("API key missing required permission(s): %s", strings.Join(missing, ", "))
	}
	return nil
}

func (c *Client) GetEquipmentTabs(character string) ([]EquipmentTab, error) {
	return c.GetEquipmentTabsContext(context.Background(), character)
}

func (c *Client) GetEquipmentTabsContext(ctx context.Context, character string) ([]EquipmentTab, error) {
	var tabs []EquipmentTab
	err := c.templateRequest(ctx, "/characters/"+url.PathEscape(character)+"/equipmenttabs", &tabs, true)
	slices.SortStableFunc(tabs, func(a, b EquipmentTab) int { return cmp.Compare(a.Tab, b.Tab) })
	return tabs, err
}

func (c *Client) GetBuildTabs(character string) ([]BuildTab, error) {
	return c.GetBuildTabsContext(context.Background(), character)
}

func (c *Client) GetBuildTabsContext(ctx context.Context, character string) ([]BuildTab, error) {
	var tabs []BuildTab
	err := c.templateRequest(ctx, "/characters/"+url.PathEscape(character)+"/buildtabs", &tabs, true)
	slices.SortStableFunc(tabs, func(a, b BuildTab) int { return cmp.Compare(a.Tab, b.Tab) })
	return tabs, err
}

func (c *Client) templateRequest(ctx context.Context, path string, result any, allTabs bool) error {
	var apiError struct {
		Text string `json:"text"`
	}
	req := c.schemaRequest().SetContext(ctx).SetAuthToken(c.apiKey).SetResult(result).SetError(&apiError)
	if allTabs {
		req.SetQueryParam("tabs", "all")
	}
	resp, err := req.Get(path)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", path, err)
	}
	if resp.IsError() {
		return fmt.Errorf("fetch %s: %s", path, strings.TrimSpace(resp.Status()+" "+apiError.Text))
	}
	return nil
}

func (c *Client) GetEquipmentItems(ids []int) ([]EquipmentItem, error) {
	return resolveIDs[EquipmentItem](c, "/items", ids, nil, true)
}

func (c *Client) ResolveItemStats(ids []int) ([]NamedEntity, error) {
	return resolveIDs[NamedEntity](c, "/itemstats", ids, nil, true)
}

func (c *Client) ResolvePets(ids []int) ([]NamedEntity, error) {
	return resolveIDs[NamedEntity](c, "/pets", ids, nil, true)
}

func (c *Client) ResolveSpecializations(ids []int) ([]Specialization, error) {
	return resolveIDs[Specialization](c, "/specializations", ids, nil, true)
}

func (c *Client) ResolveSkills(ids []int) ([]NamedEntity, error) {
	return resolveIDs[NamedEntity](c, "/skills", ids, nil, true)
}

func (c *Client) ResolveTraits(ids []int) ([]Trait, error) {
	return resolveIDs[Trait](c, "/traits", ids, nil, true)
}

func (c *Client) ResolveProfessions(ids []string) ([]Profession, error) {
	return resolveBatch[Profession](c, "/professions", ids, nil, true)
}

func (c *Client) ResolveLegends(ids []string) ([]Legend, error) {
	return resolveBatch[Legend](c, "/legends", ids, nil, true)
}

func resolveIDs[T any](c *Client, path string, ids []int, progress func(int, int, []T), allowMissing bool) ([]T, error) {
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = strconv.Itoa(id)
	}
	return resolveBatch(c, path, keys, progress, allowMissing)
}

func resolveBatch[T any](c *Client, path string, ids []string, progress func(int, int, []T), allowMissing bool) ([]T, error) {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool)
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	var result []T
	for batch := range slices.Chunk(unique, 200) {
		var values []T
		resp, err := c.schemaRequest().SetQueryParam("ids", strings.Join(batch, ",")).
			SetResult(&values).Get(path)
		if err != nil {
			return result, fmt.Errorf("resolve %s: %w", path, err)
		}
		// An entirely missing batch may be 404; valid subsets return 206.
		if allowMissing && resp.StatusCode() == 404 && strings.Contains(resp.String(), "all ids provided are invalid") {
			continue
		}
		if resp.IsError() {
			return result, fmt.Errorf("resolve %s: %s", path, resp.Status())
		}
		result = append(result, values...)
		if progress != nil {
			progress(len(result), len(unique), values)
		}
	}
	return result, nil
}
