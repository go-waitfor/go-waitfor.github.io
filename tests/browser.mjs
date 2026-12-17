import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { cp, mkdir, mkdtemp, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { extname, join, resolve, sep } from "node:path";
import { chromium } from "playwright";

const screenshots = "artifacts/screenshots";
const types = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css",
  ".js": "text/javascript",
  ".svg": "image/svg+xml",
  ".json": "application/json",
  ".txt": "text/plain",
};

// Serve only the built files on an ephemeral loopback port. Clipboard tests
// need a secure context, which Chromium provides for loopback addresses.
async function serve(root, check) {
  const server = createServer(async (req, res) => {
    try {
      const url = new URL(req.url, "http://localhost");
      const file = resolve(
        root,
        "." + decodeURIComponent(url.pathname),
        url.pathname.endsWith("/") ? "index.html" : "",
      );
      if (!file.startsWith(resolve(root) + sep)) throw new Error("outside root");
      const data = await readFile(file);
      res.writeHead(200, { "Content-Type": types[extname(file)] ?? "application/octet-stream" });
      res.end(data);
    } catch {
      res.writeHead(404).end();
    }
  });
  await new Promise((ok, fail) => server.on("error", fail).listen(0, "127.0.0.1", ok));
  const baseURL = "http://127.0.0.1:" + server.address().port;
  const context = await browser.newContext({
    baseURL,
    colorScheme: "light",
    reducedMotion: "reduce",
    permissions: ["clipboard-read", "clipboard-write"],
  });
  const errors = [];
  try {
    const page = await context.newPage();
    page.setDefaultTimeout(7000);
    page.on("pageerror", (e) => errors.push(e.message));
    page.on("console", (msg) => {
      if (msg.type() === "error") errors.push(msg.text());
    });
    page.on("response", (r) => {
      if (!r.ok()) errors.push(r.status() + " " + r.url());
    });
    await page.route("**/*", (route) => {
      if (new URL(route.request().url()).origin === baseURL) return route.continue();
      errors.push("external request: " + route.request().url());
      return route.abort();
    });
    await check(page);
    assert.deepEqual(errors, []);
  } finally {
    await context.close();
    server.close();
  }
}

async function navigate(page, path) {
  await page.goto(path);
  assert.equal(new URL(page.url()).pathname, path);
  await page.locator("main h1").waitFor();
}

async function search(page, query, target) {
  await page.keyboard.press("Control+k");
  const input = page.getByRole("combobox");
  await input.waitFor();
  await page.waitForFunction(() => document.activeElement?.getAttribute("role") === "combobox");
  await page.keyboard.type(query);
  const options = page.getByRole("option");
  await options.first().waitFor();
  await page.waitForFunction(
    (path) =>
      Array.from(document.querySelectorAll('a[role="option"]')).some((a) => a.pathname + a.hash === path),
    target,
  );
  const urls = await options.evaluateAll((items) => items.map((a) => a.pathname + a.hash));
  assert(urls.includes(target), query + " results: " + urls.join(", "));
  // Exercise selection even when the first row is already our destination.
  const active = page.locator("a[role=option][aria-selected=true]");
  assert.equal(await options.first().getAttribute("aria-selected"), "true");
  await page.keyboard.press("ArrowDown");
  if (urls.length > 1) {
    assert.equal(await options.nth(1).getAttribute("aria-selected"), "true");
  }
  await page.keyboard.press("ArrowUp");
  for (let i = 0; i < urls.indexOf(target); i++) await page.keyboard.press("ArrowDown");
  assert.equal(await active.evaluate((a) => a.pathname + a.hash), target);
  await page.keyboard.press("Enter");
  await page.waitForURL((url) => url.pathname + url.hash === target);
  await page.getByRole("dialog").waitFor({ state: "hidden" });
  await page.locator("main h1").waitFor();
  console.log("Keyboard search", query, "→", target);
}

async function copyExample(page, tab, language) {
  const panel = page.getByRole("tabpanel");
  assert.equal(await page.getByRole("tab", { selected: true }).innerText(), tab);
  const code = await panel.locator("pre code[data-lang=" + language + "]").textContent();
  await panel.getByRole("button", { name: "Copy code" }).click();
  await panel.locator(".copied").waitFor();
  const clipboard = await page.evaluate(() => navigator.clipboard.readText());
  assert.equal(clipboard.trimEnd(), code.trimEnd(), "clipboard differs from the active " + tab + " example");
}

async function journey(page) {
  await page.setViewportSize({ width: 1440, height: 960 });
  await navigate(page, "/");
  await copyExample(page, "CLI", "sh");
  const trigger = page.getByRole("button", { name: /^Search docs/ });
  assert.equal(await trigger.getAttribute("aria-keyshortcuts"), "Control+k Meta+k");
  await page.getByRole("tab", { name: "CLI" }).focus();
  await page.keyboard.press("ArrowRight");
  await copyExample(page, "Go", "go");
  await page.getByRole("tab", { name: "CLI" }).click();
  await page.locator('main a[href="/installation/"]').first().click();
  await page.waitForURL("**/installation/");
  await page.locator('main a[href="/quick-start/"]').first().click();
  await page.waitForURL("**/quick-start/");
  await page.locator('main a[href="/go-library/#run-a-check"]').click();
  await page.waitForURL("**/go-library/#run-a-check");
  await page.locator("main #run-a-check").waitFor({ state: "attached" });
  await search(page, "--max-interval", "/cli-reference/#options");
  await search(page, "PostgreSQL", "/integrations/postgresql/");

  await navigate(page, "/integrations/");
  await page.locator('.hextra-toc a[href="#filesystem"]').click();
  await page.waitForURL("**/integrations/#filesystem");
  const heading = page.locator("main h2").filter({ hasText: "Filesystem" });
  await page.waitForFunction(() => {
    const top = document.getElementById("filesystem").parentElement.getBoundingClientRect().top;
    return top >= document.querySelector(".hextra-nav-container").offsetHeight && top < innerHeight;
  });
  assert.equal(await heading.locator("a").getAttribute("href"), "#filesystem");

  await page.setViewportSize({ width: 390, height: 844 });
  await trigger.click();
  await page.getByRole("combobox").waitFor();
  await page.keyboard.press("Escape");
  await page.getByRole("dialog").waitFor({ state: "hidden" });
  const menu = page.getByRole("button", { name: "Menu", exact: true });
  const sidebar = page.locator("aside.hextra-sidebar-container");
  await sidebar.waitFor({ state: "hidden" });
  await menu.focus();
  await page.keyboard.press("Enter");
  await sidebar.waitFor({ state: "visible" });
  assert.equal(await menu.getAttribute("aria-expanded"), "true");
  assert(await sidebar.evaluate((el) => el.contains(document.activeElement)));
  await page.keyboard.press("Escape");
  assert.equal(await menu.getAttribute("aria-expanded"), "false");
  assert(await menu.evaluate((el) => document.activeElement === el));
  await sidebar.waitFor({ state: "hidden" });
  await menu.click();
  await page.locator('aside a[href="/quick-start/"]:visible').click();
  await page.waitForURL("**/quick-start/");
  assert.equal(await menu.getAttribute("aria-expanded"), "false");
  await navigate(page, "/installation/");
  const table = page.getByRole("table").first();
  await table.focus();
  assert(await table.evaluate((el) => document.activeElement === el));
  if (await table.evaluate((el) => el.scrollWidth > el.clientWidth)) {
    await page.keyboard.press("ArrowRight");
    await page.waitForFunction(() => document.querySelector("main table").scrollLeft > 0);
  }
  await page.getByRole("button", { name: "Change theme" }).click();
  await page.getByRole("menuitemradio", { name: "Dark" }).click();
  await navigate(page, "/");
  await page.locator("html.dark").waitFor();
  await copyExample(page, "CLI", "sh");
  await page.getByRole("tab", { name: "Go" }).click();
  await copyExample(page, "Go", "go");
  await navigate(page, "/integrations/");
  const block = page.locator(".hextra-code-block").first();
  await block.getByRole("button", { name: "Copy code" }).click();
  await block.locator(".copied").waitFor();
  const copied = await page.evaluate(() => navigator.clipboard.readText());
  assert.equal(copied.trimEnd(), (await block.locator("code").textContent()).trimEnd());
  console.log("Passed reader journey, section links, mobile navigation, saved theme, tabs and clipboard");
}

async function inspectLayout(page) {
  const index = (await readdir("public")).find((f) => f.includes(".search-data."));
  const pages = Object.keys(JSON.parse(await readFile(join("public", index), "utf8")));
  const sizes = { desktop: [1440, 960], phone: [390, 844], narrow: [320, 640], tablet: [768, 1024] };
  await mkdir(screenshots, { recursive: true });
  for (const [size, [width, height]] of Object.entries(sizes)) {
    await page.setViewportSize({ width, height });
    for (const mode of ["light", "dark"]) {
      await page.emulateMedia({ colorScheme: mode });
      for (const path of pages) {
        await navigate(page, path);
        await page.locator("html." + mode).waitFor();
        const problems = await page.evaluate(() => {
          const issues = [];
          if (document.documentElement.scrollWidth > innerWidth) issues.push("page overflow");
          for (const block of document.querySelectorAll(".hextra-code-block")) {
            const pre = block.querySelector("pre").getBoundingClientRect();
            if (!pre.height) continue;
            const button = block.querySelector("button")?.getBoundingClientRect();
            if (!button?.height || button.bottom > pre.top + 1)
              issues.push("copy control missing or over code");
          }
          return issues;
        });
        assert.deepEqual(problems, [], path + " at " + width + "px, " + mode + " " + problems);
        if (["desktop", "phone"].includes(size) && ["/", "/integrations/"].includes(path)) {
          const name = path === "/" ? "introduction" : "integrations";
          await page.screenshot({
            path: join(screenshots, name + "-" + size + "-" + mode + ".png"),
            animations: "disabled",
          });
        }
      }
    }
  }
  console.log(
    "Checked",
    pages.length,
    "pages at",
    Object.values(sizes).map(([w]) => w),
    "in light and dark modes and saved 8 captures",
  );
}

async function testAuthoring() {
  // Exercise an actual content build in isolation. Never modify the candidate artifact.
  const temp = await mkdtemp(join(tmpdir(), "waitfor-author-"));
  const content = join(temp, "content");
  const dest = join(temp, "public");
  try {
    await cp("content", content, { recursive: true });
    await writeFile(
      join(content, "integrations/lantern.md"),
      `---
title: Lantern
schemes: [lantern]
module: example.com/lantern
ready: The lamp is lit
cli: true
weight: 99
---

Wait for a green lamp.
`,
    );
    execFileSync("hugo", [
      "--contentDir",
      content,
      "--destination",
      dest,
      "--panicOnWarning",
      "--printPathWarnings",
    ]);
    await serve(dest, async (page) => {
      await navigate(page, "/");
      const link = "/integrations/lantern/";
      await page.locator('main table a[href="/integrations/#lantern"]').click();
      await page.waitForURL("**/integrations/#lantern");
      await page.locator("main #lantern").waitFor({ state: "attached" });
      await page.locator('aside a[href="' + link + '"]:visible').click();
      await page.waitForURL("**/integrations/lantern/");
      assert.match(await page.locator("main").innerText(), /green lamp/);
      await navigate(page, "/");
      await search(page, "Lantern", link);
    });
  } finally {
    await rm(temp, { recursive: true, force: true });
  }
  assert(!(await readdir("public/integrations")).includes("lantern"));
  console.log("Passed Markdown-only fixture, navigation, list, anchor, search and removal");
}

const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
try {
  console.log("Chromium", browser.version());
  await serve("public", journey);
  await serve("public", inspectLayout);
  await testAuthoring();
} finally {
  await browser.close();
}
