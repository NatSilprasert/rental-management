"use client";

import { useQueryClient } from "@tanstack/react-query";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import type { Room } from "@/lib/api/generated/model";
import { useDeleteRoom } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { invalidateRooms } from "./queries";

/** Asks before deleting a room; `onDeleted` runs once it's gone. */
export function DeleteRoomDialog({
  room,
  open,
  onOpenChange,
  onDeleted,
}: {
  room: Room;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDeleted: () => void;
}) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const queryClient = useQueryClient();
  const remove = useDeleteRoom({
    mutation: {
      onSuccess: () => {
        toast.success(t.rooms.deleted);
        invalidateRooms(queryClient, workspace.id);
        onDeleted();
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });
  const label = t.rooms.roomLabel(room.number, room.building);

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{t.rooms.deleteTitle(label)}</AlertDialogTitle>
          <AlertDialogDescription>{t.rooms.deleteText}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>{t.common.cancel}</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={remove.isPending}
            onClick={() => remove.mutate({ wid: workspace.id, rid: room.id })}
          >
            {t.rooms.delete}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
