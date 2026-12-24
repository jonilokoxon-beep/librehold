import { useEffect, useRef, useState } from "react";
import { HUMAN_ID } from "../../engine/types";
import { useT, t } from "../../i18n/i18n";
import { useGameStore } from "../../state/gameStore";

export function AllianceChat({
  allianceId,
  canModerate,
  muted,
}: {
  allianceId: string;
  canModerate: boolean;
  muted: boolean;
}) {
  useT();
  const messages = useGameStore((s) => s.chat);
  const load = useGameStore((s) => s.loadChat);
  const send = useGameStore((s) => s.sendChat);
  const remove = useGameStore((s) => s.deleteChat);
  const report = useGameStore((s) => s.reportChat);
  const [reported, setReported] = useState<number[]>([]);
  const [text, setText] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const list = useRef<HTMLUListElement>(null);

  useEffect(() => {
    void load();
  }, [allianceId, load]);
  // Keep the newest message in view.
  useEffect(() => {
    if (list.current) list.current.scrollTop = list.current.scrollHeight;
  }, [messages]);

  return (
    <div className="empire-alliance-panel space-y-2">
      <h3 className="font-semibold">{t("chat.title")}</h3>
      <p className="text-xs text-muted">{t("chat.rules")}</p>
      {messages.length === 0 ? (
        <p className="text-xs text-muted">{t("chat.empty")}</p>
      ) : (
        <ul ref={list} className="max-h-72 overflow-y-auto space-y-2">
          {messages.map((m) => (
            <li key={m.id} className="flex items-start gap-2 text-xs">
              <p className="min-w-0 flex-1 break-words">
                <strong>{m.senderName}</strong>{" "}
                <time className="text-muted">
                  {new Date(m.at).toLocaleTimeString(undefined, {
                    hour: "2-digit",
                    minute: "2-digit",
                  })}
                </time>
                <br />
                {m.text}
              </p>
              {m.senderId !== HUMAN_ID &&
                (reported.includes(m.id) ? (
                  <span className="text-muted">{t("chat.reported")}</span>
                ) : (
                  <button
                    className="btn !px-2 !text-[10px]"
                    aria-label={t("chat.reportOf", { name: m.senderName })}
                    onClick={async () => {
                      const failed = await report(m.id);
                      setError(failed);
                      if (!failed) setReported((ids) => [...ids, m.id]);
                    }}
                  >
                    {t("chat.report")}
                  </button>
                ))}
              {(canModerate || m.senderId === HUMAN_ID) && (
                <button
                  className="btn !px-2 !text-[10px]"
                  aria-label={t("chat.deleteOf", { name: m.senderName })}
                  onClick={async () => setError(await remove(m.id))}
                >
                  {t("chat.delete")}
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
      {muted ? (
        <p className="text-xs text-bad">{t("chat.muted")}</p>
      ) : (
        <form
          className="flex gap-2"
          onSubmit={async (e) => {
            e.preventDefault();
            if (!text.trim() || busy) return;
            setBusy(true);
            const failed = await send(text);
            setError(failed);
            if (!failed) setText("");
            setBusy(false);
          }}
        >
          <input
            className="min-w-0 w-0 flex-1 px-3 py-2"
            aria-label={t("chat.write")}
            maxLength={300}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
          <button className="btn" type="submit" disabled={busy || !text.trim()}>
            {t("chat.send")}
          </button>
        </form>
      )}
    </div>
  );
}
