"use client";

import { ImageIcon, MapPinIcon } from "lucide-react";
import type { RoomType } from "@/features/room/roomForm";
import { formatBaht, formatDay, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import type { ChatbotReply } from "@/lib/api/generated/model";
import { CharacterAvatar } from "./CharacterAvatar";
import { cn } from "@/lib/utils";

/** One message bubble; the bot's sit on the left, the tenant's on the right. */
export function Bubble({ from, children }: { from: "bot" | "tenant"; children: React.ReactNode }) {
  return (
    <p
      className={cn(
        "max-w-[85%] rounded-2xl px-3 py-2 text-sm break-words whitespace-pre-wrap",
        from === "tenant" ? "self-end rounded-br-sm bg-primary text-primary-foreground" : "self-start rounded-bl-sm border bg-card",
      )}
    >
      {children}
    </p>
  );
}

/**
 * What the bot would send: its message, then any rooms as cards, photos or a
 * map pin, then any buttons, beside the bot's face when there is one. A button sends its message
 * when onQuickReply is given.
 */
export function ReplyView({ reply, bot, onQuickReply }: { reply: ChatbotReply; bot?: string; onQuickReply?: (text: string) => void }) {
  const { locale, t } = useI18n();
  const hidden = reply.totalRooms - reply.rooms.length;

  return (
    <>
      {reply.text && (
        <div className="flex items-end gap-2">
          {bot && <CharacterAvatar personality={bot} className="size-7 rounded-full" />}
          <Bubble from="bot">{reply.text}</Bubble>
        </div>
      )}
      {reply.rooms.length > 0 && (
        <ul className="flex shrink-0 snap-x gap-2 overflow-x-auto pb-1">
          {reply.rooms.map((room) => (
            <li key={room.id} className="w-44 shrink-0 snap-start overflow-hidden rounded-xl border bg-card">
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
          className="flex w-60 items-start gap-2 self-start rounded-xl border bg-card p-3 text-xs hover:bg-accent"
        >
          <MapPinIcon className="mt-0.5 size-4 shrink-0 text-primary" />
          <span className="flex min-w-0 flex-col gap-0.5">
            <span className="truncate text-sm font-semibold">{reply.location.title}</span>
            {reply.location.address && <span className="text-muted-foreground">{reply.location.address}</span>}
            <span className="text-primary">{t.chatbot.openMap}</span>
          </span>
        </a>
      )}
      {hidden > 0 && <p className="text-xs text-muted-foreground">{t.chatbot.moreRooms(hidden)}</p>}
      {reply.quickReplies.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {reply.quickReplies.map((q) => (
            <button
              key={q.text}
              type="button"
              disabled={!onQuickReply}
              onClick={() => onQuickReply?.(q.text)}
              className="rounded-full border bg-card px-3 py-1 text-xs text-primary enabled:hover:bg-accent disabled:opacity-60"
            >
              {q.label}
            </button>
          ))}
        </div>
      )}
    </>
  );
}
