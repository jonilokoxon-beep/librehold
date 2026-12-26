import { describe, expect, it } from "vitest";
import { HUMAN_ID } from "../src/engine/types";
import { tileAt } from "../src/ui/map/tiles";
import { activeVillage, newTestGame } from "./helpers";

describe("allies on the map", () => {
  it("marks villages of the player's own alliance only", () => {
    const g = newTestGame();
    const v = activeVillage(g);
    const other = { ...g.players[HUMAN_ID]!, id: "h2" };
    g.players[other.id] = other;
    g.villages[v.id] = { ...v, ownerId: other.id };
    other.allianceTag = "DAWN";
    const marked = () => {
      const t = tileAt(g, v.x, v.y);
      return t.kind === "village" && t.ally;
    };
    g.players[HUMAN_ID]!.allianceTag = "DAWN";
    expect(marked()).toBe(true);
    g.players[HUMAN_ID]!.allianceTag = "DUSK";
    expect(marked()).toBe(false);
    other.allianceTag = undefined;
    g.players[HUMAN_ID]!.allianceTag = undefined;
    expect(marked()).toBe(false);
  });
});
