import { useState } from "react";
import { SEASON_PASS_CROWNS, SEASON_TIERS } from "../../data/buildings.data";
import { HUMAN_ID } from "../../engine/types";
import { useT, t } from "../../i18n/i18n";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import { formatNumber } from "../format";

export function SeasonPanel() {
  useT();
  const points = useGameStore((s) => s.game?.players[HUMAN_ID]?.points ?? 0);
  const season = useGameStore((s) => s.game?.season);
  const testStore = useGameStore((s) => s.game?.testStore);
  const crowns = useGameStore((s) => s.game?.store?.crowns ?? 0);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const claim = useGameStore((s) => s.claimSeason);
  const buy = useGameStore((s) => s.buySeasonPass);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  if (!village) return null;

  const act = async (action: () => Promise<string | null>) => {
    setBusy(true);
    setError(await action());
    setBusy(false);
  };
  // The premium track is sold only where there is a store, and stays for whoever has it.
  const tracks =
    testStore || season?.premium ? [false, true] : ([false] as boolean[]);

  return (
    <section className="space-y-2">
      <h2 className="text-lg font-semibold">{t("season.title")}</h2>
      <p className="text-xs text-muted">{t("season.intro")}</p>
      <p className="text-sm">
        {t("season.points", { n: formatNumber(points) })}
      </p>
      {testStore && !season?.premium && (
        <button
          className="btn"
          disabled={busy || crowns < SEASON_PASS_CROWNS}
          onClick={() => void act(buy)}
        >
          {t("season.buy", { n: SEASON_PASS_CROWNS })}
        </button>
      )}
      {error && (
        <p role="status" className="text-sm text-bad">
          {error}
        </p>
      )}
      <ul className="grid gap-2 sm:grid-cols-2">
        {SEASON_TIERS.map((tier, i) => (
          <li key={tier.points} className="empire-skill-row flex-wrap">
            <span className="text-xs font-semibold">
              {t("season.tier", { n: formatNumber(tier.points) })}
            </span>
            {tracks.map((premium) => {
              const name = t(premium ? "season.premium" : "season.free");
              const done = (
                premium ? season?.claimedPremium : season?.claimedFree
              )?.includes(i);
              return (
                <span key={name} className="flex items-center gap-2 text-xs">
                  {name}:{" "}
                  {t("season.each", {
                    n: formatNumber(premium ? tier.premium : tier.free),
                  })}
                  {done ? (
                    <span className="text-muted">{t("season.claimed")}</span>
                  ) : (
                    <button
                      className="btn !px-2"
                      disabled={
                        busy ||
                        points < tier.points ||
                        (premium && !season?.premium)
                      }
                      aria-label={t("season.claimOf", {
                        track: name,
                        n: tier.points,
                      })}
                      onClick={() =>
                        void act(() => claim(i, premium, village.id))
                      }
                    >
                      {t("season.claim")}
                    </button>
                  )}
                </span>
              );
            })}
          </li>
        ))}
      </ul>
    </section>
  );
}
