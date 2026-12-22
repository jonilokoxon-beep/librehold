import { describe, it, expect } from "vitest";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

const ROOT = join(__dirname, "..");
const read = (path: string) => readFileSync(join(ROOT, path), "utf8");

/** LICENSING.md lets these lines name the original project: the origin statement and the licence notice. */
const ORIGIN_KEYS = new Set(["origin", "legal"]);

function strings(node: unknown, key = ""): [string, string][] {
  if (typeof node === "string") return [[key, node]];
  return Object.entries(node as object).flatMap(([k, v]) => strings(v, k));
}

describe("own identity", () => {
  it("the game is called Empire Dominion", () => {
    expect(read("game.html")).toMatch(/<title>Empire Dominion<\/title>/);
    expect(JSON.parse(read("package.json")).name).toBe("empire-dominion");
    for (const l of ["en", "pl"]) {
      const common = JSON.parse(read(`src/i18n/catalog/${l}/common.json`));
      expect(common.app.name).toBe("Empire Dominion");
    }
  });

  it.each(["en", "pl"])(
    "%s: only the legal notices name the original game or its operator",
    (l) => {
      const dir = `src/i18n/catalog/${l}`;
      const offending = readdirSync(join(ROOT, dir)).flatMap((file) =>
        strings(JSON.parse(read(`${dir}/${file}`)))
          .filter(([key]) => !ORIGIN_KEYS.has(key))
          .filter(([, text]) => /librehold|tomcatflow/i.test(text))
          .map(([key]) => `${file}: ${key}`),
      );
      expect(offending).toEqual([]);
    },
  );

  it.each(["en", "pl"])("%s: says it is based on LibreHold", (l) => {
    const site = JSON.parse(read(`src/i18n/catalog/${l}/site.json`));
    const game = JSON.parse(read(`src/i18n/catalog/${l}/game.json`));
    expect(site.site.footer.origin).toContain("LibreHold");
    expect(site.site.footer.origin).toContain("{author}");
    expect(game.settings.legal).toContain("LibreHold");
  });

  it("the source offer points at this project, not the original", () => {
    const maker = read("src/account/maker.ts");
    expect(maker).toContain("github.com/jonilokoxon-beep/librehold");
    expect(maker).not.toMatch(/librehold-game|tomcatflow/i);
  });
});
