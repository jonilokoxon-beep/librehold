import { useState } from "react";
import { UNITS } from "../../data/units.data";
import { useT, t } from "../../i18n/i18n";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import type { UnitId } from "../../engine/types";
import { Countdown } from "../components/Countdown";
import { formatNumber } from "../format";

/** The troops that gather: the Knight and the Hetman stay at home, and so does whoever carries nothing. */
export function gatherArmy(
  home: Partial<Record<UnitId, number>>,
  amount: number,
): Partial<Record<UnitId, number>> {
  const army: Partial<Record<UnitId, number>> = {};
  let left = amount;
  const able = (Object.keys(home) as UnitId[])
    .filter((id) => id !== "paladin" && id !== "noble" && UNITS[id].haul > 0)
    .sort((a, b) => UNITS[b].haul - UNITS[a].haul);
  for (const id of able) {
    const n = Math.min(home[id] ?? 0, Math.ceil(left / UNITS[id].haul));
    if (n <= 0) continue;
    army[id] = n;
    left -= n * UNITS[id].haul;
    if (left <= 0) break;
  }
  return army;
}

export function DepositsPanel() {
  useT();
  const villageId = useGameStore((s) =>
    s.game ? selectActiveVillage(s).id : "",
  );
  const deposits = useGameStore((s) => s.game?.deposits?.[villageId]);
  const gather = useGameStore((s) => s.gather);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  if (!deposits?.length) return null;

  const send = async (index: number, amount: number) => {
    const game = useGameStore.getState().game;
    const home = game?.villages[villageId]?.units ?? {};
    setBusy(true);
    setError(await gather(villageId, index, gatherArmy(home, amount)));
    setBusy(false);
  };

  return (
    <section className="panel p-2 mb-2 space-y-1">
      <h3 className="font-semibold">{t("deposits.title")}</h3>
      <p className="text-xs text-muted">{t("deposits.intro")}</p>
      <p className="text-xs">
        {t("deposits.ends")} <Countdown until={deposits[0]!.endsAt} />
      </p>
      {error && (
        <p role="status" className="text-sm text-bad">
          {error}
        </p>
      )}
      <ul className="grid gap-1 sm:grid-cols-3">
        {deposits.map((d, i) => (
          <li key={i} className="empire-skill-row flex-wrap gap-2 text-xs">
            <span className="font-semibold">
              {t(`deposits.kind.${d.resource}`, { n: formatNumber(d.amount) })}
            </span>
            <span className="text-muted">
              {d.x}|{d.y}
            </span>
            {d.taken ? (
              <span className="text-muted">{t("deposits.taken")}</span>
            ) : (
              <button
                className="btn !px-2"
                disabled={busy}
                aria-label={t("deposits.sendTo", { x: d.x, y: d.y })}
                onClick={() => void send(i, d.amount)}
              >
                {t("deposits.send")}
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
