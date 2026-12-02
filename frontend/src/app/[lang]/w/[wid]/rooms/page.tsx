"use client";

import { FunnelIcon, PlusIcon } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/EmptyState";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { CreateRoomDialog } from "@/features/room/CreateRoomDialog";
import { ALL, extraFilterCount, filterRooms, NO_FILTERS, type RoomFilters } from "@/features/room/roomFilters";
import { MoreRoomFilters, RoomsToolbar } from "@/features/room/RoomsToolbar";
import { RoomsTable } from "@/features/room/RoomsTable";
import { StatusTabs, type StatusTab } from "@/features/room/StatusTabs";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useListRooms } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";

const MORE_ID = "more-room-filters";

export default function RoomsPage() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const [filters, setFilters] = useState<RoomFilters>(NO_FILTERS);
  const [status, setStatus] = useState<StatusTab>(ALL);
  const [showMore, setShowMore] = useState(false);
  const [adding, setAdding] = useState(false);
  // One list for everything: filtering a few hundred rooms is instant here.
  const { data: rooms, error } = useListRooms(workspace.id);
  const canAdd = can("room:write");

  const change = (next: Partial<RoomFilters>) => setFilters((f) => ({ ...f, ...next }));
  const properties = [...new Set((rooms ?? []).map((r) => r.propertyName))];
  // The tabs count what the other filters leave, so a count is what the tab shows.
  const found = filterRooms(rooms ?? [], filters, (type) => t.rooms.type[type]);
  const shown = status === ALL ? found : found.filter((r) => r.status === status);
  const extra = extraFilterCount(filters);

  const addButton = canAdd && (
    <Button onClick={() => setAdding(true)} disabled={!rooms}>
      <PlusIcon />
      {t.rooms.add}
    </Button>
  );

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold">{t.rooms.title}</h1>
          <p className="text-base text-muted-foreground">{t.rooms.subtitle}</p>
        </div>
        {!!rooms?.length && addButton}
      </div>

      {error ? (
        <p className="text-sm text-destructive">{errorMessage(error)}</p>
      ) : !rooms ? (
        <Skeleton className="h-48 rounded-xl" />
      ) : rooms.length === 0 ? (
        <EmptyState title={t.rooms.emptyTitle} text={t.rooms.emptyText} action={addButton} />
      ) : (
        <div className="flex flex-col gap-3 rounded-xl border bg-card p-4 sm:p-5">
          <div className="flex items-end justify-between gap-3 border-b">
            <StatusTabs rooms={found} value={status} onChange={setStatus} />
            <Button
              variant="outline"
              className="mb-2 rounded-md"
              aria-expanded={showMore}
              aria-controls={showMore ? MORE_ID : undefined}
              onClick={() => setShowMore((v) => !v)}
            >
              <FunnelIcon className="text-primary" />
              <span className="max-lg:sr-only">{t.rooms.moreFilters}</span>
              {extra > 0 && <span className="rounded-full bg-secondary px-1.5 text-xs text-secondary-foreground">{extra}</span>}
            </Button>
          </div>
          <RoomsToolbar filters={filters} onChange={change} properties={properties} />
          {showMore && <MoreRoomFilters id={MORE_ID} filters={filters} onChange={change} />}
          {shown.length === 0 ? (
            <div className="flex flex-col items-center gap-1 py-8 text-center">
              <p className="text-xl font-semibold">{t.rooms.noMatch}</p>
              <p className="text-base text-muted-foreground">{t.rooms.noMatchText}</p>
              <Button
                variant="outline"
                className="mt-4"
                onClick={() => {
                  setFilters(NO_FILTERS);
                  setStatus(ALL);
                }}
              >
                {t.rooms.clearFilters}
              </Button>
            </div>
          ) : (
            <RoomsTable rooms={shown} />
          )}
        </div>
      )}

      {canAdd && rooms && <CreateRoomDialog open={adding} onOpenChange={setAdding} rooms={rooms} />}
    </div>
  );
}
