import { useState } from "react";
import {
  FIRST_PURCHASE_BONUS,
  STORE_OFFER_ORDER,
  STORE_OFFERS,
  VIP_DISCOUNT,
  VIP_SPEND,
} from "../../data/buildings.data";
import { useT, t } from "../../i18n/i18n";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import { formatNumber } from "../format";

type OfferId = keyof typeof STORE_OFFERS;
const DAY_MS = 24 * 60 * 60 * 1000;
const CLAIM = 200;

const offerText = (id: OfferId) => {
  const offer: { resources?: number; buildCut?: number } = STORE_OFFERS[id];
  return t(`store.what.${id}`, {
    n: offer.resources
      ? formatNumber(offer.resources)
      : Math.round((offer.buildCut ?? 0) * 100),
  });
};

export function StoreView() {
  useT();
  const store = useGameStore((s) => s.game?.store);
  const open = useGameStore((s) => s.game?.testStore);
  const now = useGameStore((s) => s.game?.now ?? 0);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const claim = useGameStore((s) => s.claimTestCrowns);
  const buy = useGameStore((s) => s.buyOffer);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  if (!open || !village) return null;

  const crowns = store?.crowns ?? 0;
  const vip = VIP_SPEND.filter((need) => (store?.spent ?? 0) >= need).length;
  const discount = vip > 0 ? VIP_DISCOUNT[vip - 1]! : 0;
  const next = VIP_SPEND[vip];
  const claimed =
    store?.claimedAt !== undefined && now - store.claimedAt < DAY_MS;
  const act = async (action: () => Promise<string | null>) => {
    setBusy(true);
    setError(await action());
    setBusy(false);
  };

  return (
    <section className="space-y-3">
      <h2 className="text-xl font-semibold">{t("store.title")}</h2>
      <p className="text-sm text-bad">{t("store.notice")}</p>
      <p className="font-semibold">
        {t("store.crowns", { n: formatNumber(crowns) })}
      </p>
      <p className="text-xs text-muted">
        {t("store.vip", { level: vip, n: discount })}{" "}
        {next !== undefined &&
          t("store.vipNext", {
            n: formatNumber(next - (store?.spent ?? 0)),
          })}
      </p>
      {!store?.bonusUsed && (
        <p className="text-sm">
          {t("store.firstBonus", { n: formatNumber(FIRST_PURCHASE_BONUS) })}
        </p>
      )}
      <button
        className="btn"
        disabled={busy || claimed}
        onClick={() => void act(claim)}
      >
        {claimed ? t("store.claimed") : t("store.claim", { n: CLAIM })}
      </button>
      <ul className="grid gap-2 sm:grid-cols-2">
        {STORE_OFFER_ORDER.map((key) => {
          const id = key as OfferId;
          const full = STORE_OFFERS[id].crowns;
          const price = full - Math.floor((full * discount) / 100);
          const owned = store?.owned?.includes(id);
          return (
            <li key={id} className="empire-skill-row">
              <div className="min-w-0 text-xs">
                <div className="font-semibold">{t(`store.offer.${id}`)}</div>
                <p className="text-muted">{offerText(id)}</p>
              </div>
              <button
                className="btn"
                disabled={busy || owned || crowns < price}
                aria-label={t("store.buyOf", {
                  name: t(`store.offer.${id}`),
                  n: price,
                })}
                onClick={() => void act(() => buy(id, village.id))}
              >
                {owned ? t("store.owned") : t("store.buy", { n: price })}
              </button>
            </li>
          );
        })}
      </ul>
      {error && (
        <p role="status" className="text-sm text-bad">
          {error}
        </p>
      )}
      {!!store?.purchases?.length && (
        <div className="text-xs">
          <h3 className="font-semibold">{t("store.history")}</h3>
          <ul>
            {[...store.purchases].reverse().map((p, i) => (
              <li key={i}>
                {t(`store.offer.${p.offer}`)} · −{p.crowns}
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
