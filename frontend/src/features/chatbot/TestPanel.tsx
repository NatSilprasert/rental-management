"use client";

import { ChevronLeftIcon, MenuIcon, MicIcon, PhoneIcon, PlusIcon, RotateCcwIcon, SearchIcon, SendHorizontalIcon, SmileIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { formatTime } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { useTestChatbotMessage } from "@/lib/api/generated/chatbot/chatbot";
import type { ChatbotTestResult } from "@/lib/api/generated/model";
import { useErrorMessage } from "@/lib/errors";
import { cn } from "@/lib/utils";
import { CharacterAvatar } from "./CharacterAvatar";
import { Bubble, ReplyView } from "./ReplyView";

type Exchange = { message: string; sentAt: Date; result?: ChatbotTestResult; answeredAt?: Date; error?: string };

type Bot = { key: string; name: string };

/** The pretend chat's state, kept by the page so it lasts while the window is closed. */
export function useTestChat(ready: boolean, bot: Bot) {
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const [message, setMessage] = useState("");
  const [chat, setChat] = useState<Exchange[]>([]);
  const test = useTestChatbotMessage();

  const send = async (typed = message) => {
    const text = typed.trim();
    if (!text || test.isPending || !ready) return;
    if (typed === message) setMessage("");
    // The bot remembers the chat so far, as it would from the real conversation.
    const history = chat.flatMap((x) => [
      { role: "tenant" as const, text: x.message },
      ...(x.result ? [{ role: "bot" as const, text: x.result.reply.text }] : []),
    ]);
    setChat((list) => [...list, { message: text, sentAt: new Date() }]);
    let answer: Partial<Exchange>;
    try {
      answer = { result: await test.mutateAsync({ wid: workspace.id, data: { message: text, history } }), answeredAt: new Date() };
    } catch (e) {
      answer = { error: errorMessage(e) };
    }
    setChat((list) => list.map((x, i) => (i === list.length - 1 ? { ...x, ...answer } : x)));
  };

  return { ready, bot, message, setMessage, chat, send, pending: test.isPending, clear: () => setChat([]) };
}

export type TestChat = ReturnType<typeof useTestChat>;

/** The title of the chat, and the way to start it over. */
function Caption({ chat }: { chat: TestChat }) {
  const { t } = useI18n();
  return (
    <div className="flex min-h-8 items-center justify-between gap-2">
      <h2 className="text-lg font-semibold">{t.chatbot.testTitle}</h2>
      {chat.chat.length > 0 && (
        <Button variant="ghost" size="xs" disabled={chat.pending} onClick={chat.clear}>
          <RotateCcwIcon />
          {t.chatbot.clear}
        </Button>
      )}
    </div>
  );
}

/** Beside the settings on wide screens; narrower ones open it from a button. */
export function TestPanel({ chat }: { chat: TestChat }) {
  return (
    <div className="hidden flex-col gap-2 xl:flex">
      <Caption chat={chat} />
      <ChatFrame chat={chat} className="h-[calc(100dvh-12rem)] max-h-[50rem]" />
    </div>
  );
}

/** The chat in a window, for screens too narrow for it to sit beside the settings. */
export function TestDialog({ chat, open, onOpenChange }: { chat: TestChat; open: boolean; onOpenChange: (open: boolean) => void }) {
  const { t } = useI18n();
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {/* The window is the chat itself, with no frame around it. */}
      <DialogContent
        showCloseButton={false}
        className="h-[min(40rem,calc(100dvh-3rem))] gap-0 overflow-hidden rounded-3xl bg-chat p-0 ring-0 sm:max-w-sm sm:p-0"
      >
        <DialogTitle className="sr-only">{t.chatbot.testTitle}</DialogTitle>
        <DialogDescription className="sr-only">{t.chatbot.testText}</DialogDescription>
        <ChatFrame chat={chat} className="h-full rounded-none border-0" closes />
      </DialogContent>
    </Dialog>
  );
}

/**
 * A pretend LINE chat: type as a tenant would and see what the bot answers.
 * Drawn like the LINE app, so what's seen here is what a customer sees. In a
 * window, its back arrow closes it and the menu icon starts the chat over;
 * otherwise the bar's icons are for show.
 */
function ChatFrame({ chat: tc, className, closes }: { chat: TestChat; className?: string; closes?: boolean }) {
  const { locale, t } = useI18n();
  const c = t.chatbot;
  const { bot, ready, chat, message, setMessage, send } = tc;
  const log = useRef<HTMLDivElement>(null);
  const time = (at: Date) => formatTime(locale, at);

  useEffect(() => {
    log.current?.scrollTo({ top: log.current.scrollHeight, behavior: "smooth" });
  }, [chat]);

  return (
    <div className={cn("flex flex-col overflow-hidden rounded-3xl border bg-chat", className)}>
        {/* The top bar of a LINE chat. Only the name is real. */}
        <div className="flex items-center gap-3 px-3 pt-4 pb-3">
          {closes ? (
            <DialogClose render={<button type="button" aria-label={t.common.close} className="-m-1 rounded-full p-1 outline-none focus-visible:ring-3 focus-visible:ring-ring/50" />}>
              <ChevronLeftIcon className="size-6 shrink-0" strokeWidth={1.5} />
            </DialogClose>
          ) : (
            <ChevronLeftIcon className="size-6 shrink-0" strokeWidth={1.5} aria-hidden />
          )}
          <p className="min-w-0 flex-1 truncate text-lg font-bold">{bot.name}</p>
          <SearchIcon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
          <PhoneIcon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
          {closes && chat.length > 0 ? (
            <button
              type="button"
              aria-label={c.clear}
              disabled={tc.pending}
              onClick={tc.clear}
              className="-m-1 rounded-full p-1 outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"
            >
              <RotateCcwIcon className="size-5 shrink-0" strokeWidth={1.5} />
            </button>
          ) : (
            <MenuIcon className="size-5 shrink-0" strokeWidth={1.5} aria-hidden />
          )}
        </div>

        <div className="relative min-h-0 flex-1">
          {/* LINE's soft cloud in the backdrop. */}
          <div className="pointer-events-none absolute -bottom-6 -left-16 h-40 w-72 rounded-full bg-card/10 blur-2xl" aria-hidden />
          <div ref={log} aria-live="polite" className="relative flex h-full flex-col gap-4 overflow-y-auto px-2 pt-1 pb-4">
            {chat.length === 0 ? (
              <div className="m-auto flex max-w-64 flex-col items-center gap-3 text-center">
                <CharacterAvatar personality={bot.key} className="size-20 rounded-full bg-card" />
                <p className="text-sm font-medium">{ready ? c.testEmpty : c.notReady}</p>
                {ready && (
                  <>
                    <div className="flex flex-wrap justify-center gap-1.5">
                      {c.suggestions.map((q) => (
                        <button key={q} type="button" onClick={() => void send(q)} className="rounded-full bg-card px-3 py-1.5 text-xs hover:text-primary">
                          {q}
                        </button>
                      ))}
                    </div>
                    <p className="text-xs text-foreground/70">{c.testText}</p>
                  </>
                )}
              </div>
            ) : (
              <>
                <p className="mx-auto rounded-full bg-foreground/30 px-3 py-0.5 text-xs text-card">{c.today}</p>
                {chat.map((x, i) => (
                  <div key={i} className="flex flex-col gap-2">
                    <Bubble from="tenant" time={time(x.sentAt)}>
                      {x.message}
                    </Bubble>
                    {x.result ? (
                      <ReplyView
                        reply={x.result.reply}
                        bot={bot.key}
                        time={x.answeredAt && time(x.answeredAt)}
                        onQuickReply={i === chat.length - 1 ? (text) => void send(text) : undefined}
                      />
                    ) : x.error ? (
                      <p className="mx-2 rounded-xl bg-card px-3 py-2 text-xs text-destructive">{x.error}</p>
                    ) : (
                      <Typing bot={bot.key} />
                    )}
                  </div>
                ))}
              </>
            )}
          </div>
        </div>

        {/* The bar of a LINE chat to type in: the plus and the mic are for show. */}
        <form
          className="flex items-center gap-2 bg-card px-3 py-2.5"
          onSubmit={(e) => {
            e.preventDefault();
            void send();
          }}
        >
          <PlusIcon className="size-6 shrink-0 text-muted-foreground" strokeWidth={1.5} aria-hidden />
          <div className="flex h-10 min-w-0 flex-1 items-center rounded-full bg-muted px-4">
            <input
              aria-label={c.messageLabel}
              placeholder={c.messagePlaceholder}
              maxLength={500}
              value={message}
              disabled={!ready}
              className="min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-muted-foreground"
              onChange={(e) => setMessage(e.target.value)}
            />
            <SmileIcon className="size-5 shrink-0 text-muted-foreground" strokeWidth={1.5} aria-hidden />
          </div>
          {message.trim() ? (
            <button
              type="submit"
              aria-label={c.send}
              disabled={!ready || tc.pending}
              className="flex size-8 shrink-0 items-center justify-center text-primary outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:opacity-50"
            >
              <SendHorizontalIcon className="size-6" strokeWidth={1.5} />
            </button>
          ) : (
            <MicIcon className="size-6 shrink-0 text-muted-foreground" strokeWidth={1.5} aria-hidden />
          )}
        </form>
    </div>
  );
}

/** The bot's dots while it answers. */
function Typing({ bot }: { bot: string }) {
  const { t } = useI18n();
  return (
    <div className="flex items-start gap-2" role="status" aria-label={t.chatbot.thinking}>
      <CharacterAvatar personality={bot} className="size-9 rounded-full bg-card" />
      <span className="flex gap-1 rounded-[1.25rem] bg-card px-4 py-3.5">
        {[0, 150, 300].map((delay) => (
          <span key={delay} className="size-1.5 animate-bounce rounded-full bg-muted-foreground" style={{ animationDelay: `${delay}ms` }} />
        ))}
      </span>
    </div>
  );
}
