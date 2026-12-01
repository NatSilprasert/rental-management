"use client";

import { ExternalLinkIcon, EyeIcon, MoreHorizontalIcon, PencilIcon, Trash2Icon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import { Link, useRouter } from "@/i18n/navigation";
import type { Room } from "@/lib/api/generated/model";
import { googleMapsUrl } from "./maps";

/** The buttons at the end of a room's row: view it, and a menu with the rest. */
export function RoomActions({ room, onDelete }: { room: Room; onDelete: () => void }) {
  const { t } = useI18n();
  const router = useRouter();
  const { workspace, can } = useWorkspace();
  const href = `/w/${workspace.id}/rooms/${room.id}`;
  const label = t.rooms.roomLabel(room.number, room.building);
  const canEdit = can("room:write");

  return (
    // Above the row's link, so these take their own clicks.
    <div className="relative z-10 ml-auto flex w-fit gap-2">
      <Button
        variant="outline"
        size="icon-sm"
        className="max-sm:hidden"
        aria-label={`${t.rooms.view}: ${label}`}
        title={t.rooms.view}
        render={<Link href={href} />}
        nativeButton={false}
      >
        <EyeIcon />
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger render={<Button variant="outline" size="icon-sm" aria-label={`${t.rooms.more}: ${label}`} />}>
          <MoreHorizontalIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onClick={() => router.push(href)}>
            {canEdit ? <PencilIcon /> : <EyeIcon />}
            {canEdit ? t.rooms.edit : t.rooms.view}
          </DropdownMenuItem>
          {room.latitude !== null && room.longitude !== null && (
            <DropdownMenuItem
              onClick={() => window.open(googleMapsUrl(room.latitude!, room.longitude!), "_blank", "noopener,noreferrer")}
            >
              <ExternalLinkIcon />
              {t.map.openInGoogle}
            </DropdownMenuItem>
          )}
          {canEdit && (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" onClick={onDelete}>
                <Trash2Icon />
                {t.rooms.delete}
              </DropdownMenuItem>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
}
