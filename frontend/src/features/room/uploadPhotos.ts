import type { Dictionary } from "@/i18n/dictionaries";
import { addRoomPhoto } from "@/lib/api/generated/rooms/rooms";
import type { Room } from "@/lib/api/generated/model";
import { shrinkPhoto } from "./shrinkPhoto";

/**
 * Shrinks and uploads files one after another (in order, so the cover stays
 * first), calling onUploaded after each. Returns how many failed.
 */
export async function uploadPhotos(
  wid: string,
  rid: string,
  files: File[],
  onUploaded: (room: Room) => void,
): Promise<number> {
  let failed = 0;
  for (const file of files) {
    try {
      const blob = await shrinkPhoto(file);
      if (!blob) throw new Error("unreadable");
      onUploaded(await addRoomPhoto(wid, rid, { file: blob }));
    } catch {
      failed++;
    }
  }
  return failed;
}

/** Keeps as many files as still fit, and says so when some were left out. */
export function takeWhatFits(files: File[], room: number, t: Dictionary): { files: File[]; notice?: string } {
  if (room <= 0) return { files: [], notice: t.photos.full };
  if (files.length > room) return { files: files.slice(0, room), notice: t.photos.onlySome(room) };
  return { files };
}
