#!/usr/bin/env bash
# Runs every check for TerraWorld. Needs Go, Node and a Terraform CLI.
#   TERRAFORM=/path/to/terraform scripts/check.sh
set -euo pipefail
cd "$(dirname "$0")/.."
TF="${TERRAFORM:-terraform}"
export CHECKPOINT_DISABLE=1 TF_IN_AUTOMATION=1
pass=0; fail=0
ok()   { pass=$((pass+1)); echo "ok   $1"; }
bad()  { fail=$((fail+1)); echo "FAIL $1"; }
expect() { if grep -qE "$2" <<<"$3"; then ok "$1"; else bad "$1"; echo "$3" | tail -20; fi; }

echo "== Terraform: $("$TF" version | head -1)"

echo "== format and vet"
if [ -z "$(gofmt -l .)" ]; then ok "gofmt"; else bad "gofmt: $(gofmt -l .)"; fi
if go vet ./... ; then ok "go vet"; else bad "go vet"; fi

echo "== unit tests and acceptance tests (real terraform plan/apply through the test harness)"
if TF_ACC=1 TF_ACC_TERRAFORM_PATH="$(command -v "$TF")" go test ./... -count=1; then ok "go test"; else bad "go test"; fi

echo "== the example, run with the terraform CLI"
work="$(mktemp -d)"; trap 'rm -rf "$work"' EXIT
go build -o "$work/bin/terraform-provider-terraworld" .
cat > "$work/tfrc" <<RC
provider_installation {
  dev_overrides {
    "lukascs/terraworld" = "$work/bin"
  }
  direct {}
}
RC
export TF_CLI_CONFIG_FILE="$work/tfrc"
cp examples/basic/main.tf "$work/"
cd "$work"
out=$("$TF" plan -no-color 2>&1);                         expect "plan creates 3 castles" "Plan: 3 to add, 0 to change, 0 to destroy" "$out"
expect "plan already knows the block count" "block_count  = 771" "$out"
expect "plan shows the top view" "TTT###############TTT" "$out"
out=$("$TF" apply -auto-approve -no-color 2>&1);           expect "apply builds them" "Apply complete! Resources: 3 added" "$out"
n=$(node -e 'console.log(JSON.parse(require("fs").readFileSync("world/world.json")).castles.length)')
[ "$n" = 3 ] && ok "world.json has 3 castles" || bad "world.json has $n castles"
[ -s world/world.html ] && ok "world.html written" || bad "world.html missing"
out=$("$TF" plan -no-color 2>&1);                          expect "second plan has nothing to do" "No changes" "$out"
out=$("$TF" plan -no-color -var riverhold_wall=6 -var dune_material=obsidian 2>&1)
expect "changing two castles updates them in place" "Plan: 0 to add, 2 to change, 0 to destroy" "$out"
expect "plan shows the blocks the higher wall adds" '"\+96 blocks, -0 blocks, 0 blocks change type"' "$out"
expect "plan shows the side view line diff" '^ +\+ #####################$' "$out"
expect "plan shows the material swap" "294 blocks change type" "$out"
rm world/castles/night-spire.json
out=$("$TF" plan -no-color 2>&1);                          expect "a deleted castle file is rebuilt" "world_castle.night_spire will be created" "$out"
out=$("$TF" apply -auto-approve -no-color 2>&1);           expect "apply puts it back" "Resources: 1 added, 0 changed" "$out"
out=$("$TF" destroy -auto-approve -no-color 2>&1);         expect "destroy removes everything" "Destroy complete! Resources: 3 destroyed" "$out"
n=$(node -e 'console.log(JSON.parse(require("fs").readFileSync("world/world.json")).castles.length)')
[ "$n" = 0 ] && ok "world.json is empty after destroy" || bad "world.json has $n castles after destroy"
cd - >/dev/null

echo "== the viewer page"
"$TF" -chdir="$work" apply -auto-approve -no-color >/dev/null 2>&1 && ok "apply again for the viewer test" || bad "apply again"
if node tools/viewer_test.mjs "$work/world/world.html"; then ok "world.html draws every block"; else bad "world.html"; fi
if node tools/viewer_test.mjs site/index.html site/world.json; then ok "site page draws every block"; else bad "site page"; fi
if cmp -s site/index.html internal/world/viewer.html; then ok "site page is the same page apply writes"; else bad "site/index.html differs from viewer.html"; fi
if go run ./tools/render "$work/world/world.json" "$work/w.png" >/dev/null; then ok "PNG renderer"; else bad "PNG renderer"; fi

echo; echo "$pass passed, $fail failed"
[ "$fail" = 0 ]
