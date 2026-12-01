import type { QueryClient } from "@tanstack/react-query";
import type { Room } from "@/lib/api/generated/model";
import { getGetRoomQueryKey, getListRoomsQueryKey } from "@/lib/api/generated/rooms/rooms";

/** Refreshes every room list after a room changed, and stores the saved room. */
export function invalidateRooms(queryClient: QueryClient, wid: string, saved?: Room) {
  if (saved) queryClient.setQueryData(getGetRoomQueryKey(wid, saved.id), saved);
  queryClient.invalidateQueries({ queryKey: getListRoomsQueryKey(wid) });
}
