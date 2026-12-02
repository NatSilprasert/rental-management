"use client";

import { ImageIcon, MapPinIcon } from "lucide-react";
import type { RoomType } from "@/features/room/roomForm";
import { formatBaht, formatDay, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import type { ChatbotReply } from "@/lib/api/generated/model";
import { CharacterAvatar } from "./CharacterAvatar";
import { cn } from "@/lib/utils";

/**
 * One message bubble as LINE draws it: round, with a small tail at the top
 * corner, the tenant's green on the right and the bot's white on the left, and
 * the time beside it, low.
 */
export function Bubble({ from, time, children }: { from: "bot" | "tenant"; time?: string; children: React.ReactNode }) {
  const sent = from === "tenant";
  return (
    <div className={cn("flex max-w-[80%] items-end gap-1.5", sent ? "flex-row-reverse self-end" : "self-start")}>
      <p
        className={cn(
          "relative rounded-[1.25rem] px-4 py-2 text-base leading-snug break-words whitespace-pre-wrap text-foreground before:absolute before:top-0 before:h-2.5 before:w-2.5",
          sent
            ? "bg-chat-sent rounded-tr-md before:-right-[5px] before:bg-chat-sent before:[clip-path:polygon(0_0,100%_0,0_100%)]"
            : "bg-card rounded-tl-md before:-left-[5px] before:bg-card before:[clip-path:polygon(0_0,100%_0,100%_100%)]",
        )}
      >
        {children}
      </p>
      {time && <span className="shrink-0 text-xs text-foreground/55">{time}</span>}
    </div>
  );
}

/**
 * What the bot would send: its message, then any rooms as cards, photos or a
 * map pin, then any buttons, beside the bot's face when there is one. A button sends its message
 * when onQuickReply is given.
 */
export function ReplyView({
  reply,
  bot,
  time,
  onQuickReply,
}: {
  reply: ChatbotReply;
  bot?: string;
  time?: string;
  onQuickReply?: (text: string) => void;
}) {
  return (
    <>
      {reply.text && (
        <div className="flex items-start gap-2">
          {bot && <CharacterAvatar personality={bot} className="size-9 rounded-full bg-card" />}
          <Bubble from="bot" time={time}>
            {reply.text}
          </Bubble>
        </div>
      )}
      {/* What follows lines up with the bubble, not the face. */}
      <div className={cn("flex min-w-0 flex-col gap-2 empty:hidden", bot && "ml-11")}>
        <Attachments reply={reply} onQuickReply={onQuickReply} />
      </div>
    </>
  );
}

function Attachments({ reply, onQuickReply }: { reply: ChatbotReply; onQuickReply?: (text: string) => void }) {
  const { locale, t } = useI18n();
  const hidden = reply.totalRooms - reply.rooms.length;

  return (
    <>
      {reply.rooms.length > 0 && (
        <ul className="flex shrink-0 snap-x gap-2 overflow-x-auto pb-1">
          {reply.rooms.map((room) => (
            <li key={room.id} className="w-44 shrink-0 snap-start overflow-hidden rounded-xl bg-card">
              <div className="flex aspect-[4/3] items-center justify-center bg-muted text-muted-foreground">
                {room.photoUrl ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img src={room.photoUrl} alt="" className="size-full object-cover" />
                ) : (
                  <ImageIcon className="size-5" />
                )}
              </div>
              <div className="flex flex-col gap-0.5 p-2.5 text-xs">
                <p className="truncate text-sm font-semibold">{room.propertyName}</p>
                <p className="truncate text-muted-foreground">
                  {[t.rooms.roomTitle(room.number), t.rooms.buildingFloor(room.building, room.floor)].filter(Boolean).join(" · ")}
                </p>
                <p className="truncate text-muted-foreground">
                  {[t.rooms.type[room.type as RoomType], room.sizeSqm !== null && t.rooms.sqm(formatNumber(locale, room.sizeSqm))]
                    .filter(Boolean)
                    .join(" · ")}
                </p>
                {room.rent !== null && (
                  <p className="text-sm font-semibold">
                    {formatBaht(locale, room.rent)}
                    <span className="text-xs text-muted-foreground">{t.rooms.perMonth}</span>
                  </p>
                )}
                {room.status === "available" ? (
                  <p>{room.availableFrom ? t.chatbot.availableFrom(formatDay(locale, room.availableFrom)) : t.rooms.status.available}</p>
                ) : (
                  <p className="font-semibold text-destructive">{t.rooms.status[room.status]}</p>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
      {reply.photos.length > 0 && (
        <ul className="flex shrink-0 snap-x gap-2 overflow-x-auto pb-1">
          {reply.photos.map((url) => (
            <li key={url} className="size-32 shrink-0 snap-start overflow-hidden rounded-xl border bg-muted">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={url} alt="" className="size-full object-cover" />
            </li>
          ))}
        </ul>
      )}
      {reply.location && (
        <a
          href={`https://www.google.com/maps?q=${reply.location.latitude},${reply.location.longitude}`}
          target="_blank"
          rel="noreferrer"
          className="flex w-60 items-start gap-2 self-start rounded-xl bg-card p-3 text-xs hover:bg-accent"
        >
          <MapPinIcon className="mt-0.5 size-4 shrink-0 text-primary" />
          <span className="flex min-w-0 flex-col gap-0.5">
            <span className="truncate text-sm font-semibold">{reply.location.title}</span>
            {reply.location.address && <span className="text-muted-foreground">{reply.location.address}</span>}
            <span className="text-primary">{t.chatbot.openMap}</span>
          </span>
        </a>
      )}
      {hidden > 0 && <p className="text-xs text-foreground/70">{t.chatbot.moreRooms(hidden)}</p>}
      {reply.quickReplies.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {reply.quickReplies.map((q) => (
            <button
              key={q.text}
              type="button"
              disabled={!onQuickReply}
              onClick={() => onQuickReply?.(q.text)}
              className="rounded-full bg-card px-3 py-1.5 text-xs text-primary enabled:hover:bg-accent disabled:opacity-60"
            >
              {q.label}
            </button>
          ))}
        </div>
      )}
    </>
  );
}
