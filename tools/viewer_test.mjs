// Runs the viewer page's script under a small DOM and canvas stub and checks what it draws.
//   node tools/viewer_test.mjs <page.html> [world.json]
// With world.json, the page is tested the way the site loads it (fetch); without, the
// page must carry its own embedded data (world.html written by terraform apply).
import { readFileSync } from "node:fs";

const [page, worldPath] = process.argv.slice(2);
const html = readFileSync(page, "utf8");
const script = html.match(/<script>\n([\s\S]*?)<\/script>/)[1];
const embedded = html.match(/<script id="world" type="application\/json">([\s\S]*?)<\/script>/)[1];

let fills = 0, failures = 0;
const ctx = new Proxy({}, {
  get(_, k) {
    if (k === "fill") return () => { fills++; };
    return () => {};
  },
  set() { return true; },
});
const els = {};
const el = (id) => els[id] ??= {
  id, textContent: id === "world" ? embedded : "", onclick: null, onchange: null,
  clientWidth: 1200, clientHeight: 800, width: 0, height: 0, getContext: () => ctx,
};
globalThis.document = { getElementById: el };
globalThis.window = { devicePixelRatio: 1, addEventListener() {} };
globalThis.fetch = async (url) => {
  if (!worldPath) throw new Error("no fetch expected");
  return { json: async () => JSON.parse(readFileSync(worldPath, "utf8")) };
};
new Function(script)();
await new Promise((r) => setTimeout(r, 20));

const w = window.__terraworld.world;
const blocks = w.castles.reduce((n, c) => n + c.blocks.length, 0);
function check(ok, what) { if (!ok) { failures++; console.log("FAIL:", what); } }
check(blocks > 0, "the page has blocks to draw");
check(fills === blocks * 3, `three faces per block: ${fills} fills for ${blocks} blocks`);
check(/blocks/.test(el("info").textContent), "the info line lists the castles");
for (const id of ["rotL", "rotR", "zin", "zout"]) {
  const before = fills;
  el(id).onclick();
  check(fills - before === blocks * 3, `${id} redraws every block`);
}
console.log(`${page}: ${blocks} blocks drawn, ${failures} failures`);
process.exit(failures ? 1 : 0);
