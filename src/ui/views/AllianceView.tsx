import { useMemo, useState } from "react";
import { HUMAN_ID } from "../../engine/types";
import { useGameStore } from "../../state/gameStore";
import { t, useT } from "../../i18n/i18n";

export function AllianceView() {
  useT();
  const game = useGameStore((s) => s.game);
  const create = useGameStore((s) => s.createAlliance);
  const invite = useGameStore((s) => s.inviteAllianceMember);
  const accept = useGameStore((s) => s.acceptAllianceInvite);
  const leave = useGameStore((s) => s.leaveAlliance);
  const kick = useGameStore((s) => s.kickAllianceMember);
  const setOfficer = useGameStore((s) => s.setAllianceOfficer);
  const transfer = useGameStore((s) => s.transferAllianceLeadership);
  const [name, setName] = useState("");
  const [tag, setTag] = useState("");
  const [targetId, setTargetId] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const alliance = game?.alliance ?? null;
  const members = alliance?.members ?? [];
  const ownMember = members.find((m) => m.playerId === HUMAN_ID);
  const isLeader = ownMember?.role === "leader";
  const canManage = ownMember?.role === "leader" || ownMember?.role === "officer";
  const memberIds = useMemo(() => new Set(members.map((m) => m.playerId)), [members]);
  const candidates = Object.entries(game?.players ?? {})
    .filter(([id, p]) => id !== HUMAN_ID && p.isHuman && p.status === "active" && !memberIds.has(id))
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
        <span className="empire-crest" aria-hidden>⚑</span>
      </header>

      {message && <p role="status" className="text-xs text-muted">{message}</p>}

      {!alliance ? (
        <div className="grid md:grid-cols-2 gap-4">
          <div className="empire-alliance-panel">
            <h3 className="font-semibold">{t("alliance.createTitle")}</h3>
            <p className="text-xs text-muted my-2">{t("alliance.createHelp")}</p>
            <label className="block text-xs mb-1" htmlFor="alliance-name">{t("alliance.name")}</label>
            <input id="alliance-name" className="w-full px-3 py-2 mb-3" maxLength={24} value={name} onChange={(e) => setName(e.target.value)} />
            <label className="block text-xs mb-1" htmlFor="alliance-tag">{t("alliance.tag")}</label>
            <input id="alliance-tag" className="w-full px-3 py-2 mb-3 uppercase" maxLength={5} value={tag} onChange={(e) => setTag(e.target.value.toUpperCase())} />
            <button className="btn w-full" disabled={busy || name.trim().length < 3 || !/^[A-Z0-9]{2,5}$/.test(tag)} onClick={() => void act(() => create(name, tag))}>{t("alliance.create")}</button>
          </div>
          <div className="empire-alliance-panel">
            <h3 className="font-semibold">{t("alliance.invitations")}</h3>
            {(game.allianceInvites ?? []).length === 0 ? (
              <p className="text-xs text-muted mt-3">{t("alliance.noInvitations")}</p>
            ) : (
              <div className="space-y-2 mt-3">
                {(game.allianceInvites ?? []).map((inv) => (
                  <div key={inv.allianceId} className="empire-alliance-row">
                    <div><strong>[{inv.tag}] {inv.name}</strong><p className="text-xs text-muted">{t("alliance.invitedBy")}: {inv.invitedByName}</p></div>
                    <button className="btn" disabled={busy} onClick={() => void act(() => accept(inv.allianceId))}>{t("alliance.accept")}</button>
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
              <div className="text-[10px] tracking-[0.2em] uppercase text-muted">{t("alliance.guildIdentity")}</div>
              <h3 className="text-2xl font-semibold">[{alliance.tag}] {alliance.name}</h3>
              <p className="text-xs text-muted">{members.length} / 30 {t("alliance.members")}</p>
            </div>
            <div className="empire-alliance-seal">⚑</div>
          </div>
          <div className="grid lg:grid-cols-[1.3fr_1fr] gap-4">
            <div className="empire-alliance-panel">
              <div className="flex items-center justify-between gap-2 mb-3">
                <h3 className="font-semibold">{t("alliance.roster")}</h3>
                <button className="btn btn-danger !text-xs" disabled={busy || (isLeader && members.length > 1)} onClick={() => void act(leave)}>{t("alliance.leave")}</button>
              </div>
              <div className="space-y-2">
                {members.map((member) => (
                  <div className="empire-alliance-row" key={member.playerId}>
                    <div className="min-w-0">
                      <strong>{member.name}</strong>
                      <p className="text-xs text-muted">{t(`alliance.role.${member.role}`)}</p>
                    </div>
                    {canManage && member.playerId !== HUMAN_ID && member.role !== "leader" && (
                      <div className="flex flex-wrap gap-1 justify-end">
                        {isLeader && <button className="btn !text-[10px] !px-2" disabled={busy} onClick={() => void act(() => transfer(member.playerId))}>{t("alliance.transfer")}</button>}
                        {isLeader && <button className="btn !text-[10px] !px-2" disabled={busy} onClick={() => void act(() => setOfficer(member.playerId, member.role !== "officer"))}>{member.role === "officer" ? t("alliance.demote") : t("alliance.promote")}</button>}
                        <button className="btn btn-danger !text-[10px] !px-2" disabled={busy} onClick={() => void act(() => kick(member.playerId))}>{t("alliance.remove")}</button>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </div>
            <div className="empire-alliance-panel">
              <h3 className="font-semibold">{t("alliance.inviteTitle")}</h3>
              <p className="text-xs text-muted my-2">{t("alliance.inviteHelp")}</p>
              {canManage ? (
                <>
                  <select className="w-full px-3 py-2 mb-3" value={targetId} onChange={(e) => setTargetId(e.target.value)}>
                    <option value="">{t("alliance.choosePlayer")}</option>
                    {candidates.map(([id, player]) => <option key={id} value={id}>{player.name}</option>)}
                  </select>
                  <button className="btn w-full" disabled={busy || !targetId || members.length >= 30} onClick={() => void act(() => invite(targetId))}>{t("alliance.sendInvite")}</button>
                </>
              ) : <p className="text-xs text-muted">{t("alliance.noInvitePermission")}</p>}
            </div>
          </div>
        </>
      )}
    </section>
  );
}
