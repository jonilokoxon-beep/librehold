// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { HUMAN_ID, type AllianceMember } from "../src/engine/types";
import { setLocale } from "../src/i18n/i18n";
import { useGameStore } from "../src/state/gameStore";
import { AllianceHelpPanel } from "../src/ui/views/AllianceHelpPanel";
import { activeVillage, newTestGame } from "./helpers";

afterEach(cleanup);

const member = (
  playerId: string,
  name: string,
  helpers?: string[],
): AllianceMember => ({
  playerId,
  name,
  role: "member",
  joinedAt: 0,
  help: helpers && {
    villageId: "v",
    jobId: "b1",
    building: "main",
    level: 2,
    completesAt: Number.MAX_SAFE_INTEGER,
    helpers,
  },
});

function panel(helpers: string[]) {
  setLocale("en");
  const game = newTestGame();
  activeVillage(game).buildQueue = [];
  const helpAlly = vi.fn(async () => null);
  useGameStore.setState({ game, helpAlly });
  render(
    <AllianceHelpPanel
      members={[member(HUMAN_ID, "me"), member("h2", "bea", helpers)]}
    />,
  );
  return helpAlly;
}

describe("alliance help", () => {
  it("helps an ally", () => {
    const helpAlly = panel([]);
    fireEvent.click(screen.getByRole("button", { name: "Help bea" }));
    expect(helpAlly).toHaveBeenCalledWith("h2");
  });

  it("offers nothing to someone who already helped", () => {
    panel([HUMAN_ID]);
    expect(screen.queryByRole("button", { name: "Help bea" })).toBeNull();
    expect(screen.getByText("1 of 10 helped")).toBeTruthy();
  });
});
