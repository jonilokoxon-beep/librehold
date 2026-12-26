// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { HUMAN_ID } from "../src/engine/types";
import { setLocale } from "../src/i18n/i18n";
import { useGameStore } from "../src/state/gameStore";
import { SeasonPanel } from "../src/ui/views/SeasonPanel";
import { activeVillage, newTestGame } from "./helpers";

afterEach(cleanup);

function season(testStore: boolean) {
  setLocale("en");
  const game = newTestGame();
  game.testStore = testStore;
  game.players[HUMAN_ID]!.points = 60;
  const claimSeason = vi.fn(async () => null);
  useGameStore.setState({ game, claimSeason });
  render(<SeasonPanel />);
  return { claimSeason, villageId: activeVillage(game).id };
}

const button = (name: string) =>
  screen.getByRole<HTMLButtonElement>("button", { name });

describe("season pass", () => {
  it("claims a reached tier", () => {
    const { claimSeason, villageId } = season(true);
    expect(button("Claim the Free reward at 150 points").disabled).toBe(true);
    expect(button("Claim the Premium reward at 60 points").disabled).toBe(true);
    fireEvent.click(button("Claim the Free reward at 60 points"));
    expect(claimSeason).toHaveBeenCalledWith(0, false, villageId);
  });

  it("has only the free track where there is no store", () => {
    season(false);
    expect(screen.queryByText(/Premium/)).toBeNull();
  });
});
