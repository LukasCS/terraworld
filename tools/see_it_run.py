"""Checks everything a visitor is told, against the real thing.

    python tools/see_it_run.py                                          scripts/check.sh in a Docker image with Go,
                                                                        Terraform and Node (tools/Dockerfile.check),
                                                                        then the world viewer in Chrome
    python tools/see_it_run.py https://lukascs.github.io/terraworld/    only the published viewer

Needs Docker, Playwright and an installed Chrome. Exit code 1 when a check fails.
"""
import functools
import http.server
import pathlib
import re
import subprocess
import sys
import threading

from playwright.sync_api import sync_playwright

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.stdout.reconfigure(encoding="utf-8", errors="replace")
results = []


def check(name, good, detail=""):
    results.append(bool(good))
    print(("ok   " if good else "FAIL ") + name, detail, flush=True)


def checks_in_docker():
    built = subprocess.run(["docker", "build", "-q", "-f", str(ROOT / "tools" / "Dockerfile.check"), "-t", "terraworld-check",
                            str(ROOT / "tools")], capture_output=True, timeout=900)
    check("the check image builds (Go 1.25, Terraform 1.14, Node 24)", built.returncode == 0, built.stderr.decode(errors="replace")[-300:])
    ran = subprocess.run(["docker", "run", "--rm", "-v", f"{ROOT}:/src:ro", "-w", "/src", "terraworld-check", "bash", "scripts/check.sh"],
                         capture_output=True, timeout=900)
    said = ran.stdout.decode("utf-8", "replace")
    total = re.search(r"(\d+) passed, (\d+) failed", said)
    version = re.search(r"== Terraform: (.+)", said)
    check("scripts/check.sh: gofmt, go vet, acceptance tests, plan/apply/destroy with the real terraform CLI, the viewer",
          ran.returncode == 0 and total is not None and total.group(2) == "0", f"{total.group(0) if total else '?'}, {version.group(1) if version else ''}")
    if ran.returncode:
        print("\n".join(line for line in said.splitlines() if line.startswith("FAIL")), ran.stderr.decode("utf-8", "replace")[-1500:])
    for claim in ("plan shows the blocks the higher wall adds", "plan shows the side view line diff", "a deleted castle file is rebuilt"):
        check("as the README says: " + claim, f"ok   {claim}" in said)


class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


def page_checks(p, url):
    browser = p.chromium.launch(channel="chrome", headless=True)
    page = browser.new_page(viewport={"width": 1200, "height": 900})
    problems = []
    page.on("pageerror", lambda e: problems.append(str(e)))
    page.goto(url)
    page.wait_for_function("window.__terraworld && window.__terraworld.world")
    blocks = page.evaluate("window.__terraworld.world.castles.reduce((n, c) => n + c.blocks.length, 0)")
    castles = page.evaluate("window.__terraworld.world.castles.length")
    check("the page loads the example world: 3 castles, 1,314 blocks", castles == 3 and blocks == 1314, f"{castles} castles, {blocks} blocks")
    check("the info line names the castles", "blocks" in page.locator("#info").text_content(), page.locator("#info").text_content()[:90])
    page.wait_for_timeout(300)
    painted = lambda: page.evaluate("""() => { const c = document.getElementById('c'); const d = c.getContext('2d')
        .getImageData(0, 0, c.width, c.height).data; let n = 0; for (let i = 3; i < d.length; i += 4) if (d[i]) n++; return n; }""")
    before = painted()
    check("the canvas is drawn", before > 10000, f"{before} painted pixels")
    snapshot = page.evaluate("document.getElementById('c').toDataURL()")
    page.locator("#rotR").click()
    page.wait_for_timeout(300)
    check("turning the view redraws it differently", page.evaluate("document.getElementById('c').toDataURL()") != snapshot)
    page.locator("#zin").click()
    page.wait_for_timeout(300)
    check("zooming in still draws the world", painted() > 10000)
    if not url.startswith("https"):
        page.screenshot(path=ROOT / "docs" / "viewer.png")
    check("no script errors", not problems, "; ".join(problems))
    browser.close()


def main():
    url = sys.argv[1] if len(sys.argv) > 1 else None
    static = None
    try:
        with sync_playwright() as p:
            if not url:
                checks_in_docker()
                static = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(Quiet, directory=str(ROOT / "site")))
                threading.Thread(target=static.serve_forever, daemon=True).start()
            page_checks(p, url or f"http://127.0.0.1:{static.server_address[1]}/")
    finally:
        if static:
            static.shutdown()
    print(sum(results), "of", len(results))
    return 0 if all(results) else 1


if __name__ == "__main__":
    sys.exit(main())
