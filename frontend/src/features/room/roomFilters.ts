import type { Room } from "@/lib/api/generated/model";
import type { RoomType } from "./roomForm";

// Searching, filtering and sorting the rooms list. It all happens in the
// browser: one list holds a few hundred rooms at most.

export const ALL = "all";
export const SORTS = ["number", "newest", "rentLow", "rentHigh"] as const;
export const BEDROOM_FILTERS = ["1", "2", "3"] as const;

export type RoomSort = (typeof SORTS)[number];

export type RoomFilters = {
  search: string;
  property: string;
  type: RoomType | typeof ALL;
  sort: RoomSort;
  /** Baht, as typed; empty means no limit. */
  rentMin: string;
  rentMax: string;
  /** "3" means three or more. */
  bedrooms: (typeof BEDROOM_FILTERS)[number] | typeof ALL;
};

export const NO_FILTERS: RoomFilters = {
  search: "",
  property: ALL,
  type: ALL,
  sort: "number",
  rentMin: "",
  rentMax: "",
  bedrooms: ALL,
};

/** How many of the filters behind "More filters" are in use. */
export const extraFilterCount = (f: RoomFilters) => [f.rentMin, f.rentMax].filter(Boolean).length + (f.bedrooms === ALL ? 0 : 1);

/** Rooms without a rent go last whichever way rent is sorted. */
const byRent = (direction: 1 | -1) => (a: Room, b: Room) => {
  if (a.rent === null || b.rent === null) return Number(a.rent === null) - Number(b.rent === null);
  return (a.rent - b.rent) * direction;
};

const COMPARE: Record<Exclude<RoomSort, "number">, (a: Room, b: Room) => number> = {
  newest: (a, b) => b.createdAt.localeCompare(a.createdAt),
  rentLow: byRent(1),
  rentHigh: byRent(-1),
};

/** The rooms matching every filter except status (the tabs count those), in the chosen order. */
export function filterRooms(rooms: Room[], f: RoomFilters, typeLabel: (type: RoomType) => string): Room[] {
  const search = f.search.trim().toLocaleLowerCase();
  const min = f.rentMin ? Number(f.rentMin) * 100 : null;
  const max = f.rentMax ? Number(f.rentMax) * 100 : null;
  const bedrooms = f.bedrooms === ALL ? null : Number(f.bedrooms);

  const found = rooms.filter(
    (r) =>
      (!search ||
        [r.propertyName, r.address, r.number, r.building, typeLabel(r.type)].some((text) =>
          text.toLocaleLowerCase().includes(search),
        )) &&
      (f.property === ALL || r.propertyName === f.property) &&
      (f.type === ALL || r.type === f.type) &&
      (min === null || (r.rent !== null && r.rent >= min)) &&
      (max === null || (r.rent !== null && r.rent <= max)) &&
      (bedrooms === null || (r.bedrooms !== null && (bedrooms === 3 ? r.bedrooms >= 3 : r.bedrooms === bedrooms))),
  );
  // The API already answers by property, building and room number.
  return f.sort === "number" ? found : found.sort(COMPARE[f.sort]);
}
