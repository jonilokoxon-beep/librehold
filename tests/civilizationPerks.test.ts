import { describe, it, expect } from "vitest";
import { perkOf } from "../src/engine/modifiers";
import { villageProductionPerHour } from "../src/engine/resources";
import { recruitTimeMs } from "../src/engine/units";
import type { Village, WorldConfig } from "../src/engine/types";

const modifiers = { resources: 1, building: 1, recruitment: 1 };
const cfg = {
  worldSpeed: 1,
  humanModifiers: modifiers,
  botModifiers: modifiers,
} as unknown as WorldConfig;
const village = (civilization?: Village["civilization"]) =>
  ({
    ownerId: "h1",
    civilization,
    buildings: { wood: 10, barracks: 1 },
  }) as unknown as Village;

describe("civilization perks in what the browser shows", () => {
  const ratio = (f: (v: Village) => number, civ: Village["civilization"]) =>
    f(village(civ)) / f(village());

  it("Verdant villages produce 5% more", () => {
    const production = (v: Village) => villageProductionPerHour(v, "wood", cfg);
    expect(ratio(production, "verdant")).toBeCloseTo(1.05);
    expect(ratio(production, "aurelian")).toBe(1);
  });

  it("Aurelian villages recruit in 5% less time", () => {
    const time = (v: Village) => recruitTimeMs("spear", 1, cfg, v);
    expect(ratio(time, "aurelian")).toBeCloseTo(0.95, 3);
    expect(ratio(time, "ironclad")).toBe(1);
  });

  it("Ironclad villages build in 5% less time; old saves are unchanged", () => {
    expect(perkOf(village("ironclad")).buildTime).toBe(0.95);
    expect(perkOf(village()).buildTime).toBe(1);
  });
});
