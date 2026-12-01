"use client";

import { ImageIcon } from "lucide-react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { formatBaht, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { Link } from "@/i18n/navigation";
import type { Room } from "@/lib/api/generated/model";
import { RoomStatusMenu } from "./status";

/** Rooms in a card; each row opens the room. */
export function RoomsTable({ rooms }: { rooms: Room[] }) {
  const { locale, t } = useI18n();
  const { workspace } = useWorkspace();
  const c = t.rooms.columns;

  return (
    <div className="overflow-hidden rounded-xl border bg-card">
      <Table className="text-base">
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            <TableHead className="pl-4 sm:pl-8">{c.room}</TableHead>
            <TableHead className="max-md:hidden">{c.project}</TableHead>
            <TableHead className="max-sm:hidden">{c.type}</TableHead>
            <TableHead className="max-lg:hidden">{c.size}</TableHead>
            <TableHead className="max-sm:hidden">{c.rent}</TableHead>
            <TableHead className="pr-4 sm:pr-8">{c.status}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rooms.map((room) => {
            const place = t.rooms.buildingFloor(room.building, room.floor);
            return (
              <TableRow key={room.id} className="relative">
                <TableCell className="py-3 pl-4 sm:pl-8">
                  <div className="flex items-center gap-3">
                    <div className="flex h-10 w-14 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted text-muted-foreground">
                      {room.photos[0] ? (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img src={room.photos[0].url} alt="" loading="lazy" className="size-full object-cover" />
                      ) : (
                        <ImageIcon className="size-4" />
                      )}
                    </div>
                    <div className="min-w-0">
                      <Link
                        href={`/w/${workspace.id}/rooms/${room.id}`}
                        className="font-semibold outline-none after:absolute after:inset-0 focus-visible:after:ring-3 focus-visible:after:ring-ring/50 focus-visible:after:ring-inset"
                      >
                        {room.number}
                      </Link>
                      <p className="text-sm text-muted-foreground">
                        <span className="md:hidden">{[room.projectName, place].filter(Boolean).join(" · ")}</span>
                        <span className="max-md:hidden">{place}</span>
                      </p>
                    </div>
                  </div>
                </TableCell>
                <TableCell className="max-w-64 truncate max-md:hidden">{room.projectName}</TableCell>
                <TableCell className="max-sm:hidden">{t.rooms.type[room.type]}</TableCell>
                <TableCell className="max-lg:hidden">
                  {room.sizeSqm !== null ? t.rooms.sqm(formatNumber(locale, room.sizeSqm)) : "–"}
                </TableCell>
                <TableCell className="max-sm:hidden">
                  {room.rent !== null ? (
                    <>
                      {formatBaht(locale, room.rent)}
                      <span className="text-sm text-muted-foreground">{t.rooms.perMonth}</span>
                    </>
                  ) : (
                    "–"
                  )}
                </TableCell>
                <TableCell className="pr-4 sm:pr-8">
                  {/* Above the row's link, so it opens its own menu. */}
                  <div className="relative z-10 w-fit">
                    <RoomStatusMenu room={room} />
                  </div>
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
    </div>
  );
}

/** A card with a title, one line and an optional action, for lists with nothing in them. */
export function EmptyState({ title, text, action }: { title: string; text: string; action?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-1 rounded-xl border bg-card px-4 py-10 text-center sm:px-8">
      <p className="text-xl font-semibold">{title}</p>
      <p className="text-base text-muted-foreground">{text}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}
