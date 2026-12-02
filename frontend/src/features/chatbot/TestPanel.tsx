"use client";

import { CheckIcon, ChevronDownIcon, CopyIcon, RotateCcwIcon, SendHorizontalIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { formatBaht, formatDate, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { useTestChatbotMessage } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotTestResult } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { CharacterAvatar } from "./CharacterAvatar";
import { Bubble, ReplyView } from "./ReplyView";

type Exchange = { message: string; result?: ChatbotTestResult; error?: string };

/** A pretend chat: type as a tenant would and see what the bot answers, and how it decided. */
export function TestPanel({ ready, bot }: { ready: boolean; bot: { key: string; name: string } }) {
  const { t } = useI18n();
  const c = t.chatbot;
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const [message, setMessage] = useState("");
  const [chat, setChat] = useState<Exchange[]>([]);
  const test = useTestChatbotMessage();
  const log = useRef<HTMLDivElement>(null);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight, behavior: "smooth" });
  }, [chat]);

  const send = async (typed = message) => {
    const text = typed.trim();
    if (!text || test.isPending || !ready) return;
    if (typed === message) setMessage("");
    // The bot remembers the chat so far, as it would from the real conversation.
    const history = chat.flatMap((x) => [
      { role: "tenant" as const, text: x.message },
      ...(x.result ? [{ role: "bot" as const, text: x.result.reply.text }] : []),
    ]);
    setChat((list) => [...list, { message: text }]);
    let answer: Partial<Exchange>;
    try {
      answer = { result: await test.mutateAsync({ wid: workspace.id, data: { message: text, history } }) };
    } catch (e) {
      answer = { error: errorMessage(e) };
    }
    setChat((list) => list.map((x, i) => (i === list.length - 1 ? { ...x, ...answer } : x)));
  };

  return (
    <div className="flex h-[36rem] flex-col overflow-hidden rounded-3xl border bg-card shadow-sm xl:h-[calc(100dvh-10rem)] xl:max-h-[52rem]">
      <div className="flex items-center justify-between gap-3 border-b px-4 py-3">
        <div className="flex min-w-0 items-center gap-3">
          <span className="relative">
            <CharacterAvatar personality={bot.key} className="size-10 rounded-full bg-secondary" />
            <span
              className={cn("absolute right-0 bottom-0 size-2.5 rounded-full ring-2 ring-card", ready ? "bg-primary" : "bg-border")}
              aria-hidden
            />
          </span>
          <div className="min-w-0">
            <h2 className="truncate text-base leading-tight font-semibold">{bot.name}</h2>
            <p className="text-xs text-muted-foreground">{c.testTitle}</p>
          </div>
        </div>
        {chat.length > 0 && (
          <Button variant="ghost" size="xs" disabled={test.isPending} onClick={() => setChat([])}>
            <RotateCcwIcon />
            {c.clear}
          </Button>
        )}
      </div>

      <div ref={log} aria-live="polite" className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto bg-surface px-3 py-4">
        {chat.length === 0 && (
          <div className="m-auto flex max-w-72 flex-col items-center gap-3 text-center">
            <CharacterAvatar personality={bot.key} className="size-20 rounded-full bg-secondary" />
            <p className="text-sm font-medium">{ready ? c.testEmpty : c.notReady}</p>
            {ready && (
              <>
                <div className="flex flex-wrap justify-center gap-1.5">
                  {c.suggestions.map((q) => (
                    <button
                      key={q}
                      type="button"
                      onClick={() => void send(q)}
                      className="rounded-full border bg-card px-3 py-1 text-xs hover:border-primary hover:text-primary"
                    >
                      {q}
                    </button>
                  ))}
                </div>
                <p className="text-xs text-muted-foreground">{c.testText}</p>
              </>
            )}
          </div>
        )}
        {chat.map((x, i) => (
          <div key={i} className="flex flex-col gap-2">
            <Bubble from="tenant">{x.message}</Bubble>
            {x.result ? (
              <>
                <ReplyView reply={x.result.reply} bot={bot.key} onQuickReply={i === chat.length - 1 ? (text) => void send(text) : undefined} />
                <Trace result={x.result} />
              </>
            ) : x.error ? (
              <p className="text-xs text-destructive">{x.error}</p>
            ) : (
              <Typing bot={bot.key} />
            )}
          </div>
        ))}
      </div>

      <form
        className="flex items-center gap-2 border-t p-3"
        onSubmit={(e) => {
          e.preventDefault();
          void send();
        }}
      >
        <Input
          aria-label={c.messageLabel}
          placeholder={c.messagePlaceholder}
          maxLength={500}
          value={message}
          disabled={!ready}
          className="rounded-full"
          onChange={(e) => setMessage(e.target.value)}
        />
        <Button type="submit" size="icon-lg" aria-label={c.send} disabled={!ready || !message.trim() || test.isPending}>
          <SendHorizontalIcon />
        </Button>
      </form>
    </div>
  );
}

/** The bot's dots while it answers. */
function Typing({ bot }: { bot: string }) {
  const { t } = useI18n();
  return (
    <div className="flex items-end gap-2" role="status" aria-label={t.chatbot.thinking}>
      <CharacterAvatar personality={bot} className="size-7 rounded-full" />
      <span className="flex gap-1 rounded-2xl rounded-bl-sm border bg-card px-3 py-3">
        {[0, 150, 300].map((delay) => (
          <span key={delay} className="size-1.5 animate-bounce rounded-full bg-muted-foreground" style={{ animationDelay: `${delay}ms` }} />
        ))}
      </span>
    </div>
  );
}

/** Under each answer: what the bot did, at a glance; and how the AI decided, when opened. */
function Trace({ result: r }: { result: ChatbotTestResult }) {
  const { locale, t } = useI18n();
  const c = t.chatbot;
  const [open, setOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const number = (n: number) => formatNumber(locale, n);
  const baht = (satang: number | null) => (satang === null ? "" : formatBaht(locale, satang));

  const filters = [
    r.filterProperty && c.filter.property(r.filterProperty),
    r.filterExceptProperty && c.filter.except(r.filterExceptProperty),
    r.filterRooms.length > 0 && c.filter.rooms(r.filterRooms.join(", ")),
    r.filterRoomType && t.rooms.type[r.filterRoomType as keyof typeof t.rooms.type],
    r.filterBedrooms !== null && c.filter.bedrooms(r.filterBedrooms),
    r.filterSizeSqm !== null && c.filter.size(number(r.filterSizeSqm)),
    (r.filterFloorMin !== null || r.filterFloorMax !== null) && c.filter.floor(r.filterFloorMin, r.filterFloorMax),
    r.filterRentAbout !== null
      ? c.filter.rentAbout(baht(r.filterRentAbout))
      : (r.filterRentMin !== null || r.filterRentMax !== null) && c.filter.rent(baht(r.filterRentMin), baht(r.filterRentMax)),
    r.filterMoveIn && c.filter.moveIn(formatDate(locale, r.filterMoveIn)),
    r.filterRelaxed.length > 0 && c.filter.relaxed(r.filterRelaxed.map((x) => c.filter.names[x]).join(", ")),
  ].filter(Boolean) as string[];

  const copy = async () => {
    await navigator.clipboard.writeText(r.flexJson);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const row = (label: string, value: string) => (
    <div className="flex gap-3">
      <dt className="w-24 shrink-0 text-muted-foreground">{label}</dt>
      <dd className="min-w-0 break-words">{value}</dd>
    </div>
  );

  return (
    <div className="ml-9 flex flex-col gap-1.5 text-xs">
      <div className="flex flex-wrap items-center gap-1.5">
        <span
          className={cn(
            "rounded-full px-2 py-0.5 font-medium",
            r.action === "handoff" ? "bg-warning text-warning-foreground" : "bg-secondary text-secondary-foreground",
          )}
        >
          {c.action[r.action]}
        </span>
        {r.reason && <span className="text-muted-foreground">{c.reason[r.reason]}</span>}
        <span className="text-muted-foreground tabular-nums">
          {number(r.latencyMs / 1000)}
          {c.seconds}
        </span>
        <button
          type="button"
          aria-expanded={open}
          onClick={() => setOpen((o) => !o)}
          className="ml-auto flex items-center gap-0.5 text-muted-foreground hover:text-foreground"
        >
          {c.trace}
          <ChevronDownIcon className={cn("size-3.5 transition-transform", open && "rotate-180")} />
        </button>
      </div>
      {open && (
        <div className="flex flex-col gap-2 rounded-xl border bg-card p-3">
          <dl className="flex flex-col gap-1">
            {row(c.planned, c.action[r.planAction as keyof typeof c.action] ?? r.planAction)}
            {row(c.filter.title, filters.length ? filters.join(" · ") : c.filter.none)}
            {r.needRooms.length > 0 && row(c.looked, r.needRooms.join(", "))}
            {row(c.language, r.lang || "–")}
            {row(c.model, `${r.model || "–"} · ${c.rounds(r.rounds)} · ${c.tokens(number(r.inputTokens), number(r.outputTokens))}`)}
          </dl>
          {r.flexJson && (
            <Button variant="outline" size="xs" className="w-fit" onClick={() => void copy()}>
              {copied ? <CheckIcon /> : <CopyIcon />}
              {copied ? c.copied : c.copyFlex}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
