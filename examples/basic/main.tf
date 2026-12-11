terraform {
  required_providers {
    world = {
      source = "lukascs/terraworld"
    }
  }
}

provider "world" {
  output_dir = "${path.module}/world"
}

variable "riverhold_wall" {
  description = "Wall height of Riverhold. Try 4, then 6, and run terraform plan."
  type        = number
  default     = 4
}

variable "dune_material" {
  description = "Material of Dune Fort: stone, sandstone or obsidian."
  type        = string
  default     = "sandstone"
}

resource "world_castle" "riverhold" {
  name         = "riverhold"
  x            = 0
  z            = 0
  width        = 21
  depth        = 15
  wall_height  = var.riverhold_wall
  tower_height = 9
  keep_height  = 8
}

resource "world_castle" "dune_fort" {
  name         = "dune-fort"
  x            = 26
  z            = 4
  width        = 11
  depth        = 11
  wall_height  = 3
  tower_height = 6
  material     = var.dune_material
}

resource "world_castle" "night_spire" {
  name         = "night-spire"
  x            = 6
  z            = 20
  width        = 9
  depth        = 9
  wall_height  = 3
  tower_height = 0
  keep_height  = 14
  gate         = false
  material     = "obsidian"
}

output "riverhold_top_view" {
  value = world_castle.riverhold.top_view
}

output "blocks" {
  value = {
    riverhold   = world_castle.riverhold.block_count
    dune_fort   = world_castle.dune_fort.block_count
    night_spire = world_castle.night_spire.block_count
  }
}
