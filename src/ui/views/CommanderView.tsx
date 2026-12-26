import { useState } from "react";
import { COMMANDER_RULES } from "../../data/buildings.data";
import type { BuildingId } from "../../engine/types";
import { buildingName } from "../../i18n/names";
import { formatNumber } from "../format";
import { Armory, EquipmentSlots } from "./Armory";
import { selectActiveVillage, useGameStore } from "../../state/gameStore";
import { t, useT } from "../../i18n/i18n";

const DEFINITIONS = [
  { id: "aurelius", rarity: "legendary" },
  { id: "lyra", rarity: "epic" },
  { id: "darius", rarity: "epic" },
] as const;

export function CommanderView() {
  useT();
  const game = useGameStore((s) => s.game);
  const setActive = useGameStore((s) => s.setActiveCommander);
  const setDeputy = useGameStore((s) => s.setDeputyCommander);
  const upgrade = useGameStore((s) => s.upgradeCommanderSkill);
  const recruit = useGameStore((s) => s.recruitCommander);
  const village = useGameStore((s) => (s.game ? selectActiveVillage(s) : null));
  const [message, setMessage] = useState<string | null>(null);
  if (!game) return null;
  const roster = game.commanders ?? [];
  const activeId = game.activeCommanderId ?? "";
  const owned = new Map(roster.map((c) => [c.id, c]));
  const nextXP = (level: number) => (level >= 60 ? 0 : level * 100);

  return (
    <div className="space-y-3">
      <header className="empire-section-heading">
        <div>
          <h2 className="text-xl font-semibold">{t("commanders.title")}</h2>
          <p className="text-muted text-xs">{t("commanders.subtitle")}</p>
        </div>
        <span className="empire-crest" aria-hidden>
          ✦
        </span>
      </header>
      {message && (
        <p role="status" className="text-xs text-bad">
          {message}
        </p>
      )}
      <div className="grid md:grid-cols-2 xl:grid-cols-3 gap-3">
        {DEFINITIONS.map((definition) => {
          const commander = owned.get(definition.id);
          const isActive = activeId === definition.id;
          const isDeputy = game.deputyCommanderId === definition.id;
          return (
            <article
              key={definition.id}
              className={`empire-commander-card ${isActive ? "is-active" : ""}`}
            >
              <div className="flex items-start justify-between gap-2">
                <div>
                  <div className="text-[10px] uppercase tracking-[0.18em] text-muted">
                    {t(`commanders.${definition.rarity}`)}
                  </div>
                  <h3 className="text-lg font-semibold">
                    {t(`commanders.${definition.id}`)}
                  </h3>
                  <p className="text-xs text-muted">
                    {t(`commanders.${definition.id}Title`)}
                  </p>
                </div>
                <div className="empire-commander-medallion" aria-hidden>
                  {t(`commanders.${definition.id}`).slice(0, 1)}
                </div>
              </div>
              <p className="text-xs my-3">
                {t(`commanders.${definition.id}Desc`)}
              </p>
              {!commander ? (
                (() => {
                  const need =
                    definition.id === "aurelius"
                      ? null
                      : COMMANDER_RULES[definition.id].recruitment;
                  if (!need || !village) return null;
                  const building = need.building as BuildingId;
                  const ready =
                    village.buildings[building] >= need.level &&
                    village.resources.wood >= need.cost.wood &&
                    village.resources.clay >= need.cost.clay &&
                    village.resources.iron >= need.cost.iron;
                  return (
                    <div className="text-xs space-y-2">
                      <p>
                        {t("commanders.needs", {
                          building: buildingName(building),
                          level: need.level,
                        })}
                      </p>
                      <p>
                        {t("commanders.cost", {
                          wood: formatNumber(need.cost.wood),
                          clay: formatNumber(need.cost.clay),
                          iron: formatNumber(need.cost.iron),
                        })}
                      </p>
                      <button
                        className="btn w-full"
                        disabled={!ready}
                        onClick={async () =>
                          setMessage(await recruit(definition.id, village.id))
                        }
                      >
                        {t("commanders.recruit")}
                      </button>
                    </div>
                  );
                })()
              ) : (
                <>
                  <div className="flex justify-between text-xs">
                    <strong>
                      {t("commanders.level")} {commander.level}
                    </strong>
                    <span>
                      {t("commanders.skillPoints")}: {commander.skillPoints}
                    </span>
                  </div>
                  <div className="h-2 rounded-full bg-black/20 overflow-hidden mt-2">
                    <div
                      className="h-full bg-amber-400"
                      style={{
                        width: `${commander.level >= 60 ? 100 : Math.min(100, (commander.xp / Math.max(1, nextXP(commander.level))) * 100)}%`,
                      }}
                    />
                  </div>
                  <p className="text-[10px] text-muted mt-1">
                    {t("commanders.experience")}: {commander.xp} /{" "}
                    {nextXP(commander.level) || t("commanders.maxed")}
                  </p>
                  <h4 className="text-xs font-semibold mt-3 mb-2">
                    {t("commanders.skills")}
                  </h4>
                  <div className="space-y-2">
                    {COMMANDER_RULES[definition.id].skills.map(
                      (skill, index) => {
                        const level = commander.skillLevels[index] ?? 0;
                        return (
                          <div key={index} className="empire-skill-row">
                            <div className="min-w-0">
                              <div className="text-xs font-semibold">
                                {t(
                                  `commanders.skillName.${definition.id}.${index + 1}`,
                                )}
                              </div>
                              <p className="text-[10px] text-muted">
                                {t(`commanders.effect.${skill.effect}`, {
                                  n: Math.round(skill.perLevel * 100),
                                })}{" "}
                                {t("commanders.perLevel")} ·{" "}
                                {t("commanders.level")} {level}/5
                              </p>
                            </div>
                            <button
                              className="btn !text-[10px] !px-2"
                              disabled={commander.skillPoints < 1 || level >= 5}
                              onClick={async () =>
                                setMessage(await upgrade(commander.id, index))
                              }
                            >
                              {level >= 5
                                ? t("commanders.maxed")
                                : t("commanders.upgrade")}
                            </button>
                          </div>
                        );
                      },
                    )}
                  </div>
                  <EquipmentSlots
                    commanderId={commander.id}
                    worn={commander.equipment ?? {}}
                    onError={setMessage}
                  />
                  <button
                    className="btn w-full mt-3"
                    disabled={isActive}
                    onClick={async () =>
                      setMessage(await setActive(commander.id))
                    }
                  >
                    {isActive
                      ? t("commanders.selected")
                      : t("commanders.select")}
                  </button>
                  {!isActive && (
                    <button
                      className="btn w-full mt-2"
                      aria-pressed={isDeputy}
                      onClick={async () =>
                        setMessage(
                          await setDeputy(isDeputy ? "" : commander.id),
                        )
                      }
                    >
                      {t(
                        isDeputy
                          ? "commanders.dismissDeputy"
                          : "commanders.makeDeputy",
                      )}
                    </button>
                  )}
                </>
              )}
            </article>
          );
        })}
      </div>
      <p className="text-[11px] text-muted">{t("commanders.needPoint")}</p>
      <p className="text-[11px] text-muted">{t("commanders.deputyRule")}</p>
      <Armory onError={setMessage} />
    </div>
  );
}
