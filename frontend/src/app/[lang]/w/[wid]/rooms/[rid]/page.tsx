"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ChevronLeftIcon, MoreHorizontalIcon, Trash2Icon } from "lucide-react";
import { useParams } from "next/navigation";
import { useState } from "react";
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
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { invalidateRooms } from "@/features/room/queries";
import { RoomEditor } from "@/features/room/RoomEditor";
import { EmptyState } from "@/features/room/RoomsTable";
import { RoomStatusMenu } from "@/features/room/status";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, useRouter } from "@/i18n/navigation";
import { ApiError } from "@/lib/api/fetcher";
import type { Room } from "@/lib/api/generated/model";
import { useDeleteRoom, useGetRoom } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";

export default function RoomPage() {
  const { t } = useI18n();
  const errorMessage = useErrorMessage();
  const { rid } = useParams<{ rid: string }>();
  const { workspace, can } = useWorkspace();
  const { data: room, error } = useGetRoom(workspace.id, rid);
  const [deleting, setDeleting] = useState(false);

  const back = (href: string, label: string) => (
    <Link href={href} className="flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ChevronLeftIcon className="size-4" />
      {label}
    </Link>
  );

  if (error) {
    const notFound = error instanceof ApiError && error.status === 404;
    return (
      <div className="flex flex-col gap-4">
        {back(`/w/${workspace.id}/rooms`, t.rooms.back)}
        <EmptyState title={notFound ? t.rooms.notFound : t.rooms.loadFailed} text={notFound ? t.rooms.notFoundText : errorMessage(error)} />
      </div>
    );
  }
  if (!room) {
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-5 w-32" />
        <Skeleton className="h-9 w-48" />
        <Skeleton className="h-64 rounded-xl" />
      </div>
    );
  }

  const place = t.rooms.buildingFloor(room.building, room.floor);

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-col gap-2">
        {back(`/w/${workspace.id}/rooms`, t.rooms.back)}
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-3">
              <h1 className="text-2xl font-semibold">{t.rooms.roomTitle(room.number)}</h1>
              <RoomStatusMenu room={room} />
            </div>
            <p className="text-base text-muted-foreground">
              {[room.projectName, place, t.rooms.type[room.type]].filter(Boolean).join(" · ")}
            </p>
          </div>
          {can("room:write") && (
            <DropdownMenu>
              <DropdownMenuTrigger render={<Button variant="outline" size="icon" aria-label={t.rooms.delete} />}>
                <MoreHorizontalIcon />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem variant="destructive" onClick={() => setDeleting(true)}>
                  <Trash2Icon />
                  {t.rooms.delete}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
      </div>

      {/* A saved change gives the room a new updatedAt, which starts the form over from it. */}
      <RoomEditor key={room.updatedAt} room={room} />

      <DeleteRoomDialog room={room} open={deleting} onOpenChange={setDeleting} />
    </div>
  );
}

function DeleteRoomDialog({ room, open, onOpenChange }: { room: Room; open: boolean; onOpenChange: (open: boolean) => void }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const queryClient = useQueryClient();
  const router = useRouter();
  const remove = useDeleteRoom({
    mutation: {
      onSuccess: () => {
        toast.success(t.rooms.deleted);
        invalidateRooms(queryClient, workspace.id);
        router.replace(`/w/${workspace.id}/rooms`);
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
