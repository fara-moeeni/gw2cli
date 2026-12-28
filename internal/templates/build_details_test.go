package templates

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gw2cli/pkg/gw2api"
)

func TestBuildDetails(t *testing.T) {
	tests := []struct {
		name        string
		build       string
		catalog     map[string]detailResponse
		want        []string
		reason      string
		checkTraits bool
	}{
		{
			name: "normal build",
			build: `{"profession":"Necromancer","specializations":[{"id":39,"traits":[2013,816,801]},{},{}],
				"skills":{"heal":10,"utilities":[11,12,13],"elite":14},
				"aquatic_skills":{"heal":20,"utilities":[21,22,23],"elite":24}}`,
			catalog: map[string]detailResponse{
				"/specializations": {"39", 200, `[{"id":39,"name":"Curses","profession":"Necromancer","major_traits":[1883,2013,815,816,1693,812,813,1696,801]}]`},
				"/traits": {"2013,816,801", 200, `[{"id":801,"name":"Lingering Curse","tier":3,"order":2},
					{"id":2013,"name":"Plague Sending","tier":1,"order":1},{"id":816,"name":"Master of Corruption","tier":2,"order":0}]`},
				"/skills": {"10,11,12,13,14,20,21,22,23,24", 200, `[
					{"id":10,"name":"Land Heal"},{"id":11,"name":"Land One"},{"id":12,"name":"Land Two"},{"id":13,"name":"Land Three"},{"id":14,"name":"Land Elite"},
					{"id":20,"name":"Water Heal"},{"id":21,"name":"Water One"},{"id":22,"name":"Water Two"},{"id":23,"name":"Water Three"},{"id":24,"name":"Water Elite"}]`},
				"/professions": {"Necromancer", 200, `[{"id":"Necromancer","code":8,
					"skills_by_palette":[[1,10],[2,11],[3,12],[4,13],[5,14],[6,20],[7,21],[8,22],[9,23],[10,24]]}]`},
			},
			want: []string{
				"| Heal | Land Heal | Water Heal |", "| Utility 1 | Land One | Water One |",
				"| Utility 2 | Land Two | Water Two |", "| Utility 3 | Land Three | Water Three |",
				"| Elite | Land Elite | Water Elite |", "- Curses: 2 1 3 (Plague Sending, Master of Corruption, Lingering Curse)",
			},
			checkTraits: true,
		},
		{
			name: "empty slots",
			build: `{"profession":"Necromancer","specializations":[{"id":39,"traits":[null,0,null]},{},{}],
				"skills":{"utilities":[null,0,null]}}`,
			catalog: map[string]detailResponse{
				"/specializations": {"39", 200, `[{"id":39,"name":"Curses","profession":"Necromancer","major_traits":[1883,2013,815,816,1693,812,813,1696,801]}]`},
				"/professions":     {"Necromancer", 200, `[{"id":"Necromancer","code":8}]`},
			},
			reason: "aquatic skills: missing skill bar slots",
			want:   []string{"| Heal | - | - |", "| Utility 1 | - | - |", "| Utility 2 | - | - |", "| Utility 3 | - | - |", "| Elite | - | - |", "- Curses: - - - (-, -, -)\n- -: - - - (-, -, -)\n- -: - - - (-, -, -)\n"},
		},
		{
			name: "Ranger",
			build: `{"profession":"Ranger","specializations":[{},{},{}],"skills":{"utilities":[null,null,null]},
				"aquatic_skills":{"utilities":[null,null,null]},"pets":{"terrestrial":[14,0],"aquatic":[15,16]}}`,
			catalog: map[string]detailResponse{
				"/pets":        {"14,15,16", 206, `[{"id":14,"name":"Pet on Land"},{"id":15,"name":"Pet in Water"}]`},
				"/professions": {"Ranger", 200, `[{"id":"Ranger","code":4}]`},
			},
			reason: "pet 16 has no usable pet ID",
			want:   []string{"## Pets", "| Pet 1 | Pet on Land | Pet in Water |", "| Pet 2 | - | unknown (16) |"},
		},
		{
			name: "Revenant with missing legend data",
			build: `{"profession":"Revenant","skills":{"utilities":[null,11]},"legends":["Legend2","LegendMissing"],
				"aquatic_legends":["Legend2","Legend3"],"specializations":[{"id":50,"traits":[32,33,31]}]}`,
			catalog: map[string]detailResponse{
				"/legends":         {"Legend2,Legend3,LegendMissing", 206, `[{"id":"Legend2","swap":28134},{"id":"Legend3","swap":999}]`},
				"/skills":          {"11,28134,999", 206, `[{"id":11,"name":"Land Two"},{"id":28134,"name":"Legendary Assassin Stance"}]`},
				"/specializations": {"50", 200, `[{"id":50,"name":"Fixture Spec"}]`},
				"/traits":          {"31,32,33", 206, `[{"id":31,"name":"Adept Trait","tier":1},{"id":33,"name":"Grandmaster Trait","tier":3,"order":0}]`},
			},
			reason: "missing selections (inactive terrestrial Revenant legend utility order, inactive aquatic Revenant legend utility order)",
			want: []string{
				"| Utility 1 | - | - |", "| Utility 2 | Land Two | - |", "| Utility 3 | - | - |", "## Legends",
				"- Fixture Spec: - - 1 (Adept Trait, unknown (32), Grandmaster Trait)",
				"| Legend 1 | Legendary Assassin Stance | Legendary Assassin Stance |", "| Legend 2 | unknown (LegendMissing) | unknown (999) |",
			},
		},
		{
			name:  "unresolved IDs",
			build: `{"profession":"Necromancer","specializations":[{"id":999,"traits":[998,0,997]},{},{}],"skills":{"heal":996}}`,
			catalog: map[string]detailResponse{
				"/specializations": {"999", 404, invalidDetailIDs},
				"/traits":          {"997,998", 404, invalidDetailIDs},
				"/skills":          {"996", 404, invalidDetailIDs},
				"/professions":     {"Necromancer", 200, `[{"id":"Necromancer","code":8}]`},
			},
			reason: "specialization 999 has no usable trait mapping for Necromancer",
			want:   []string{"| Heal | unknown (996) | - |", "- unknown (999): - - - (unknown (998), -, unknown (997))"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tab gw2api.BuildTab
			if err := json.Unmarshal([]byte(`{"tab":1,"build":`+tt.build+`}`), &tab); err != nil {
				t.Fatal(err)
			}
			transport := detailTransport{t: t, catalog: tt.catalog, seen: make(map[string]bool)}
			client := gw2api.NewClientWithHTTPClient("fixture-token", &http.Client{Transport: transport})
			doc, err := ShowBuildDetails(client, tab)
			if err != nil {
				t.Fatal(err)
			}
			for path := range tt.catalog {
				if !transport.seen[path] {
					t.Errorf("missing request for %s", path)
				}
			}
			code := doc.Blocks[0].Code
			if tt.reason == "" && code == "" {
				t.Fatalf("missing build code: %v", doc.Blocks[0].Lines)
			}
			if tt.checkTraits {
				wire, err := base64.StdEncoding.DecodeString(code[2 : len(code)-1])
				if err != nil || len(wire) < 4 || wire[2] != 39 {
					t.Fatalf("bad code %q: %v", code, err)
				}
				_, details, _ := strings.Cut(doc.Blocks[2].Lines[0], ": ")
				positions, _, _ := strings.Cut(details, " (")
				var encoded []string
				for tier := range 3 {
					encoded = append(encoded, strconv.Itoa(int(wire[3]>>(2*tier)&3)))
				}
				if positions != strings.Join(encoded, " ") {
					t.Errorf("shown trait positions %q differ from encoded positions %v", positions, encoded)
				}
			}
			for _, format := range []string{"markdown", "notion"} {
				t.Run(format, func(t *testing.T) {
					renderer, err := NewRenderer(format)
					if err != nil {
						t.Fatal(err)
					}
					var out strings.Builder
					if err := renderer.Render(&out, doc); err != nil {
						t.Fatal(err)
					}
					top := "`" + code + "`"
					if format == "notion" {
						top = "```\n" + code + "\n```"
					}
					if tt.reason != "" {
						top = "- Unavailable: " + tt.reason
					}
					_, body, _ := strings.Cut(out.String(), "\n\n")
					if !strings.HasPrefix(body, top+"\n\n## Skills\n\n| Slot | Land | Aquatic |\n") {
						t.Errorf("unexpected build overview:\n%s", out.String())
					}
					for _, want := range tt.want {
						if !strings.Contains(body, want) {
							t.Errorf("missing %q in:\n%s", want, body)
						}
					}
				})
			}
		})
	}
}

const invalidDetailIDs = `{"text":"all ids provided are invalid"}`

type detailResponse struct {
	ids    string
	status int
	body   string
}

type detailTransport struct {
	t       *testing.T
	catalog map[string]detailResponse
	seen    map[string]bool
}

func (tr detailTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	path := strings.TrimPrefix(req.URL.Path, "/v2")
	fixture, ok := tr.catalog[path]
	if !ok || tr.seen[path] {
		tr.t.Errorf("unexpected request %s", req.URL.Path)
		fixture = detailResponse{status: http.StatusBadRequest, body: `{}`}
	}
	tr.seen[path] = true
	ids := strings.Split(req.URL.Query().Get("ids"), ",")
	slices.Sort(ids)
	want := strings.Split(fixture.ids, ",")
	slices.Sort(want)
	if !slices.Equal(ids, want) {
		tr.t.Errorf("%s requested IDs %v, want %v", path, ids, want)
	}
	if req.Header.Get("X-Schema-Version") != "2022-03-23T19:00:00.000Z" || req.Header.Get("Authorization") != "" || req.URL.Query().Has("access_token") {
		tr.t.Errorf("%s did not use an unauthenticated, schema-pinned request", path)
	}
	return &http.Response{
		StatusCode: fixture.status,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(fixture.body)),
	}, nil
}
