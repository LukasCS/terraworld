// Package world turns castle settings into voxel blocks and writes the world to disk.
package world

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Pos is one voxel position: X east, Y up, Z south.
type Pos struct{ X, Y, Z int }

// Castle holds the settings of one world_castle resource.
type Castle struct {
	Name        string
	X, Z        int
	Width       int
	Depth       int
	WallHeight  int
	TowerHeight int // 0 means no corner towers
	KeepHeight  int // 0 means no central keep
	Gate        bool
	Material    string
}

// Materials a castle can be built from.
var Materials = []string{"stone", "sandstone", "obsidian"}

// Limits checked by Validate.
const (
	MinSize, MaxSize    = 7, 41
	MaxWall, MaxTower   = 12, 24
	MaxKeep             = 24
	towerSize           = 3
	gateWidth, gateHigh = 3, 3
	crenelEvery         = 2
)

var nameRe = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

// Validate returns a list of problems with the settings (empty when fine).
func (c Castle) Validate() []string {
	var p []string
	if !nameRe.MatchString(c.Name) {
		p = append(p, "name must be 1 to 40 characters: lowercase letters, digits, - or _")
	}
	if c.Width < MinSize || c.Width > MaxSize {
		p = append(p, fmt.Sprintf("width must be between %d and %d", MinSize, MaxSize))
	}
	if c.Depth < MinSize || c.Depth > MaxSize {
		p = append(p, fmt.Sprintf("depth must be between %d and %d", MinSize, MaxSize))
	}
	if c.WallHeight < 2 || c.WallHeight > MaxWall {
		p = append(p, fmt.Sprintf("wall_height must be between 2 and %d", MaxWall))
	}
	if c.TowerHeight != 0 && (c.TowerHeight <= c.WallHeight || c.TowerHeight > MaxTower) {
		p = append(p, fmt.Sprintf("tower_height must be 0 (no towers) or above wall_height and at most %d", MaxTower))
	}
	if c.KeepHeight < 0 || c.KeepHeight > MaxKeep {
		p = append(p, fmt.Sprintf("keep_height must be between 0 and %d", MaxKeep))
	}
	ok := false
	for _, m := range Materials {
		if c.Material == m {
			ok = true
		}
	}
	if !ok {
		p = append(p, "material must be one of: "+strings.Join(Materials, ", "))
	}
	return p
}

// keepBox returns the keep's square in local coordinates (x0, z0, size), or size 0.
func (c Castle) keepBox() (int, int, int) {
	if c.KeepHeight == 0 {
		return 0, 0, 0
	}
	s := c.Width
	if c.Depth < s {
		s = c.Depth
	}
	s = s / 3
	if s < 3 {
		s = 3
	}
	if s%2 == 0 {
		s--
	}
	return (c.Width - s) / 2, (c.Depth - s) / 2, s
}

func (c Castle) inTower(lx, lz int) bool {
	if c.TowerHeight == 0 {
		return false
	}
	nearX := lx < towerSize || lx >= c.Width-towerSize
	nearZ := lz < towerSize || lz >= c.Depth-towerSize
	return nearX && nearZ
}

func (c Castle) inGate(lx, y, lz int) bool {
	if !c.Gate || lz != c.Depth-1 {
		return false
	}
	mid := c.Width / 2
	high := gateHigh
	if high > c.WallHeight-1 {
		high = c.WallHeight - 1
	}
	return lx >= mid-gateWidth/2 && lx <= mid+gateWidth/2 && y < high
}

// Blocks returns every voxel of the castle in world coordinates, with its block type.
// Types: the material, "roof" and "flag".
func (c Castle) Blocks() map[Pos]string {
	b := map[Pos]string{}
	put := func(lx, y, lz int, t string) { b[Pos{c.X + lx, y, c.Z + lz}] = t }
	for lx := 0; lx < c.Width; lx++ {
		for lz := 0; lz < c.Depth; lz++ {
			edge := lx == 0 || lz == 0 || lx == c.Width-1 || lz == c.Depth-1
			if c.inTower(lx, lz) {
				for y := 0; y < c.TowerHeight; y++ {
					put(lx, y, lz, c.Material)
				}
				// battlements on the tower's outer ring
				towerCorner := (lx == 0 || lx == c.Width-1 || lx == towerSize-1 || lx == c.Width-towerSize) &&
					(lz == 0 || lz == c.Depth-1 || lz == towerSize-1 || lz == c.Depth-towerSize)
				if towerCorner {
					put(lx, c.TowerHeight, lz, c.Material)
				}
				continue
			}
			if edge {
				for y := 0; y < c.WallHeight; y++ {
					if !c.inGate(lx, y, lz) {
						put(lx, y, lz, c.Material)
					}
				}
				if (lx+lz)%crenelEvery == 0 {
					put(lx, c.WallHeight, lz, c.Material)
				}
			}
		}
	}
	kx, kz, ks := c.keepBox()
	for lx := kx; lx < kx+ks; lx++ {
		for lz := kz; lz < kz+ks; lz++ {
			for y := 0; y < c.KeepHeight; y++ {
				put(lx, y, lz, c.Material)
			}
			put(lx, c.KeepHeight, lz, "roof")
		}
	}
	switch {
	case ks > 0:
		put(kx+ks/2, c.KeepHeight+1, kz+ks/2, "flag")
	case c.TowerHeight > 0:
		put(1, c.TowerHeight+1, 1, "flag")
	}
	return b
}

// TopView draws the castle from above, one character per column:
// # wall, T tower, K keep, = gate, . courtyard.
func (c Castle) TopView() string {
	kx, kz, ks := c.keepBox()
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s (%s) at x=%d z=%d\n", c.Name, c.Material, c.X, c.Z)
	for lz := 0; lz < c.Depth; lz++ {
		for lx := 0; lx < c.Width; lx++ {
			edge := lx == 0 || lz == 0 || lx == c.Width-1 || lz == c.Depth-1
			ch := byte('.')
			switch {
			case c.inTower(lx, lz):
				ch = 'T'
			case edge && c.inGate(lx, 0, lz):
				ch = '='
			case edge:
				ch = '#'
			case ks > 0 && lx >= kx && lx < kx+ks && lz >= kz && lz < kz+ks:
				ch = 'K'
			}
			sb.WriteByte(ch)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// Diff compares two block sets and says how many blocks are added, removed and changed.
func Diff(before, after map[Pos]string) (added, removed, changed int) {
	for p, t := range after {
		old, ok := before[p]
		switch {
		case !ok:
			added++
		case old != t:
			changed++
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			removed++
		}
	}
	return
}

// Summary writes Diff's result as one line.
func Summary(before, after map[Pos]string) string {
	a, r, ch := Diff(before, after)
	if before == nil {
		return fmt.Sprintf("new castle: +%d blocks", a)
	}
	if a == 0 && r == 0 && ch == 0 {
		return "no block changes"
	}
	return fmt.Sprintf("+%d blocks, -%d blocks, %d blocks change type", a, r, ch)
}

// Sorted returns the positions in drawing order (back to front, bottom to top).
func Sorted(b map[Pos]string) []Pos {
	out := make([]Pos, 0, len(b))
	for p := range b {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, c := out[i], out[j]
		if a.X+a.Z != c.X+c.Z {
			return a.X+a.Z < c.X+c.Z
		}
		if a.Y != c.Y {
			return a.Y < c.Y
		}
		return a.X < c.X
	})
	return out
}

// SideView draws the castle as seen from the south, top row first:
// # block in the front (south) wall, + block further back, ^ keep roof, F flag, space for air.
func (c Castle) SideView() string {
	b := c.Blocks()
	top := 0
	for p := range b {
		if p.Y > top {
			top = p.Y
		}
	}
	var sb strings.Builder
	for y := top; y >= 0; y-- {
		line := make([]byte, c.Width)
		for lx := 0; lx < c.Width; lx++ {
			line[lx] = ' '
			for lz := c.Depth - 1; lz >= 0; lz-- { // nearest block to the viewer wins
				if t, ok := b[Pos{c.X + lx, y, c.Z + lz}]; ok {
					switch t {
					case "roof":
						line[lx] = '^'
					case "flag":
						line[lx] = 'F'
					default:
						line[lx] = '+'
						if lz == c.Depth-1 {
							line[lx] = '#'
						}
					}
					break
				}
			}
		}
		sb.WriteString(strings.TrimRight(string(line), " "))
		sb.WriteByte('\n')
	}
	return sb.String()
}
