"use client";

import { useQueryClient } from "@tanstack/react-query";
import { ChevronDownIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import type { Room } from "@/lib/api/generated/model";
import { useUpdateRoomStatus } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { invalidateRooms } from "./queries";
import { ROOM_STATUSES, type RoomStatus, takesDate } from "./roomForm";

const VARIANT = {
  available: "success",
  reserved: "warning",
  occupied: "secondary",
  maintenance: "destructive",
  unlisted: "muted",
} as const satisfies Record<RoomStatus, string>;

/** The dot in front of a status, in the badge's own text colour. */
const Dot = () => <span aria-hidden className="size-1.5 shrink-0 rounded-full bg-current" />;

export function RoomStatusBadge({ status }: { status: RoomStatus }) {
  const { t } = useI18n();
  return (
    <Badge variant={VARIANT[status]} className="gap-1.5">
      <Dot />
      {t.rooms.status[status]}
    </Badge>
  );
}

/** The status badge, which opens a menu to change it for those allowed to. */
export function RoomStatusMenu({ room }: { room: Room }) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace, can } = useWorkspace();
  const queryClient = useQueryClient();
  const update = useUpdateRoomStatus({
    mutation: {
      onSuccess: (r) => {
        toast.success(t.rooms.statusChanged(t.rooms.status[r.status]));
        invalidateRooms(queryClient, workspace.id, r);
      },
      onError: (e) => toast.error(errorMessage(e)),
    },
  });

  if (!can("room:status")) return <RoomStatusBadge status={room.status} />;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        aria-label={`${t.rooms.changeStatus}: ${t.rooms.status[room.status]}`}
        disabled={update.isPending}
        className="cursor-pointer rounded-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <Badge variant={VARIANT[room.status]} className="gap-1.5" render={<span />}>
          <Dot />
          {t.rooms.status[room.status]}
          <ChevronDownIcon data-icon="inline-end" />
        </Badge>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        <DropdownMenuGroup>
          <DropdownMenuLabel>{t.rooms.changeStatus}</DropdownMenuLabel>
          <DropdownMenuRadioGroup
            value={room.status}
            onValueChange={(status: RoomStatus) =>
              status !== room.status &&
              update.mutate({
                wid: workspace.id,
                rid: room.id,
                data: { status, availableFrom: takesDate(status) ? room.availableFrom : null },
              })
            }
          >
            {ROOM_STATUSES.map((s) => (
              <DropdownMenuRadioItem key={s} value={s}>
                {t.rooms.status[s]}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
