import { useT, t } from "../../i18n/i18n";
import { useGameStore } from "../../state/gameStore";
import { useUiStore, type ViewId } from "../../state/uiStore";

/** A short guide to what the kingdom adds, ticked off from what the server says. */
export function FirstSteps() {
  useT();
  // One string, so that the clock's ticks don't re-render the list.
  const done = useGameStore((s) =>
    [
      (s.game?.commanders?.length ?? 0) > 1,
      (s.game?.items?.length ?? 0) > 0,
      !!s.game?.alliance,
      (s.game?.season?.claimedFree?.length ?? 0) > 0,
    ]
      .map(Number)
      .join(""),
  );
  const navigate = useUiStore((s) => s.navigate);
  const steps: { id: string; view?: ViewId }[] = [
    { id: "commander", view: "commanders" },
    { id: "item", view: "commanders" },
    { id: "alliance", view: "alliance" },
    { id: "season" }, // on this screen
  ];
  if (!done.includes("0")) return null;
  return (
    <section className="space-y-2">
      <h2 className="text-lg font-semibold">{t("firstSteps.title")}</h2>
      <ol className="space-y-1">
        {steps.map((step, i) => {
          const label = t(`firstSteps.step.${step.id}`);
          return (
            <li key={step.id} className="flex items-center gap-2 text-sm">
              <span className="min-w-0 flex-1">{label}</span>
              {done[i] === "1" ? (
                <span className="text-muted">{t("firstSteps.done")}</span>
              ) : (
                step.view && (
                  <button
                    className="btn !px-2"
                    aria-label={t("firstSteps.goTo", { step: label })}
                    onClick={() => navigate(step.view!)}
                  >
                    {t("firstSteps.go")}
                  </button>
                )
              )}
            </li>
          );
        })}
      </ol>
    </section>
  );
}
