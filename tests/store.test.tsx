// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { setLocale } from "../src/i18n/i18n";
import { useGameStore } from "../src/state/gameStore";
import { StoreView } from "../src/ui/views/StoreView";
import { activeVillage, newTestGame } from "./helpers";

afterEach(cleanup);

function store(crowns: number, testStore = true) {
  setLocale("en");
  const game = newTestGame();
  game.testStore = testStore;
  game.store = { crowns };
  const buyOffer = vi.fn(async () => null);
  useGameStore.setState({ game, buyOffer });
  render(<StoreView />);
  return { buyOffer, villageId: activeVillage(game).id };
}

describe("test store", () => {
  it("says no real money is involved and buys what can be paid", () => {
    const { buyOffer, villageId } = store(70);
    expect(screen.getByText(/nothing costs real money/)).toBeTruthy();
    const crate = screen.getByRole<HTMLButtonElement>("button", {
      name: "Buy Supply crate for 100 crowns",
    });
    expect(crate.disabled).toBe(true);
    fireEvent.click(
      screen.getByRole("button", { name: "Buy Builders' rush for 60 crowns" }),
    );
    expect(buyOffer).toHaveBeenCalledWith("builders_rush", villageId);
  });

  it("shows nothing where the server has no store", () => {
    store(70, false);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
