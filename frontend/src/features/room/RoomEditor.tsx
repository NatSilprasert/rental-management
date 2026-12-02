"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import type { Room } from "@/lib/api/generated/model";
import { useListRooms, useUpdateRoom, useUpdateRoomStatus } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { invalidateRooms } from "./queries";
import { formToRequest, type RoomForm, roomToForm, sameForm } from "./roomForm";
import { RoomFormFields } from "./RoomFormFields";
import { RoomPhotos } from "./RoomPhotos";

// Staff may change availability but nothing else.
const STATUS_FIELDS: (keyof RoomForm)[] = ["status", "availableFrom"];

/** The room's fields with a save bar that appears once something changed. */
export function RoomEditor({ room }: { room: Room }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const { data: rooms = [] } = useListRooms(workspace.id);
  const initial = roomToForm(room);
  const [form, setForm] = useState(initial);
  const [showInvalid, setShowInvalid] = useState(false);

  const canWrite = can("room:write");
  const canStatus = can("room:status");

  const mutation = {
    onSuccess: (saved: Room) => {
      toast.success(t.rooms.saved);
      invalidateRooms(queryClient, workspace.id, saved);
    },
    onError: (e: unknown) => toast.error(errorMessage(e)),
  };
  const update = useUpdateRoom({ mutation });
  const updateStatus = useUpdateRoomStatus({ mutation });
  const saving = update.isPending || updateStatus.isPending;

  const dirty = !sameForm(form, initial);
  const { request, invalid } = formToRequest(form);

  const save = () => {
    if (invalid.size) {
      setShowInvalid(true);
      return;
    }
    if (canWrite) update.mutate({ wid: workspace.id, rid: room.id, data: request });
    else updateStatus.mutate({ wid: workspace.id, rid: room.id, data: { status: request.status, availableFrom: request.availableFrom } });
  };

  return (
    <form
      noValidate
      className="flex flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        save();
      }}
    >
      {!canWrite && (
        <p className="rounded-md bg-muted px-4 py-3 text-sm text-muted-foreground">
          {canStatus ? t.rooms.statusOnly : t.rooms.readOnly}
        </p>
      )}

      <RoomFormFields
        variant="page"
        form={form}
        onChange={setForm}
        invalid={showInvalid ? invalid : new Set()}
        editable={(field) => !saving && (canWrite || (canStatus && STATUS_FIELDS.includes(field)))}
        propertyNames={[...new Set(rooms.map((r) => r.propertyName))]}
        photos={<RoomPhotos room={room} />}
      />

      {dirty && (
        <div className="sticky bottom-4 z-10 flex flex-wrap items-center justify-end gap-2 rounded-xl border bg-card px-4 py-3 shadow-lg sm:px-5">
          <p className="mr-auto text-sm font-semibold">{t.rooms.unsaved}</p>
          <Button
            type="button"
            variant="ghost"
            disabled={saving}
            onClick={() => {
              setForm(initial);
              setShowInvalid(false);
            }}
          >
            {t.rooms.discard}
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? t.rooms.saving : t.rooms.save}
          </Button>
        </div>
      )}
    </form>
  );
}
