package gw2api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompletionCharacterNames(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/characters" || r.URL.RawQuery != "" ||
			r.Header.Get("Authorization") != "Bearer fixture-token" {
			t.Errorf("unexpected character-name request: %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `["Éloïse d'Arc"]`)
	}))
	defer server.Close()

	c := NewCompletionClient("fixture-token")
	c.rest.SetBaseURL(server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	names, err := c.GetCharacterNames(ctx)
	if err != nil || len(names) != 1 || names[0] != "Éloïse d'Arc" {
		t.Fatalf("character names = %q, error = %v", names, err)
	}
	cancel()
	if names, err := c.GetCharacterNames(ctx); len(names) != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request = %q, %v", names, err)
	}
}

func TestCharacterTemplateRequests(t *testing.T) {
	tests := []struct {
		path string
		body string
		run  func(*Client) error
	}{
		{
			"equipmenttabs",
			`[{"tab":2,"name":"Fixture","is_active":true,"equipment":[{"id":42,"slot":"Helm","skin":3,"dyes":[null,5],"upgrades":[4],"infusions":[8],"stats":{"id":7}}]}]`,
			func(c *Client) error {
				tabs, err := c.GetEquipmentTabs("A B%/é")
				if err != nil {
					return err
				}
				if len(tabs) != 1 || len(tabs[0].Equipment) != 1 || !tabs[0].Active {
					return fmt.Errorf("unexpected equipment tabs: %+v", tabs)
				}
				e := tabs[0].Equipment[0]
				if e.Slot != "Helm" || e.ID != 42 || e.Skin != 3 || e.Dyes[0] != 0 || e.Dyes[1] != 5 || e.Stats.ID != 7 {
					return fmt.Errorf("unexpected equipment entry: %+v", e)
				}
				return nil
			},
		},
		{
			"buildtabs",
			`[{"tab":1,"is_active":true,"build":{"name":"Fixture","profession":"Ranger","specializations":[{"id":1,"traits":[2,null,3]}],"pets":{"terrestrial":[1,null],"aquatic":[null,null]}}}]`,
			func(c *Client) error {
				tabs, err := c.GetBuildTabs("A B%/é")
				if err != nil {
					return err
				}
				if len(tabs) != 1 || tabs[0].Build.Name != "Fixture" || tabs[0].Build.Pets.Terrestrial[1] != 0 {
					return fmt.Errorf("unexpected build tabs: %+v", tabs)
				}
				return nil
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if path := r.URL.EscapedPath(); path != "/characters/A%20B%25%2F%C3%A9/"+tt.path {
					t.Errorf("escaped path = %q", path)
				}
				if r.URL.RawQuery != "tabs=all" || r.Header.Get("Authorization") != "Bearer fixture-token" ||
					r.Header.Get("X-Schema-Version") != templateSchema {
					t.Errorf("unexpected template request: %s", r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			c := NewClient("fixture-token")
			c.rest.SetBaseURL(server.URL)
			if err := tt.run(c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTemplatePermissions(t *testing.T) {
	tests := []struct{ permissions, missing string }{
		{`["account","characters","builds"]`, ""},
		{`["account","characters","inventories"]`, "builds"},
		{`["builds"]`, "account, characters"},
	}
	for _, tt := range tests {
		t.Run(tt.permissions, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/tokeninfo" || r.Header.Get("X-Schema-Version") != templateSchema {
					t.Errorf("unexpected token info request: %s", r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"permissions":%s}`, tt.permissions)
			}))
			defer server.Close()

			c := NewClient("fixture-token")
			c.rest.SetBaseURL(server.URL)
			err := c.CheckTemplatePermissions()
			if tt.missing == "" && err != nil || tt.missing != "" && (err == nil || !strings.Contains(err.Error(), tt.missing)) {
				t.Errorf("missing = %q, got error %v", tt.missing, err)
			}
		})
	}
}

func TestTemplateBulkResolution(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/items" || r.URL.Query().Get("ids") != "42,43" {
			t.Errorf("unexpected item request: %s", r.URL)
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Schema-Version") != templateSchema {
			t.Error("public template resolver must use the pinned schema and omit credentials")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPartialContent)
		fmt.Fprint(w, `[{"id":42,"name":"Fixture Axe","details":{"type":"Axe","infix_upgrade":{"id":7}}}]`)
	}))
	defer server.Close()

	c := NewClient("fixture-token")
	c.rest.SetBaseURL(server.URL)
	items, err := c.GetEquipmentItems([]int{42, 43, 42})
	if err != nil || len(items) != 1 || items[0].Details.Type != "Axe" || items[0].Details.InfixUpgrade.ID != 7 {
		t.Fatalf("items = %+v, error = %v", items, err)
	}
}
