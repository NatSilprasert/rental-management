import type { Dictionary } from "@/i18n/dictionaries";
import { addRoomPhoto, createRoomPhotoUpload } from "@/lib/api/generated/rooms/rooms";
import type { Room } from "@/lib/api/generated/model";
import { shrinkPhoto } from "./shrinkPhoto";

/**
 * Sends one photo straight to storage: the API gives a short-lived upload URL,
 * the file goes there, then the API checks it and adds it to the room.
 */
async function uploadPhoto(wid: string, rid: string, photo: Blob): Promise<Room> {
  // shrinkPhoto always makes a JPEG.
  const { uploadId, url, headers } = await createRoomPhotoUpload(wid, rid, { contentType: "image/jpeg", size: photo.size });
  // The URL carries its own permission, so no cookies go with it.
  const sent = await fetch(url, { method: "PUT", headers, body: photo, credentials: "omit" });
  if (!sent.ok) throw new Error(`upload failed: ${sent.status}`);
  return addRoomPhoto(wid, rid, { uploadId });
}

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
      onUploaded(await uploadPhoto(wid, rid, blob));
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
