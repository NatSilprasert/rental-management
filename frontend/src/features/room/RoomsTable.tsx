"use client";

import { ImageIcon } from "lucide-react";
import { useState } from "react";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { formatBaht, formatNumber } from "@/i18n/format";
import { useI18n } from "@/i18n/I18nProvider";
import { Link } from "@/i18n/navigation";
import type { Room } from "@/lib/api/generated/model";
import { DeleteRoomDialog } from "./DeleteRoomDialog";
import { RoomActions } from "./RoomActions";
import { RoomStatusMenu } from "./status";

/** One row per room under a tinted header; each row opens the room. */
export function RoomsTable({ rooms }: { rooms: Room[] }) {
  const { locale, t } = useI18n();
  const { workspace } = useWorkspace();
  const c = t.rooms.columns;
  // Kept after the dialog closes, so its text doesn't vanish while it fades.
  const [deleting, setDeleting] = useState<Room | null>(null);
  const [confirming, setConfirming] = useState(false);

  const rentOf = (room: Room) =>
    room.rent !== null ? (
      <>
        {formatBaht(locale, room.rent)}
        <span className="text-xs text-muted-foreground">{t.rooms.perMonth}</span>
      </>
    ) : (
      "–"
    );

  return (
    <>
      <Table className="text-base">
        <TableHeader className="bg-secondary/60 [&_tr]:border-0">
          <TableRow className="hover:bg-transparent [&>th]:h-11 [&>th]:px-3 [&>th]:font-semibold [&>th:first-child]:rounded-l-lg [&>th:last-child]:rounded-r-lg">
            <TableHead>{c.project}</TableHead>
            <TableHead className="max-md:hidden">{c.room}</TableHead>
            <TableHead className="max-lg:hidden">{c.type}</TableHead>
            <TableHead className="max-xl:hidden">{c.size}</TableHead>
            <TableHead className="max-md:hidden">{c.rent}</TableHead>
            <TableHead className="max-sm:hidden">{c.status}</TableHead>
            <TableHead className="text-right">
              <span className="max-sm:sr-only">{c.actions}</span>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rooms.map((room) => {
            const place = t.rooms.buildingFloor(room.building, room.floor);
            return (
              <TableRow key={room.id} className="relative [&>td]:px-3 [&>td]:py-3">
                {/* Takes the width the other columns leave, cutting long names short. */}
                <TableCell className="w-full max-w-0 sm:min-w-52">
                  <div className="flex items-center gap-3">
                    <div className="flex h-14 w-18 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted text-muted-foreground max-sm:hidden">
                      {room.photos[0] ? (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img src={room.photos[0].url} alt="" loading="lazy" className="size-full object-cover" />
                      ) : (
                        <ImageIcon className="size-5" />
                      )}
                    </div>
                    <div className="min-w-0">
                      <Link
                        href={`/w/${workspace.id}/rooms/${room.id}`}
                        className="block truncate font-semibold outline-none after:absolute after:inset-0 focus-visible:after:ring-3 focus-visible:after:ring-ring/50 focus-visible:after:ring-inset"
                      >
                        {room.projectName}
                      </Link>
                      <p className="truncate text-xs text-muted-foreground max-md:hidden">{room.address || "–"}</p>
                      {/* Narrow screens drop the room and rent columns, so say them here. */}
                      <p className="truncate text-xs text-muted-foreground md:hidden">
                        {[t.rooms.roomTitle(room.number), place].filter(Boolean).join(" · ")}
                      </p>
                      <p className="text-sm md:hidden">{rentOf(room)}</p>
                      {/* Phones have no room for a status column either. Above the row's link. */}
                      <div className="relative z-10 mt-1 w-fit sm:hidden">
                        <RoomStatusMenu room={room} />
                      </div>
                    </div>
                  </div>
                </TableCell>
                <TableCell className="max-md:hidden">
                  <p className="font-semibold">{room.number}</p>
                  <p className="text-xs text-muted-foreground">{place}</p>
                </TableCell>
                <TableCell className="max-lg:hidden">{t.rooms.type[room.type]}</TableCell>
                <TableCell className="max-xl:hidden">
                  {room.sizeSqm !== null ? t.rooms.sqm(formatNumber(locale, room.sizeSqm)) : "–"}
                </TableCell>
                <TableCell className="max-md:hidden">{rentOf(room)}</TableCell>
                <TableCell className="max-sm:hidden">
                  {/* Above the row's link, so it opens its own menu. */}
                  <div className="relative z-10 w-fit">
                    <RoomStatusMenu room={room} />
                  </div>
                </TableCell>
                <TableCell>
                  <RoomActions
                    room={room}
                    onDelete={() => {
                      setDeleting(room);
                      setConfirming(true);
                    }}
                  />
                </TableCell>
              </TableRow>
            );
          })}
        </TableBody>
      </Table>
      {deleting && (
        <DeleteRoomDialog
          key={deleting.id}
          room={deleting}
          open={confirming}
          onOpenChange={setConfirming}
          onDeleted={() => setConfirming(false)}
        />
      )}
    </>
  );
}

/** A card with a title, one line and an optional action, for lists with nothing in them. */
export function EmptyState({ title, text, action }: { title: string; text: string; action?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-1 rounded-xl border bg-card px-4 py-8 text-center sm:px-5">
      <p className="text-xl font-semibold">{title}</p>
      <p className="text-base text-muted-foreground">{text}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}
