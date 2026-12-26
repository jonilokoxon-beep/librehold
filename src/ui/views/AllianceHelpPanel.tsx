import { useState } from "react";
import { HUMAN_ID, type AllianceMember } from "../../engine/types";
import { useT, t } from "../../i18n/i18n";
import { buildingName } from "../../i18n/names";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";

export function AllianceHelpPanel({ members }: { members: AllianceMember[] }) {
  useT();
  const now = useGameStore((s) => s.game?.now ?? 0);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const ask = useGameStore((s) => s.requestAllianceHelp);
  const help = useGameStore((s) => s.helpAlly);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const act = async (action: () => Promise<string | null>) => {
    setBusy(true);
    setError(await action());
    setBusy(false);
  };
  const job = village?.buildQueue[0];
  const open = members.filter((m) => m.help && m.help.completesAt > now);
  const asked = open.some(
    (m) => m.playerId === HUMAN_ID && m.help?.jobId === job?.id,
  );

  return (
    <div className="empire-alliance-panel space-y-2">
      <h3 className="font-semibold">{t("allianceHelp.title")}</h3>
      <p className="text-xs text-muted">{t("allianceHelp.intro")}</p>
      {village && job ? (
        <button
          className="btn"
          disabled={busy || asked}
          onClick={() => void act(() => ask(village.id))}
        >
          {t("allianceHelp.ask", {
            building: buildingName(job.building),
            level: job.targetLevel,
          })}
        </button>
      ) : (
        <p className="text-xs text-muted">{t("allianceHelp.nothing")}</p>
      )}
      {open.length === 0 ? (
        <p className="text-xs text-muted">{t("allianceHelp.none")}</p>
      ) : (
        <ul className="space-y-2">
          {open.map((m) => (
            <li key={m.playerId} className="flex items-center gap-2 text-xs">
              <div className="min-w-0 flex-1">
                <p>
                  {t("allianceHelp.line", {
                    name: m.name,
                    building: buildingName(m.help!.building),
                    level: m.help!.level,
                  })}
                </p>
                <p className="text-muted">
                  {t("allianceHelp.count", { n: m.help!.helpers.length })}
                </p>
              </div>
              {m.playerId !== HUMAN_ID &&
                !m.help!.helpers.includes(HUMAN_ID) &&
                m.help!.helpers.length < 10 && (
                  <button
                    className="btn"
                    disabled={busy}
                    aria-label={t("allianceHelp.helpFor", { name: m.name })}
                    onClick={() => void act(() => help(m.playerId))}
                  >
                    {t("allianceHelp.help")}
                  </button>
                )}
            </li>
          ))}
        </ul>
      )}
      {error && (
        <p role="status" className="text-xs text-bad">
          {error}
        </p>
      )}
    </div>
  );
}
