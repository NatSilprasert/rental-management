"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import type { Room } from "@/lib/api/generated/model";
import { useRemoveRoomPhoto, useReorderRoomPhotos } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { MAX_PHOTOS, PhotoGrid } from "./PhotoGrid";
import { invalidateRooms } from "./queries";
import { takeWhatFits, uploadPhotos } from "./uploadPhotos";

/** A saved room's photos: changes are saved straight away. */
export function RoomPhotos({ room }: { room: Room }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const [pending, setPending] = useState(0);
  const canEdit = can("room:write");

  const onSaved = (saved: Room) => invalidateRooms(queryClient, workspace.id, saved);
  const remove = useRemoveRoomPhoto({
    mutation: {
      onSuccess: (saved) => {
        onSaved(saved);
        toast.success(t.photos.removed);
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });
  const reorder = useReorderRoomPhotos({
    mutation: { onSuccess: onSaved, onError: (e) => toast.error(errorMessage(e)) },
  });

  const add = async (picked: File[]) => {
    const { files, notice } = takeWhatFits(picked, MAX_PHOTOS - room.photos.length - pending, t);
    if (notice) toast.warning(notice);
    if (!files.length) return;
    setPending((n) => n + files.length);
    const failed = await uploadPhotos(workspace.id, room.id, files, (saved) => {
      setPending((n) => n - 1);
      onSaved(saved);
    });
    setPending((n) => n - failed);
    if (failed) toast.error(t.photos.failed(failed));
    else toast.success(t.photos.uploaded(files.length));
  };

  return (
    <PhotoGrid
      photos={room.photos.map((p) => ({ id: p.id, src: p.url }))}
      pending={pending}
      disabled={!canEdit || remove.isPending || reorder.isPending}
      onAdd={add}
      onRemove={(pid) => remove.mutate({ wid: workspace.id, rid: room.id, pid })}
      onMakeCover={(pid) =>
        reorder.mutate({
          wid: workspace.id,
          rid: room.id,
          data: { photoIds: [pid, ...room.photos.map((p) => p.id).filter((id) => id !== pid)] },
        })
      }
    />
  );
}
