package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"world": providerserver.NewProtocol6WithError(New("test")()),
}

func config(dir, body string) string {
	return fmt.Sprintf("provider \"world\" {\n  output_dir = %q\n}\n%s", dir, body)
}

func castleFile(dir, name string) string { return filepath.Join(dir, "castles", name+".json") }

func worldCastles(t *testing.T, dir string) int {
	data, err := os.ReadFile(filepath.Join(dir, "world.json"))
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		Castles []json.RawMessage `json:"castles"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	return len(w.Castles)
}

func TestAccCastleLifecycle(t *testing.T) {
	dir := t.TempDir()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy: func(*terraform.State) error {
			if _, err := os.Stat(castleFile(dir, "north")); !os.IsNotExist(err) {
				return fmt.Errorf("castle file still there after destroy")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{ // create: plan already knows the block count and the top view
				Config: config(dir, `resource "world_castle" "a" { name = "north" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("world_castle.a", plancheck.ResourceActionCreate),
					plancheck.ExpectKnownValue("world_castle.a", tfjsonPath("block_count"), knownInt(384)),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("world_castle.a", "id", "north"),
					resource.TestCheckResourceAttr("world_castle.a", "change", "new castle: +384 blocks"),
					resource.TestMatchResourceAttr("world_castle.a", "top_view", regexp.MustCompile(`(?m)^TTT#########TTT$`)),
					func(*terraform.State) error {
						if _, err := os.Stat(castleFile(dir, "north")); err != nil {
							return err
						}
						if n := worldCastles(t, dir); n != 1 {
							return fmt.Errorf("world.json has %d castles, want 1", n)
						}
						return nil
					},
				),
			},
			{ // same config again: nothing to do
				Config: config(dir, `resource "world_castle" "a" { name = "north" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectEmptyPlan(),
				}},
			},
			{ // raise the walls and add a keep: an in-place update with a block diff
				Config: config(dir, `resource "world_castle" "a" {
  name        = "north"
  wall_height = 5
  keep_height = 6
}`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("world_castle.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("world_castle.a", "change", regexp.MustCompile(`^\+\d+ blocks, -1 blocks, 0 blocks change type$`)), // -1: the flag moves from a tower to the keep
					resource.TestCheckResourceAttr("world_castle.a", "block_count", "475"),
					resource.TestMatchResourceAttr("world_castle.a", "top_view", regexp.MustCompile(`K`)),
				),
			},
			{ // a new name means a new castle
				Config: config(dir, `resource "world_castle" "a" {
  name        = "north2"
  wall_height = 5
  keep_height = 6
}`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("world_castle.a", plancheck.ResourceActionDestroyBeforeCreate),
				}},
				Check: func(*terraform.State) error {
					if _, err := os.Stat(castleFile(dir, "north")); !os.IsNotExist(err) {
						return fmt.Errorf("old castle file should be gone")
					}
					_, err := os.Stat(castleFile(dir, "north2"))
					return err
				},
			},
			{ // back to the first name so CheckDestroy can look for it
				Config: config(dir, `resource "world_castle" "a" { name = "north" }`),
			},
		},
	})
}

func TestAccCastleValidation(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		`width = 3`:           `width must be between 7 and 41`,
		`tower_height = 3`:    `tower_height must be 0`,
		`material = "cheese"`: `material must be one of`,
		`wall_height = 13`:    `wall_height must be between 2 and 12`,
		`keep_height = 25`:    `keep_height must be between 0 and 24`,
	}
	for attr, msg := range cases {
		t.Run(attr, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      config(dir, fmt.Sprintf("resource \"world_castle\" \"a\" {\n  name = \"bad\"\n  %s\n}", attr)),
					ExpectError: regexp.MustCompile(msg),
				}},
			})
		})
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      config(dir, `resource "world_castle" "a" { name = "Has Spaces" }`),
			ExpectError: regexp.MustCompile(`name must be`),
		}},
	})
}

func TestAccCastleDrift(t *testing.T) {
	dir := t.TempDir()
	cfg := config(dir, `resource "world_castle" "a" {
  name  = "drift"
  width = 9
  depth = 9
}`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: cfg},
			{ // someone deletes the castle file: the plan rebuilds it
				PreConfig: func() { _ = os.Remove(castleFile(dir, "drift")) },
				Config:    cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("world_castle.a", plancheck.ResourceActionCreate),
				}},
			},
			{ // someone edits the file: the plan updates it back
				PreConfig: func() {
					p := castleFile(dir, "drift")
					data, _ := os.ReadFile(p)
					var f map[string]any
					_ = json.Unmarshal(data, &f)
					blocks := f["blocks"].([]any)
					f["blocks"] = blocks[:len(blocks)-10]
					out, _ := json.Marshal(f)
					_ = os.WriteFile(p, out, 0o644)
				},
				Config: cfg,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("world_castle.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.TestCheckResourceAttr("world_castle.a", "change", "rewrite the castle file to match the config"),
			},
			{ // import an existing castle file
				ResourceName:            "world_castle.a",
				ImportState:             true,
				ImportStateId:           "drift",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change"},
				Config:                  cfg,
			},
		},
	})
}
