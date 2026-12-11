# TerraWorld

A Terraform provider, written in Go, that builds a voxel world. Each
`world_castle` resource is a castle made of blocks. `terraform plan` shows what
the world will look like before you apply: the block count, a top view and a
side view of each castle are worked out at plan time, so a change shows up as a
line-by-line diff. `terraform apply` writes the world to disk as `world.json`
and `world.html`, a page that draws it.

![The example world: three castles](docs/world.png)

*The example in `examples/basic`, drawn by `tools/render` from the `world.json` that apply wrote. 1,314 blocks.*

## What a plan looks like

Raising Riverhold's walls from 4 to 6 and turning Dune Fort to obsidian
(`terraform plan -var riverhold_wall=6 -var dune_material=obsidian`). This is
real output, saved in [docs/plan-example.txt](docs/plan-example.txt):

```
  # world_castle.riverhold will be updated in-place
  ~ resource "world_castle" "riverhold" {
      ~ block_count  = 771 -> 867
      ~ change       = "new castle: +771 blocks" -> "+96 blocks, -0 blocks, 0 blocks change type"
        id           = "riverhold"
        name         = "riverhold"
      ~ side_view    = <<-EOT
            # #       F       # #
            ###     ^^^^^     ###
            ###     +++++     ###
          - ###     +++++     ###
          - ###     +++++     ###
            ### # # #+#+# # # ###
            #####################
          + #####################
          + #####################
            #########+++#########
            #########+++#########
            #########+++#########
        EOT
      ~ wall_height  = 4 -> 6
        # (9 unchanged attributes hidden)
    }
```

## The resource

```hcl
resource "world_castle" "riverhold" {
  name         = "riverhold"   # unique; changing it rebuilds the castle
  x            = 0             # west edge
  z            = 0             # north edge
  width        = 21            # 7 to 41
  depth        = 15            # 7 to 41
  wall_height  = 4             # 2 to 12
  tower_height = 9             # 0 for no corner towers, else above wall_height (max 24)
  keep_height  = 8             # 0 for no central keep (max 24)
  gate         = true          # opening in the south wall
  material     = "stone"       # stone, sandstone or obsidian
}
```

Computed at plan time: `block_count`, `top_view` (`#` wall, `T` tower, `K` keep,
`=` gate), `side_view` (seen from the south: `#` front wall, `+` further back,
`^` keep roof, `F` flag) and `change` (blocks added, removed and changing type).

Other behavior:

- Bad values fail at plan time with a message that names the limit.
- If a castle's file in `world/castles/` is deleted, the next plan creates it again.
  If the file is edited, the next plan rewrites it to match the config.
- `terraform import world_castle.x <name>` adopts an existing castle file.
- The provider setting `output_dir` (or the `TERRAWORLD_DIR` environment variable) picks the folder. Default: `./world`.

## Try it

The provider is not on the Terraform Registry, so point Terraform at a local build:

```
go build -o "$HOME/terraworld-bin/terraform-provider-terraworld" .
cat > "$HOME/terraworld.tfrc" <<RC
provider_installation {
  dev_overrides { "lukascs/terraworld" = "$HOME/terraworld-bin" }
  direct {}
}
RC
export TF_CLI_CONFIG_FILE="$HOME/terraworld.tfrc"
cd examples/basic
terraform plan
terraform apply
terraform plan -var riverhold_wall=6
```

Then open `examples/basic/world/world.html` in a browser. It has buttons to turn
the view and zoom, and can open any `world.json`. The `site/` folder holds the
same page with the example world, for hosting as a static demo.

## What was tested, and how

`scripts/check.sh` runs all of it (set `TERRAFORM=` to the CLI's path). On 2026-12-11 in the image of
`tools/Dockerfile.check` (Go 1.25, Terraform 1.14.9, Node 24) on a Windows laptop: 23 of 23 checks passed.

| Part | How | Result |
|---|---|---|
| Voxel rules (`internal/world`) | 9 Go unit tests: limits, gate hole, tower and wall heights, one flag, mirror symmetry, move, diff counts, top and side views, file round trip, 12 parallel saves and deletes | pass |
| Provider (`internal/provider`) | 3 acceptance tests through `terraform-plugin-testing`, which runs the real Terraform CLI: create, empty second plan, in-place update with an exact block diff, rename replaces, 5 bad-value cases plus a bad name, deleted file, edited file, import | pass |
| The example with the Terraform CLI | plan (3 to add, counts and top view in the plan), apply, empty plan, a change plan (2 to change, +96 blocks, 294 blocks change type, side view diff), deleted file rebuilt, destroy empties `world.json` | pass |
| Viewer page | `tools/viewer_test.mjs` runs the page's script in Node with a stub canvas: it draws 3 faces for each of the 1,314 blocks, and each button redraws them all. Checked for the page apply writes and for `site/` | pass |
| In a real browser | `tools/see_it_run.py` opens `site/` in Chrome: 3 castles and 1,314 blocks loaded, the canvas drawn, Turn right redraws it differently, Zoom in still draws, no script errors | pass |

Tested with Terraform 1.5.7 (built from source, where it was first built) and Terraform 1.14.9 (here), with
Go 1.25. OpenTofu uses the same plugin protocol (version 6) but was not run.

## See it run

`python tools/see_it_run.py` (needs Docker, Playwright and Chrome) builds the check image, runs
`scripts/check.sh` in it and opens the viewer in Chrome. On 2026-12-11: 11 of 11. It runs on every push in
GitHub Actions, which then publishes `site/`.
`python tools/see_it_run.py https://lukascs.github.io/terraworld/` checks the published viewer.

![The viewer in Chrome](docs/viewer.png)

The check found two real bugs that are fixed: the site page failed to parse its
empty data placeholder, and parallel deletes could leave a castle in
`world.json` (the store now locks around writes).

## Files

- `main.go`: provider entry point.
- `internal/world/`: castle to blocks, top and side views, diff, files on disk, the viewer page.
- `internal/provider/`: the Terraform provider and resource, with acceptance tests.
- `examples/basic/main.tf`: three castles and two variables to play with.
- `tools/render/`: draws a `world.json` as a PNG.
- `tools/viewer_test.mjs`: the viewer test.
- `site/`: the viewer and the example `world.json` as a static page.
- `scripts/check.sh`: every check.

## License

MIT, see `LICENSE`.
