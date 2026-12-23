import { useMemo, useState } from "react";
import { HUMAN_ID } from "../../engine/types";
import { useGameStore } from "../../state/gameStore";
import { AllianceChat } from "./AllianceChat";
import { AllianceHelpPanel } from "./AllianceHelpPanel";
import { t, useT } from "../../i18n/i18n";

export function AllianceView() {
  useT();
  const game = useGameStore((s) => s.game);
  const create = useGameStore((s) => s.createAlliance);
  const invite = useGameStore((s) => s.inviteAllianceMember);
  const accept = useGameStore((s) => s.acceptAllianceInvite);
  const leave = useGameStore((s) => s.leaveAlliance);
  const kick = useGameStore((s) => s.kickAllianceMember);
  const mute = useGameStore((s) => s.muteAllianceMember);
  const setOfficer = useGameStore((s) => s.setAllianceOfficer);
  const transfer = useGameStore((s) => s.transferAllianceLeadership);
  const [name, setName] = useState("");
  const [tag, setTag] = useState("");
  const [targetId, setTargetId] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const alliance = game?.alliance ?? null;
  const members = alliance?.members ?? [];
  const ownMember = members.find((member) => member.playerId === HUMAN_ID);
  const isLeader = ownMember?.role === "leader";
  const canManage =
    ownMember?.role === "leader" || ownMember?.role === "officer";
  const memberIds = useMemo(
    () => new Set(members.map((member) => member.playerId)),
    [members],
  );
  const candidates = Object.entries(game?.players ?? {})
    .filter(
      ([id, player]) =>
        id !== HUMAN_ID &&
        player.isHuman &&
        player.status === "active" &&
        !memberIds.has(id),
    )
    .sort((a, b) => a[1].name.localeCompare(b[1].name));

  if (!game) return null;

  const act = async (fn: () => Promise<string | null>) => {
    setBusy(true);
    const error = await fn();
    setMessage(error ?? t("alliance.actionComplete"));
    setBusy(false);
  };

  return (
    <section className="space-y-4">
      <header className="empire-section-heading">
        <div>
          <h2 className="text-xl font-semibold">{t("alliance.title")}</h2>
          <p className="text-xs text-muted">{t("alliance.subtitle")}</p>
        </div>
        <span className="empire-crest" aria-hidden>
          ⚑
        </span>
      </header>

      {message && (
        <p role="status" className="text-xs text-muted">
          {message}
        </p>
      )}

      {!alliance ? (
        <div className="grid gap-4 md:grid-cols-2">
          <div className="empire-alliance-panel">
            <h3 className="font-semibold">{t("alliance.createTitle")}</h3>
            <p className="my-2 text-xs text-muted">
              {t("alliance.createHelp")}
            </p>
            <label className="mb-1 block text-xs" htmlFor="alliance-name">
              {t("alliance.name")}
            </label>
            <input
              id="alliance-name"
              className="mb-3 w-full px-3 py-2"
              maxLength={24}
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
            <label className="mb-1 block text-xs" htmlFor="alliance-tag">
              {t("alliance.tag")}
            </label>
            <input
              id="alliance-tag"
              className="mb-3 w-full px-3 py-2 uppercase"
              maxLength={5}
              value={tag}
              onChange={(event) => setTag(event.target.value.toUpperCase())}
            />
            <button
              className="btn w-full"
              disabled={
                busy || name.trim().length < 3 || !/^[A-Z0-9]{2,5}$/.test(tag)
              }
              onClick={() => void act(() => create(name, tag))}
            >
              {t("alliance.create")}
            </button>
          </div>

          <div className="empire-alliance-panel">
            <h3 className="font-semibold">{t("alliance.invitations")}</h3>
            {(game.allianceInvites ?? []).length === 0 ? (
              <p className="mt-3 text-xs text-muted">
                {t("alliance.noInvitations")}
              </p>
            ) : (
              <div className="mt-3 space-y-2">
                {(game.allianceInvites ?? []).map((invite) => (
                  <div className="empire-alliance-row" key={invite.allianceId}>
                    <div>
                      <strong>
                        [{invite.tag}] {invite.name}
                      </strong>
                      <p className="text-xs text-muted">
                        {t("alliance.invitedBy")}: {invite.invitedByName}
                      </p>
                    </div>
                    <button
                      className="btn"
                      disabled={busy}
                      onClick={() => void act(() => accept(invite.allianceId))}
                    >
                      {t("alliance.accept")}
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      ) : (
        <>
          <div className="empire-alliance-banner">
            <div>
              <div className="text-[10px] uppercase tracking-[0.2em] text-muted">
                {t("alliance.guildIdentity")}
              </div>
              <h3 className="text-2xl font-semibold">
                [{alliance.tag}] {alliance.name}
              </h3>
              <p className="text-xs text-muted">
                {members.length} / 30 {t("alliance.members")}
              </p>
            </div>
            <div className="empire-alliance-seal">⚑</div>
          </div>

          <div className="grid gap-4 lg:grid-cols-[1.3fr_1fr]">
            <div className="empire-alliance-panel">
              <div className="mb-3 flex items-center justify-between gap-2">
                <h3 className="font-semibold">{t("alliance.roster")}</h3>
                <button
                  className="btn btn-danger !text-xs"
                  disabled={busy || (isLeader && members.length > 1)}
                  onClick={() => void act(leave)}
                >
                  {t("alliance.leave")}
                </button>
              </div>
              {isLeader && members.length > 1 && (
                <p className="mb-3 text-xs text-muted">
                  {t("alliance.transferBeforeLeave")}
                </p>
              )}
              <div className="space-y-2">
                {members.map((member) => (
                  <div className="empire-alliance-row" key={member.playerId}>
                    <div className="min-w-0">
                      <strong>{member.name}</strong>
                      <p className="text-xs text-muted">
                        {t(`alliance.role.${member.role}`)}
                      </p>
                    </div>
                    {canManage &&
                      member.playerId !== HUMAN_ID &&
                      member.role !== "leader" && (
                        <div className="flex flex-wrap justify-end gap-1">
                          {isLeader && (
                            <>
                              <button
                                className="btn !px-2 !text-[10px]"
                                disabled={busy}
                                onClick={() =>
                                  void act(() => transfer(member.playerId))
                                }
                              >
                                {t("alliance.transfer")}
                              </button>
                              <button
                                className="btn !px-2 !text-[10px]"
                                disabled={busy}
                                onClick={() =>
                                  void act(() =>
                                    setOfficer(
                                      member.playerId,
                                      member.role !== "officer",
                                    ),
                                  )
                                }
                              >
                                {member.role === "officer"
                                  ? t("alliance.demote")
                                  : t("alliance.promote")}
                              </button>
                            </>
                          )}
                          {(isLeader || member.role === "member") && (
                            <button
                              className="btn !px-2 !text-[10px]"
                              disabled={busy}
                              onClick={() =>
                                void act(() =>
                                  mute(
                                    member.playerId,
                                    (member.mutedUntil ?? 0) > game.now
                                      ? 0
                                      : 60,
                                  ),
                                )
                              }
                            >
                              {(member.mutedUntil ?? 0) > game.now
                                ? t("chat.unmute")
                                : t("chat.mute")}
                            </button>
                          )}
                          <button
                            className="btn btn-danger !px-2 !text-[10px]"
                            disabled={busy}
                            onClick={() =>
                              void act(() => kick(member.playerId))
                            }
                          >
                            {t("alliance.remove")}
                          </button>
                        </div>
                      )}
                  </div>
                ))}
              </div>
            </div>

            <div className="empire-alliance-panel">
              <h3 className="font-semibold">{t("alliance.inviteTitle")}</h3>
              <p className="my-2 text-xs text-muted">
                {t("alliance.inviteHelp")}
              </p>
              {canManage ? (
                <>
                  <select
                    className="mb-3 w-full px-3 py-2"
                    value={targetId}
                    onChange={(event) => setTargetId(event.target.value)}
                  >
                    <option value="">{t("alliance.choosePlayer")}</option>
                    {candidates.map(([id, player]) => (
                      <option key={id} value={id}>
                        {player.name}
                      </option>
                    ))}
                  </select>
                  <button
                    className="btn w-full"
                    disabled={busy || !targetId || members.length >= 30}
                    onClick={() => void act(() => invite(targetId))}
                  >
                    {t("alliance.sendInvite")}
                  </button>
                </>
              ) : (
                <p className="text-xs text-muted">
                  {t("alliance.noInvitePermission")}
                </p>
              )}
            </div>
          </div>

          <AllianceHelpPanel members={alliance.members} />

          <AllianceChat
            allianceId={alliance.id}
            canModerate={canManage}
            muted={(ownMember?.mutedUntil ?? 0) > game.now}
          />
        </>
      )}
    </section>
  );
}
