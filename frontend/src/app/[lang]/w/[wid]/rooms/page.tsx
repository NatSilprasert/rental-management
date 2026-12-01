"use client";

import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { CreateRoomDialog } from "@/features/room/CreateRoomDialog";
import { ROOM_STATUSES, type RoomStatus } from "@/features/room/roomForm";
import { EmptyState, RoomsTable } from "@/features/room/RoomsTable";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { useListRooms } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";

const ALL = "all";

export default function RoomsPage() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const [project, setProject] = useState(ALL);
  const [status, setStatus] = useState<RoomStatus | typeof ALL>(ALL);
  const [adding, setAdding] = useState(false);
  // One list for everything: filtering a few hundred rooms is instant here.
  const { data: rooms, error } = useListRooms(workspace.id);
  const canAdd = can("room:write");

  const projects = [...new Set((rooms ?? []).map((r) => r.projectName))];
  const shown = (rooms ?? []).filter(
    (r) => (project === ALL || r.projectName === project) && (status === ALL || r.status === status),
  );

  const addButton = canAdd && (
    <Button onClick={() => setAdding(true)} disabled={!rooms}>
      <PlusIcon />
      {t.rooms.add}
    </Button>
  );

  return (
    <div className="flex flex-col gap-4 sm:gap-6">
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
        <>
          <div className="flex flex-wrap gap-2">
            <SelectField
              size="sm"
              className="w-auto min-w-44"
              value={project}
              options={[{ value: ALL, label: t.rooms.allProjects }, ...projects.map((p) => ({ value: p, label: p }))]}
              onChange={setProject}
            />
            <SelectField
              size="sm"
              className="w-auto min-w-36"
              value={status}
              options={[
                { value: ALL, label: t.rooms.allStatuses },
                ...ROOM_STATUSES.map((s) => ({ value: s, label: t.rooms.status[s] })),
              ]}
              onChange={setStatus}
            />
          </div>
          {shown.length === 0 ? (
            <EmptyState title={t.rooms.noMatch} text={t.rooms.noMatchText} />
          ) : (
            <RoomsTable rooms={shown} />
          )}
        </>
      )}

      {canAdd && rooms && <CreateRoomDialog open={adding} onOpenChange={setAdding} rooms={rooms} />}
    </div>
  );
}
