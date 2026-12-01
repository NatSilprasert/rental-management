"use client";

import { ImagePlusIcon, MoreHorizontalIcon, StarIcon, Trash2Icon } from "lucide-react";
import { useRef } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { useI18n } from "@/i18n/I18nProvider";
import { cn } from "@/lib/utils";

export const MAX_PHOTOS = 20;

export type GridPhoto = { id: string; src: string };

/** Photo thumbnails with a menu each, and a tile to add more. The first photo is the cover. */
export function PhotoGrid({
  photos,
  pending = 0,
  onAdd,
  onRemove,
  onMakeCover,
  disabled,
}: {
  photos: GridPhoto[];
  /** Uploads still in progress, shown as placeholders. */
  pending?: number;
  onAdd: (files: File[]) => void;
  onRemove: (id: string) => void;
  onMakeCover: (id: string) => void;
  disabled?: boolean;
}) {
  const { t } = useI18n();
  const input = useRef<HTMLInputElement>(null);
  const full = photos.length + pending >= MAX_PHOTOS;

  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      {photos.map((photo, i) => (
        <div key={photo.id} className="group relative aspect-[4/3] overflow-hidden rounded-lg border bg-muted">
          {/* Plain img: these come from our own storage and are already sized. */}
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={photo.src} alt="" className="size-full object-cover" />
          {i === 0 && (
            <Badge variant="default" className="absolute top-2 left-2">
              {t.photos.cover}
            </Badge>
          )}
          {!disabled && (
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <Button
                    variant="secondary"
                    size="icon-xs"
                    aria-label={t.photos.actions(i + 1)}
                    className="absolute top-2 right-2 bg-card/90 shadow-sm hover:bg-card"
                  />
                }
              >
                <MoreHorizontalIcon />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                {i > 0 && (
                  <DropdownMenuItem onClick={() => onMakeCover(photo.id)}>
                    <StarIcon />
                    {t.photos.makeCover}
                  </DropdownMenuItem>
                )}
                <DropdownMenuItem variant="destructive" onClick={() => onRemove(photo.id)}>
                  <Trash2Icon />
                  {t.photos.remove}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          )}
        </div>
      ))}

      {Array.from({ length: pending }, (_, i) => (
        <Skeleton key={`pending-${i}`} className="aspect-[4/3] rounded-lg" aria-label={t.photos.uploading} />
      ))}

      {!disabled && !full && (
        <button
          type="button"
          onClick={() => input.current?.click()}
          className={cn(
            "flex aspect-[4/3] cursor-pointer flex-col items-center justify-center gap-1 rounded-lg border border-dashed bg-card text-sm text-muted-foreground transition-colors outline-none hover:border-primary hover:text-primary focus-visible:ring-3 focus-visible:ring-ring/50",
          )}
        >
          <ImagePlusIcon className="size-6" />
          <span className="font-semibold">{t.photos.add}</span>
          <span className="text-xs">{t.photos.count(photos.length + pending, MAX_PHOTOS)}</span>
        </button>
      )}
      <input
        ref={input}
        type="file"
        accept="image/jpeg,image/png,image/webp,image/heic,image/heif"
        multiple
        hidden
        onChange={(e) => {
          const files = [...(e.target.files ?? [])];
          e.target.value = ""; // so picking the same file again still fires
          if (files.length) onAdd(files);
        }}
      />
    </div>
  );
}
