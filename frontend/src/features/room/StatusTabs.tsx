"use client";

import { useI18n } from "@/i18n/I18nProvider";
import { formatNumber } from "@/i18n/format";
import type { Room } from "@/lib/api/generated/model";
import { cn } from "@/lib/utils";
import { ALL } from "./roomFilters";
import { ROOM_STATUSES, type RoomStatus } from "./roomForm";

export type StatusTab = RoomStatus | typeof ALL;

/** One tab per status with how many of `rooms` have it. */
export function StatusTabs({ rooms, value, onChange }: { rooms: Room[]; value: StatusTab; onChange: (tab: StatusTab) => void }) {
  const { locale, t } = useI18n();
  const tabs: StatusTab[] = [ALL, ...ROOM_STATUSES];

  return (
    <div role="group" aria-label={t.rooms.columns.status} className="flex min-w-0 gap-5 overflow-x-auto">
      {tabs.map((tab) => {
        const selected = tab === value;
        const count = tab === ALL ? rooms.length : rooms.filter((r) => r.status === tab).length;
        return (
          <button
            key={tab}
            type="button"
            aria-pressed={selected}
            onClick={() => onChange(tab)}
            className={cn(
              "flex shrink-0 items-center gap-2 border-b-2 border-transparent pt-1 pb-3 text-base font-semibold whitespace-nowrap text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset",
              selected && "border-primary text-foreground",
            )}
          >
            {tab === ALL ? t.rooms.allRooms : t.rooms.status[tab]}
            <span
              className={cn(
                "min-w-7 rounded-full bg-muted px-2 text-center text-xs leading-5",
                selected ? "bg-secondary text-secondary-foreground" : "text-muted-foreground",
              )}
            >
              {formatNumber(locale, count)}
            </span>
          </button>
        );
      })}
    </div>
  );
}
