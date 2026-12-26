import { useState } from "react";
import { ITEM_ORDER, ITEM_RULES } from "../../data/buildings.data";
import type { ItemSlot } from "../../engine/types";
import { useT, t } from "../../i18n/i18n";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import { formatNumber } from "../format";

type ItemId = keyof typeof ITEM_RULES;
const SLOTS: ItemSlot[] = ["weapon", "armor", "standard"];

const effectText = (id: ItemId) =>
  t(`commanders.effect.${ITEM_RULES[id].effect}`, {
    n: Math.round(ITEM_RULES[id].value * 100),
  });

/** The three equipment slots on a recruited commander's card. */
export function EquipmentSlots({
  commanderId,
  worn,
  onError,
}: {
  commanderId: string;
  worn: Partial<Record<ItemSlot, string>>;
  onError: (message: string | null) => void;
}) {
  useT();
  const items = useGameStore((s) => s.game?.items);
  const equip = useGameStore((s) => s.equipItem);
  return (
    <div className="flex flex-col gap-2 mt-3">
      {SLOTS.map((slot) => (
        <label key={slot} className="flex items-center gap-2 text-xs">
          <span className="w-20 shrink-0">{t(`armory.slot.${slot}`)}</span>
          <select
            className="input min-w-0 w-0 flex-1"
            value={worn[slot] ?? ""}
            onChange={async (e) =>
              onError(await equip(commanderId, slot, e.target.value))
            }
          >
            <option value="">{t("armory.none")}</option>
            {ITEM_ORDER.filter(
              (id) =>
                ITEM_RULES[id as ItemId].slot === slot && items?.includes(id),
            ).map((id) => (
              <option key={id} value={id}>
                {t(`armory.item.${id}`)} · {effectText(id as ItemId)}
              </option>
            ))}
          </select>
        </label>
      ))}
    </div>
  );
}

export function Armory({
  onError,
}: {
  onError: (message: string | null) => void;
}) {
  useT();
  const items = useGameStore((s) => s.game?.items);
  const forge = useGameStore((s) => s.forgeItem);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const [busy, setBusy] = useState(false);
  if (!village) return null;
  return (
    <section className="space-y-2">
      <h3 className="text-lg font-semibold">{t("armory.title")}</h3>
      <p className="text-muted text-xs">{t("armory.intro")}</p>
      <ul className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
        {ITEM_ORDER.map((key) => {
          const id = key as ItemId;
          const rule = ITEM_RULES[id];
          const owned = items?.includes(id) ?? false;
          const ready =
            village.buildings.smithy >= rule.smithy &&
            village.resources.wood >= rule.cost.wood &&
            village.resources.clay >= rule.cost.clay &&
            village.resources.iron >= rule.cost.iron;
          return (
            <li key={id} className="empire-skill-row">
              <div className="min-w-0 text-xs">
                <div className="font-semibold">{t(`armory.item.${id}`)}</div>
                <p className="text-muted">
                  {t(`armory.slot.${rule.slot}`)} · {effectText(id)}
                </p>
                {!owned && (
                  <p className="text-muted">
                    {t("armory.needs", { level: rule.smithy })} ·{" "}
                    {t("commanders.cost", {
                      wood: formatNumber(rule.cost.wood),
                      clay: formatNumber(rule.cost.clay),
                      iron: formatNumber(rule.cost.iron),
                    })}
                  </p>
                )}
              </div>
              {owned ? (
                <span className="text-xs">{t("armory.owned")}</span>
              ) : (
                <button
                  className="btn"
                  disabled={!ready || busy}
                  aria-label={`${t("armory.forge")}: ${t(`armory.item.${id}`)}`}
                  onClick={async () => {
                    setBusy(true);
                    onError(await forge(id, village.id));
                    setBusy(false);
                  }}
                >
                  {t("armory.forge")}
                </button>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
