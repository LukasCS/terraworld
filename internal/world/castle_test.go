package world

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func base() Castle {
	return Castle{Name: "keep", X: 0, Z: 0, Width: 15, Depth: 11, WallHeight: 4, TowerHeight: 7,
		KeepHeight: 6, Gate: true, Material: "stone"}
}

func TestValidate(t *testing.T) {
	if p := base().Validate(); len(p) != 0 {
		t.Fatalf("base castle should be valid: %v", p)
	}
	bad := []func(*Castle){
		func(c *Castle) { c.Name = "Bad Name" },
		func(c *Castle) { c.Width = 6 },
		func(c *Castle) { c.Depth = 42 },
		func(c *Castle) { c.WallHeight = 1 },
		func(c *Castle) { c.TowerHeight = 4 },
		func(c *Castle) { c.KeepHeight = -1 },
		func(c *Castle) { c.Material = "cheese" },
	}
	for i, f := range bad {
		c := base()
		f(&c)
		if len(c.Validate()) == 0 {
			t.Errorf("case %d should be invalid", i)
		}
	}
}

func TestBlocksShape(t *testing.T) {
	c := base()
	b := c.Blocks()
	// every block inside the footprint and above ground
	for p := range b {
		if p.X < 0 || p.X >= c.Width || p.Z < 0 || p.Z >= c.Depth || p.Y < 0 {
			t.Fatalf("block outside the castle: %+v", p)
		}
	}
	// the gate leaves a hole at ground level in the middle of the south wall
	if _, ok := b[Pos{c.Width / 2, 0, c.Depth - 1}]; ok {
		t.Error("gate should leave the middle of the south wall open at ground level")
	}
	if _, ok := b[Pos{c.Width / 2, 0, 0}]; !ok {
		t.Error("north wall should be solid at ground level")
	}
	// towers reach tower_height, walls do not
	if _, ok := b[Pos{0, c.TowerHeight - 1, 0}]; !ok {
		t.Error("corner tower should reach tower_height")
	}
	if _, ok := b[Pos{c.Width / 2, c.WallHeight + 1, 0}]; ok {
		t.Error("wall should stop at wall_height plus battlements")
	}
	// exactly one flag
	flags := 0
	for _, ty := range b {
		if ty == "flag" {
			flags++
		}
	}
	if flags != 1 {
		t.Errorf("want 1 flag, got %d", flags)
	}
}

func TestMirrorSymmetry(t *testing.T) {
	c := base()
	c.Gate, c.KeepHeight = false, 0
	c.TowerHeight = 7
	b := c.Blocks()
	for p, ty := range b {
		if ty == "flag" {
			continue
		}
		m := Pos{c.Width - 1 - p.X, p.Y, p.Z}
		if _, ok := b[m]; !ok {
			t.Fatalf("castle without gate should be mirror symmetric; %+v has no mirror", p)
		}
	}
}

func TestMoveKeepsShape(t *testing.T) {
	a := base()
	b := base()
	b.X, b.Z = 100, -40
	if len(a.Blocks()) != len(b.Blocks()) {
		t.Fatal("moving a castle should not change its block count")
	}
	ad, rm, ch := Diff(a.Blocks(), b.Blocks())
	if ad != len(b.Blocks()) || rm != len(a.Blocks()) || ch != 0 {
		t.Fatalf("moved castle should replace every block, got +%d -%d ~%d", ad, rm, ch)
	}
}

func TestDiffAndSummary(t *testing.T) {
	a := base()
	b := base()
	b.WallHeight = 5
	if s := Summary(a.Blocks(), a.Blocks()); s != "no block changes" {
		t.Errorf("same castle: %q", s)
	}
	if s := Summary(nil, a.Blocks()); !strings.HasPrefix(s, "new castle: +") {
		t.Errorf("new castle: %q", s)
	}
	ad, rm, _ := Diff(a.Blocks(), b.Blocks())
	if ad == 0 || rm != 0 {
		t.Errorf("raising the wall should only add blocks, got +%d -%d", ad, rm)
	}
	ad, rm, _ = Diff(b.Blocks(), a.Blocks())
	if ad != 0 || rm == 0 {
		t.Errorf("lowering the wall should only remove blocks, got +%d -%d", ad, rm)
	}
	c := base()
	c.Material = "obsidian"
	_, _, ch := Diff(a.Blocks(), c.Blocks())
	if ch == 0 {
		t.Error("changing material should change block types")
	}
}

func TestTopView(t *testing.T) {
	v := base().TopView()
	lines := strings.Split(strings.TrimRight(v, "\n"), "\n")
	if len(lines) != 1+11 {
		t.Fatalf("want a header and 11 rows, got %d lines", len(lines))
	}
	if lines[1] != "TTT#########TTT" {
		t.Errorf("north row: %q", lines[1])
	}
	if !strings.Contains(lines[11], "===") {
		t.Errorf("south row should show the gate: %q", lines[11])
	}
	if !strings.Contains(v, "K") {
		t.Error("top view should show the keep")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := &Store{Dir: dir}
	c := base()
	if err := s.Save(c); err != nil {
		t.Fatal(err)
	}
	got, blocks, found, err := s.Load("keep")
	if err != nil || !found {
		t.Fatalf("load: found=%v err=%v", found, err)
	}
	if got != c {
		t.Errorf("settings changed on the way through the file: %+v", got)
	}
	a, r, ch := Diff(c.Blocks(), blocks)
	if a+r+ch != 0 {
		t.Errorf("blocks changed on the way through the file: +%d -%d ~%d", a, r, ch)
	}
	w, err := ReadWorld(filepath.Join(dir, "world.json"))
	if err != nil || len(w.Castles) != 1 || len(w.Castles[0].Blocks) != len(c.Blocks()) {
		t.Fatalf("world.json: %v %+v", err, w)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "world.html"))
	if strings.Contains(string(page), "/*WORLD_JSON*/") || !strings.Contains(string(page), `"name":"keep"`) {
		t.Error("world.html should have the world data in it")
	}
	if err := s.Delete("keep"); err != nil {
		t.Fatal(err)
	}
	if _, _, found, _ := s.Load("keep"); found {
		t.Error("castle file should be gone after Delete")
	}
	w, _ = ReadWorld(filepath.Join(dir, "world.json"))
	if len(w.Castles) != 0 {
		t.Error("world.json should be empty after Delete")
	}
}

func TestStoreParallel(t *testing.T) {
	// Terraform runs creates and deletes at the same time; world.json must end up complete.
	dir := t.TempDir()
	s := &Store{Dir: dir}
	const n = 12
	done := make(chan error, n)
	for i := 0; i < n; i++ {
		go func(i int) {
			c := base()
			c.Name = fmt.Sprintf("c%d", i)
			c.X = i * 20
			done <- s.Save(c)
		}(i)
	}
	for i := 0; i < n; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	w, _ := ReadWorld(filepath.Join(dir, "world.json"))
	if len(w.Castles) != n {
		t.Fatalf("world.json has %d castles after %d parallel saves", len(w.Castles), n)
	}
	for i := 0; i < n; i++ {
		go func(i int) { done <- s.Delete(fmt.Sprintf("c%d", i)) }(i)
	}
	for i := 0; i < n; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	w, _ = ReadWorld(filepath.Join(dir, "world.json"))
	if len(w.Castles) != 0 {
		t.Fatalf("world.json has %d castles after %d parallel deletes", len(w.Castles), n)
	}
}

func TestSideView(t *testing.T) {
	c := base()
	lines := strings.Split(strings.TrimRight(c.SideView(), "\n"), "\n")
	// keep roof at 6, flag at 7, so 8 rows (y = 7 down to 0)
	if len(lines) != c.KeepHeight+2 {
		t.Fatalf("want %d rows, got %d:\n%s", c.KeepHeight+2, len(lines), c.SideView())
	}
	if !strings.Contains(lines[0], "F") {
		t.Errorf("top row should hold the flag: %q", lines[0])
	}
	bottom := lines[len(lines)-1]
	if bottom[c.Width/2] != '+' || bottom[0] != '#' {
		t.Errorf("gate should show the blocks behind it (+) at ground level: %q", bottom)
	}
	taller := base()
	taller.WallHeight = 5
	if c.SideView() == taller.SideView() {
		t.Error("raising the wall should change the side view")
	}
}
