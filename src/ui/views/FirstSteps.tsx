import { useT, t } from "../../i18n/i18n";
import { useGameStore } from "../../state/gameStore";
import { useUiStore, type ViewId } from "../../state/uiStore";

const STEPS: { id: string; view: ViewId }[] = [
  { id: "quest", view: "quests" },
  { id: "event", view: "quests" },
  { id: "commander", view: "commanders" },
  { id: "item", view: "commanders" },
  { id: "alliance", view: "alliance" },
  { id: "season", view: "quests" },
];

/** Which steps are done, from what the server says: one string, so that the clock's ticks don't re-render. */
const useDone = () =>
  useGameStore((s) =>
    [
      (s.game?.quests.claimed.length ?? 0) > 0,
      // Joining lasts one event only, so a claim or a later step must not undo it for good.
      !!s.game?.challenge?.joined,
      (s.game?.commanders?.length ?? 0) > 1,
      (s.game?.items?.length ?? 0) > 0,
      !!s.game?.alliance,
      (s.game?.season?.claimedFree?.length ?? 0) > 0,
    ]
      .map(Number)
      .join(""),
  );

function Step({ id, view, done }: (typeof STEPS)[number] & { done: boolean }) {
  const navigate = useUiStore((s) => s.navigate);
  const label = t(`firstSteps.step.${id}`);
  return (
    <div className="flex items-center gap-2 text-sm">
      <span className="min-w-0 flex-1">{label}</span>
      {done ? (
        <span className="text-muted">{t("firstSteps.done")}</span>
      ) : (
        <button
          className="btn !px-2"
          aria-label={t("firstSteps.goTo", { step: label })}
          onClick={() => navigate(view)}
        >
          {t("firstSteps.go")}
        </button>
      )}
    </div>
  );
}

/** A short guide to what the kingdom adds, on the quests screen. */
export function FirstSteps() {
  useT();
  const done = useDone();
  if (!done.includes("0")) return null;
  return (
    <section className="space-y-2">
      <h2 className="text-lg font-semibold">{t("firstSteps.title")}</h2>
      <ol className="space-y-1">
        {STEPS.map((step, i) => (
          <li key={step.id}>
            <Step {...step} done={done[i] === "1"} />
          </li>
        ))}
      </ol>
    </section>
  );
}

/** The guided tutorial: only the next step, on the village screen, until it is finished or hidden. */
export function GuideCard() {
  useT();
  const done = useDone();
  const show = useUiStore((s) => s.prefs.showGuide);
  const setPrefs = useUiStore((s) => s.setPrefs);
  const next = done.indexOf("0");
  if (!show || next < 0) return null;
  return (
    <section className="panel p-2 mb-3 space-y-1">
      <div className="flex items-center gap-2 text-xs text-muted">
        <span className="flex-1">
          {t("firstSteps.guide", { n: next + 1, total: STEPS.length })}
        </span>
        <button
          className="btn !px-2"
          onClick={() => setPrefs({ showGuide: false })}
        >
          {t("firstSteps.hide")}
        </button>
      </div>
      <Step {...STEPS[next]!} done={false} />
    </section>
  );
}
