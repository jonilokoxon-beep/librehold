import { useState } from "react";
import { CHALLENGES, CHALLENGE_REWARDS } from "../../data/buildings.data";
import { useT, t } from "../../i18n/i18n";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import { Countdown } from "../components/Countdown";
import { formatNumber } from "../format";

export function ChallengePanel() {
  useT();
  const event = useGameStore((s) => s.game?.challenge);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const join = useGameStore((s) => s.joinChallenge);
  const claim = useGameStore((s) => s.claimChallenge);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const def = event && CHALLENGES[event.index];
  if (!village || !event || !def) return null;

  const act = async (action: () => Promise<string | null>) => {
    setBusy(true);
    setError(await action());
    setBusy(false);
  };

  return (
    <section className="space-y-2">
      <h2 className="text-lg font-semibold">{t(`event.${def.id}`)}</h2>
      <p className="text-xs text-muted">{t("event.intro")}</p>
      <p className="text-sm">
        {t("event.ends")} <Countdown until={event.endsAt} />
      </p>
      {event.joined ? (
        <p className="text-sm">
          {t("event.progress", { n: formatNumber(event.progress) })}
        </p>
      ) : (
        <button className="btn" disabled={busy} onClick={() => void act(join)}>
          {t("event.join")}
        </button>
      )}
      {error && (
        <p role="status" className="text-sm text-bad">
          {error}
        </p>
      )}
      <ul className="grid gap-2 sm:grid-cols-3">
        {def.goals.map((goal, i) => (
          <li key={goal} className="empire-skill-row flex-wrap gap-2 text-xs">
            <span className="font-semibold">
              {t("event.goal", { n: formatNumber(goal) })}
            </span>
            <span>
              {t("event.reward", {
                n: formatNumber(CHALLENGE_REWARDS[i] ?? 0),
              })}
            </span>
            {event.claimed?.includes(i) ? (
              <span className="text-muted">{t("event.claimed")}</span>
            ) : (
              <button
                className="btn !px-2"
                disabled={busy || !event.joined || event.progress < goal}
                aria-label={t("event.claimOf", { n: goal })}
                onClick={() => void act(() => claim(i, village.id))}
              >
                {t("event.claim")}
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}
