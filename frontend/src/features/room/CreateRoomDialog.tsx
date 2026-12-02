"use client";

import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useI18n } from "@/i18n/I18nProvider";
import type { Room } from "@/lib/api/generated/model";
import { useCreateRoom } from "@/lib/api/generated/rooms/rooms";
import { useErrorMessage } from "@/lib/errors";
import { useToast } from "@/lib/useToast";
import { MAX_PHOTOS, PhotoGrid } from "./PhotoGrid";
import { invalidateRooms } from "./queries";
import { BLANK_FORM, formToRequest, type RoomForm } from "./roomForm";
import { RoomFormFields } from "./RoomFormFields";
import { takeWhatFits, uploadPhotos } from "./uploadPhotos";

type PendingPhoto = { id: string; file: File; src: string };

/** A large dialog with every field of a new room, its photos included. */
export function CreateRoomDialog({
  open,
  onOpenChange,
  rooms,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** The workspace's rooms, to suggest properties and copy their details. */
  rooms: Room[];
}) {
  const { t } = useI18n();
  const toast = useToast();
  const errorMessage = useErrorMessage();
  const { workspace } = useWorkspace();
  const queryClient = useQueryClient();
  const [form, setForm] = useState(BLANK_FORM);
  const [photos, setPhotos] = useState<PendingPhoto[]>([]);
  const [uploading, setUploading] = useState(false);
  const [showInvalid, setShowInvalid] = useState(false);
  const [wasOpen, setWasOpen] = useState(open);

  // Start blank each time the dialog opens.
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) {
      setForm(BLANK_FORM);
      setPhotos([]);
      setShowInvalid(false);
    }
  }

  // Previews hold the picked files in memory: release one when it's removed,
  // and all of them when the dialog closes or goes away.
  const previews = useRef(new Set<string>());
  const releaseAll = () => {
    previews.current.forEach((src) => URL.revokeObjectURL(src));
    previews.current.clear();
  };
  useEffect(() => {
    if (!open) releaseAll();
  }, [open]);
  useEffect(() => releaseAll, []);

  const create = useCreateRoom();
  const busy = create.isPending || uploading;
  const propertyNames = [...new Set(rooms.map((r) => r.propertyName))];
  const { request, invalid } = formToRequest(form);

  // Choosing a property used before fills in what its rooms share, where still empty.
  const change = (update: (form: RoomForm) => RoomForm) =>
    setForm((prev) => {
      const next = update(prev);
      const sibling = next.propertyName !== prev.propertyName && rooms.find((r) => r.propertyName === next.propertyName.trim());
      if (!sibling) return next;
      const unpinned = next.latitude === null;
      return {
        ...next,
        address: next.address || sibling.address,
        latitude: unpinned ? sibling.latitude : next.latitude,
        longitude: unpinned ? sibling.longitude : next.longitude,
        facilities: next.facilities.length ? next.facilities : sibling.facilities,
      };
    });

  const addPhotos = (picked: File[]) => {
    const { files, notice } = takeWhatFits(picked, MAX_PHOTOS - photos.length, t);
    if (notice) toast.warning(notice);
    const added = files.map((file) => ({ id: crypto.randomUUID(), file, src: URL.createObjectURL(file) }));
    added.forEach((p) => previews.current.add(p.src));
    setPhotos((list) => [...list, ...added]);
  };

  const submit = async () => {
    if (invalid.size) {
      setShowInvalid(true);
      return;
    }
    let room: Room;
    try {
      room = await create.mutateAsync({ wid: workspace.id, data: request });
    } catch (e) {
      toast.error(errorMessage(e));
      return;
    }
    invalidateRooms(queryClient, workspace.id, room);
    if (photos.length) {
      setUploading(true);
      const failed = await uploadPhotos(workspace.id, room.id, photos.map((p) => p.file), (saved) =>
        invalidateRooms(queryClient, workspace.id, saved),
      );
      setUploading(false);
      if (failed) toast.error(t.photos.failed(failed));
    }
    toast.success(t.rooms.created);
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={(next) => !busy && onOpenChange(next)}>
      <DialogContent className="flex max-h-[calc(100dvh-2rem)] flex-col gap-0 p-0 sm:max-w-4xl sm:p-0">
        <form
          noValidate
          className="flex min-h-0 flex-1 flex-col"
          onSubmit={(e) => {
            e.preventDefault();
            void submit();
          }}
        >
          <DialogHeader className="border-b px-4 py-3 sm:px-5">
            <DialogTitle>{t.rooms.newTitle}</DialogTitle>
            <DialogDescription>{t.rooms.newText}</DialogDescription>
          </DialogHeader>
          <div className="min-h-0 flex-1 overflow-y-auto p-4 sm:px-5">
            <RoomFormFields
              variant="dialog"
              form={form}
              onChange={change}
              invalid={showInvalid ? invalid : new Set()}
              editable={() => !busy}
              propertyNames={propertyNames}
              photos={
                <PhotoGrid
                  photos={photos}
                  disabled={busy}
                  onAdd={addPhotos}
                  onRemove={(id) => {
                    const removed = photos.find((p) => p.id === id);
                    if (removed) {
                      URL.revokeObjectURL(removed.src);
                      previews.current.delete(removed.src);
                    }
                    setPhotos((list) => list.filter((p) => p.id !== id));
                  }}
                  onMakeCover={(id) => setPhotos((list) => [...list.filter((p) => p.id === id), ...list.filter((p) => p.id !== id)])}
                />
              }
            />
          </div>
          <DialogFooter className="mx-0 mb-0 sm:mx-0 sm:mb-0">
            <Button type="button" variant="ghost" disabled={busy} onClick={() => onOpenChange(false)}>
              {t.common.cancel}
            </Button>
            <Button type="submit" disabled={busy}>
              {uploading ? t.photos.uploading : create.isPending ? t.rooms.creating : t.rooms.create}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
