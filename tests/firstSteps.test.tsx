// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { setLocale } from "../src/i18n/i18n";
import { useGameStore } from "../src/state/gameStore";
import { useUiStore } from "../src/state/uiStore";
import { FirstSteps, GuideCard } from "../src/ui/views/FirstSteps";
import { newTestGame } from "./helpers";

afterEach(cleanup);

describe("first steps", () => {
  it("ticks off what is done and leads to the rest", () => {
    setLocale("en");
    const game = newTestGame();
    game.items = ["iron_blade"];
    useGameStore.setState({ game });
    render(<FirstSteps />);
    expect(screen.getAllByText("Done")).toHaveLength(1);
    fireEvent.click(
      screen.getByRole("button", { name: "Go: Found or join an alliance" }),
    );
    expect(useUiStore.getState().view).toBe("alliance");
  });
});

describe("guide on the village screen", () => {
  it("shows the next step only, leads there and can be hidden", () => {
    setLocale("en");
    useGameStore.setState({ game: newTestGame() });
    useUiStore.getState().setPrefs({ showGuide: true });
    render(<GuideCard />);
    expect(screen.getByText(/Claim a quest reward/)).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Go: Claim a quest reward" }),
    );
    expect(useUiStore.getState().view).toBe("quests");
    fireEvent.click(screen.getByRole("button", { name: "Hide the guide" }));
    expect(screen.queryByText(/Claim a quest reward/)).toBeNull();
    useUiStore.getState().setPrefs({ showGuide: true });
  });
});
