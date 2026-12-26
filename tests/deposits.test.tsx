// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { setLocale } from "../src/i18n/i18n";
import { selectActiveVillage, useGameStore } from "../src/state/gameStore";
import { DepositsPanel, gatherArmy } from "../src/ui/views/DepositsPanel";
import { newTestGame } from "./helpers";

afterEach(cleanup);

describe("deposits", () => {
  it("sends the best carriers, only as many as the load needs", () => {
    const army = gatherArmy({ spear: 1000, noble: 5, scout: 50 }, 1000);
    expect(Object.keys(army)).toEqual(["spear"]);
    expect(army.spear).toBeLessThan(1000);
    expect(gatherArmy({ scout: 5 }, 1000)).toEqual({});
  });

  it("lists what can be gathered and what is gone", () => {
    setLocale("en");
    const game = newTestGame();
    useGameStore.setState({ game, phase: "ready" });
    const id = selectActiveVillage(useGameStore.getState() as never).id;
    const at = { endsAt: 9e9 };
    useGameStore.setState({
      game: {
        ...game,
        deposits: {
          [id]: [
            { ...at, x: 1, y: 2, resource: "wood", amount: 1200, taken: false },
            { ...at, x: 3, y: 4, resource: "iron", amount: 900, taken: true },
          ],
        },
      },
    });
    render(<DepositsPanel />);
    expect(screen.getByRole("button", { name: "Gather at 1|2" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Gather at 3|4" })).toBeNull();
  });
});
