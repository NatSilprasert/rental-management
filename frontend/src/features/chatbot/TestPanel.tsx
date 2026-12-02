"use client";

import { CheckIcon, CopyIcon, SendHorizontalIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { formatBaht, formatDate, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { useTestChatbotMessage } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotPick, ChatbotTestResult } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { CharacterAvatar } from "./CharacterAvatar";
import { Bubble, ReplyView } from "./ReplyView";

type Exchange = { message: string; result?: ChatbotTestResult; error?: string };

/** A pretend chat: type as a tenant would and see what the bot answers, and why. */
export function TestPanel({ ready, canAnswer, bot }: { ready: boolean; canAnswer: boolean; bot: { key: string; name: string } }) {
  const { locale, t } = useI18n();
  const c = t.chatbot;
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const [message, setMessage] = useState("");
  const [chat, setChat] = useState<Exchange[]>([]);
  const [copied, setCopied] = useState<number | null>(null);
  const test = useTestChatbotMessage();
  const log = useRef<HTMLDivElement>(null);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [chat]);

  const send = async (typed = message) => {
    const text = typed.trim();
    if (!text || test.isPending) return;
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

  const roomType = (code: string) => t.rooms.type[code as keyof typeof t.rooms.type] ?? code;
  const baht = (satang: number | null) => (satang === null ? "" : formatBaht(locale, satang));
  const pct = (p: ChatbotPick) => `${Math.round(p.confidence * 100)}%`;

  /** One line saying which way the bot went. */
  const summary = (r: ChatbotTestResult) => {
    switch (r.path) {
      case "custom":
        return c.via.custom(r.customName, pct(r.custom));
      case "greeting":
        return c.via.greeting(pct(r.route));
      case "off_topic":
        return r.answerModel ? c.via.geminiOffTopic : c.via.offTopic(pct(r.route));
      case "search": {
        const rent =
          r.filterRentAbout !== null
            ? c.filter.rentAbout(baht(r.filterRentAbout))
            : r.filterRentMin !== null || r.filterRentMax !== null
              ? c.filter.rent(baht(r.filterRentMin), baht(r.filterRentMax))
              : "";
        const floor =
          r.filterFloorMin !== null || r.filterFloorMax !== null
            ? c.filter.floor(r.filterFloorMin ?? null, r.filterFloorMax ?? null)
            : "";
        const filters = [
          r.filterProject && c.filter.project(r.filterProject),
          r.filterRooms.length > 0 && c.filter.rooms(r.filterRooms.join(", ")),
          r.filterRoomType && roomType(r.filterRoomType),
          r.filterBedrooms !== null && c.filter.bedrooms(r.filterBedrooms),
          r.filterSizeSqm !== null && c.filter.size(formatNumber(locale, r.filterSizeSqm)),
          floor,
          rent,
          r.filterMoveIn && c.filter.moveIn(formatDate(locale, r.filterMoveIn)),
          r.filterRelaxed.length > 0 && c.filter.relaxed(r.filterRelaxed.map((x) => c.filter.names[x]).join(", ")),
        ].filter(Boolean) as string[];
        const note = r.reason ? ` · ${c.reason[r.reason]}` : "";
        return c.via.search(filters.length ? filters.join(" · ") : c.filter.none, r.reply.totalRooms) + note;
      }
      case "ai_answer":
        return c.via.answer(r.answerModel) + (r.reason ? ` · ${c.reason[r.reason]}` : "");
      case "goodbye":
        return c.via.greeting(pct(r.route));
      case "location":
        return r.filterProject ? c.filter.project(r.filterProject) : c.filter.none;
      case "photos":
        return c.filter.rooms(r.filterRooms.join(", "));
      case "handoff":
        return c.via.handoff(r.reason ? c.reason[r.reason] : "");
    }
  };

  const copy = async (index: number, json: string) => {
    await navigator.clipboard.writeText(json);
    setCopied(index);
    setTimeout(() => setCopied((n) => (n === index ? null : n)), 2000);
  };

  const row = (label: string, value: string, percent: string) => (
    <tr key={label}>
      <td className="pr-3 align-top text-muted-foreground">{label}</td>
      <td className="pr-3">{value || "–"}</td>
      <td className="text-right align-top tabular-nums">{percent}</td>
    </tr>
  );

  return (
    <div className="flex h-[32rem] flex-col overflow-hidden rounded-xl border bg-card xl:h-[calc(100dvh-8rem)] xl:max-h-[46rem]">
      <div className="flex items-center justify-between gap-3 border-b px-4 py-3">
        <div className="flex min-w-0 items-center gap-3">
          <CharacterAvatar personality={bot.key} className="size-10 rounded-full" />
          <div className="min-w-0">
            <h2 className="truncate text-base leading-tight font-semibold">{bot.name}</h2>
            <p className="text-xs text-muted-foreground">{c.testTitle}</p>
          </div>
        </div>
        {chat.length > 0 && (
          <Button variant="ghost" size="xs" disabled={test.isPending} onClick={() => setChat([])}>
            {c.clear}
          </Button>
        )}
      </div>

      <div ref={log} aria-live="polite" className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto bg-surface p-3">
        {chat.length === 0 && (
          <div className="m-auto flex max-w-60 flex-col gap-2 text-center text-sm text-muted-foreground">
            <CharacterAvatar personality={bot.key} className="mx-auto size-16 rounded-full" />
            <p>{ready ? c.testEmpty : c.notReady}</p>
            {ready && <p className="text-xs">{c.testText}</p>}
            {ready && !canAnswer && <p className="text-xs">{c.noAnswerer}</p>}
          </div>
        )}
        {chat.map((x, i) => (
          <div key={i} className="flex flex-col gap-2">
            <Bubble from="tenant">{x.message}</Bubble>
            {x.result ? (
              <>
                <ReplyView reply={x.result.reply} bot={bot.key} onQuickReply={i === chat.length - 1 ? (text) => void send(text) : undefined} />
                <div className="flex flex-col gap-1 text-xs text-muted-foreground">
                  <p>
                    <span className="font-semibold text-foreground">{c.path[x.result.path]}</span> · {summary(x.result)} ·{" "}
                    {formatNumber(locale, x.result.latencyMs / 1000)}
                    {c.seconds}
                  </p>
                  <details>
                    <summary className="w-fit cursor-pointer">{c.details}</summary>
                    <table className="mt-1">
                      <tbody>
                        {row(c.ask.custom, x.result.custom.value ? x.result.customName : "", pct(x.result.custom))}
                        {row(c.ask.route, c.routes[x.result.route.value as keyof typeof c.routes] ?? x.result.route.value, pct(x.result.route))}
                        {row(c.ask.also, x.result.also.value, pct(x.result.also))}
                        {row(c.ask.project, x.result.project.value, pct(x.result.project))}
                      </tbody>
                    </table>
                    <p className="mt-1">{x.result.model}</p>
                  </details>
                  {x.result.flexJson && (
                    <Button variant="outline" size="xs" className="w-fit" onClick={() => void copy(i, x.result!.flexJson)}>
                      {copied === i ? <CheckIcon /> : <CopyIcon />}
                      {copied === i ? c.copied : c.copyFlex}
                    </Button>
                  )}
                </div>
              </>
            ) : x.error ? (
              <p className="text-xs text-destructive">{x.error}</p>
            ) : (
              <p className="text-xs text-muted-foreground">{c.thinking}</p>
            )}
          </div>
        ))}
      </div>

      <form
        className="flex gap-2 border-t p-3"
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
          onChange={(e) => setMessage(e.target.value)}
        />
        <Button type="submit" size="icon-lg" aria-label={c.send} disabled={!ready || !message.trim() || test.isPending}>
          <SendHorizontalIcon />
        </Button>
      </form>
    </div>
  );
}
