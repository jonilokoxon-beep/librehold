// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { HUMAN_ID } from "../src/engine/types";
import { setLocale } from "../src/i18n/i18n";
import { errorMessage } from "../src/i18n/names";
import { useGameStore } from "../src/state/gameStore";
import { AllianceChat } from "../src/ui/views/AllianceChat";

afterEach(cleanup);

function chat(canModerate: boolean, muted = false) {
  setLocale("en");
  const deleteChat = vi.fn(async () => null);
  const sendChat = vi.fn(async () => null);
  useGameStore.setState({
    chat: [
      { id: 1, senderId: HUMAN_ID, senderName: "me", at: 0, text: "hold" },
      { id: 2, senderId: "h2", senderName: "bartek", at: 0, text: "<b>x</b>" },
    ],
    loadChat: async () => {},
    deleteChat,
    sendChat,
  });
  render(
    <AllianceChat allianceId="a1" canModerate={canModerate} muted={muted} />,
  );
  return { deleteChat, sendChat };
}

describe("alliance chat", () => {
  it("shows text as written, never as markup", () => {
    chat(false);
    expect(screen.getByText(/<b>x<\/b>/)).toBeTruthy();
    expect(document.querySelector("b")).toBeNull();
  });

  it("lets a member delete only their own message", () => {
    const { deleteChat } = chat(false);
    expect(
      screen.queryByRole("button", { name: "Delete the message from bartek" }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Delete the message from me" }),
    );
    expect(deleteChat).toHaveBeenCalledWith(1);
  });

  it("lets an officer delete anyone's", () => {
    chat(true);
    expect(screen.getAllByRole("button", { name: /^Delete/ })).toHaveLength(2);
  });

  it("reports only other members' messages", async () => {
    const reportChat = vi.fn(async () => null);
    chat(false);
    act(() => useGameStore.setState({ reportChat }));
    expect(
      screen.queryByRole("button", { name: "Report the message from me" }),
    ).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: "Report the message from bartek" }),
    );
    expect(reportChat).toHaveBeenCalledWith(2);
    expect(await screen.findByText("Reported")).toBeTruthy();
  });

  it("sends what was typed", () => {
    const { sendChat } = chat(false);
    fireEvent.change(screen.getByLabelText("Message"), {
      target: { value: "north" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    expect(sendChat).toHaveBeenCalledWith("north");
  });

  it("has no input for a muted member", () => {
    chat(false, true);
    expect(screen.queryByLabelText("Message")).toBeNull();
  });

  it("words every alliance refusal", () => {
    setLocale("en");
    for (const code of ["chatMuted", "allianceFull", "notInAlliance"])
      expect(errorMessage(code)).not.toBe(errorMessage("x"));
  });
});
