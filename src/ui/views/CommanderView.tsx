import { useState } from "react";
import { useGameStore } from "../../state/gameStore";
import { t, useT } from "../../i18n/i18n";

const DEFINITIONS = [
  { id: "aurelius", rarity: "legendary" },
  { id: "lyra", rarity: "epic" },
  { id: "darius", rarity: "epic" },
] as const;

/** The server gives every commander four skill slots. */
const SKILL_SLOTS = [0, 1, 2, 3];

export function CommanderView() {
  useT();
  const game = useGameStore((s) => s.game);
  const setActive = useGameStore((s) => s.setActiveCommander);
  const upgrade = useGameStore((s) => s.upgradeCommanderSkill);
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
                <div className="empire-locked-label">
                  {t("commanders.locked")}
                </div>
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
                    {SKILL_SLOTS.map((index) => {
                      const level = commander.skillLevels[index] ?? 0;
                      return (
                        <div key={index} className="empire-skill-row">
                          <div className="min-w-0">
                            {/* The doctrines are the starting commander's; only he can be owned today. */}
                            <div className="text-xs font-semibold">
                              {t(`commanders.skill${index + 1}`)}
                            </div>
                            <p className="text-[10px] text-muted">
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
                    })}
                  </div>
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
                </>
              )}
            </article>
          );
        })}
      </div>
      <p className="text-[11px] text-muted">{t("commanders.needPoint")}</p>
    </div>
  );
}
