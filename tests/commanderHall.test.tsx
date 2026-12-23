// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { setLocale } from "../src/i18n/i18n";
import { errorMessage } from "../src/i18n/names";
import { useGameStore } from "../src/state/gameStore";
import { CommanderView } from "../src/ui/views/CommanderView";
import { activeVillage, newTestGame } from "./helpers";

afterEach(cleanup);

function hall(stable: number) {
  setLocale("en");
  const game = newTestGame();
  const v = activeVillage(game);
  v.buildings.stable = stable;
  v.buildings.barracks = 0;
  v.resources = { wood: 5000, clay: 5000, iron: 5000 };
  game.commanders = [
    {
      id: "aurelius",
      level: 2,
      xp: 0,
      skillPoints: 1,
      skillLevels: [0, 0, 0, 0],
    },
  ];
  const recruitCommander = vi.fn(async () => null);
  useGameStore.setState({ game, recruitCommander });
  render(<CommanderView />);
  return { recruitCommander, villageId: v.id };
}

const recruitButtons = () =>
  screen.getAllByRole<HTMLButtonElement>("button", { name: "Recruit" });

describe("commander hall", () => {
  it("recruits from the selected village once it has the building", () => {
    const { recruitCommander, villageId } = hall(3);
    const [lyra, darius] = recruitButtons();
    expect(lyra!.disabled).toBe(false);
    expect(darius!.disabled).toBe(true);
    fireEvent.click(lyra!);
    expect(recruitCommander).toHaveBeenCalledWith("lyra", villageId);
  });

  it("says what is missing", () => {
    hall(2);
    expect(recruitButtons()[0]!.disabled).toBe(true);
    expect(screen.getByText(/Needs Stable level 3/)).toBeTruthy();
  });

  it("states what every skill does", () => {
    hall(3);
    expect(screen.getByText(/Haul capacity \+2% per level/)).toBeTruthy();
    expect(screen.queryByText(/not implemented/)).toBeNull();
  });

  it("words every refusal of the hall", () => {
    setLocale("en");
    for (const code of [
      "commanderOwned",
      "commanderNeedsBuilding",
      "commanderCost",
      "commanderNotOwned",
      "noCommanderSkillPoints",
      "commanderSkillMaxed",
    ])
      expect(errorMessage(code, { level: 3 })).not.toBe(errorMessage("x"));
  });
});
