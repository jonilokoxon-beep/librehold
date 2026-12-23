// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { setLocale } from "../src/i18n/i18n";
import { errorMessage } from "../src/i18n/names";
import { useGameStore } from "../src/state/gameStore";
import { CommanderView } from "../src/ui/views/CommanderView";
import { activeVillage, newTestGame } from "./helpers";

afterEach(cleanup);

function armory() {
  setLocale("en");
  const game = newTestGame();
  const v = activeVillage(game);
  v.buildings.smithy = 1;
  v.resources = { wood: 5000, clay: 5000, iron: 5000 };
  game.items = ["pack_saddle"];
  game.commanders = [
    {
      id: "aurelius",
      level: 1,
      xp: 0,
      skillPoints: 0,
      skillLevels: [0, 0, 0, 0],
    },
  ];
  const forgeItem = vi.fn(async () => null);
  const equipItem = vi.fn(async () => null);
  useGameStore.setState({ game, forgeItem, equipItem });
  render(<CommanderView />);
  return { forgeItem, equipItem, villageId: v.id };
}

const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });

describe("armory", () => {
  it("forges what the smithy allows", () => {
    const { forgeItem, villageId } = armory();
    expect(button("Forge: Dawn blade").disabled).toBe(true);
    expect(screen.queryByRole("button", { name: "Forge: Pack saddle" })).toBe(
      null,
    );
    fireEvent.click(button("Forge: Iron blade"));
    expect(forgeItem).toHaveBeenCalledWith("iron_blade", villageId);
  });

  it("equips a forged item from the commander's slot", () => {
    const { equipItem } = armory();
    fireEvent.change(screen.getByLabelText("Standard"), {
      target: { value: "pack_saddle" },
    });
    expect(equipItem).toHaveBeenCalledWith(
      "aurelius",
      "standard",
      "pack_saddle",
    );
  });

  it("words every refusal", () => {
    setLocale("en");
    for (const code of ["itemOwned", "itemNeedsSmithy", "itemCost"])
      expect(errorMessage(code, { level: 3 })).not.toBe(errorMessage("x"));
  });
});
