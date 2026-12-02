import type { Room, RoomRequest } from "@/lib/api/generated/model";

// Room forms keep numbers as the text typed into inputs, and turn them back
// into API values on save. Money is satang in the API and baht in the input.

export type Facility = RoomRequest["facilities"][number];
export type Amenity = RoomRequest["amenities"][number];
export type RoomStatus = RoomRequest["status"];
export type RoomType = RoomRequest["type"];

/** In the order they're offered (matches the backend's lists). */
export const FACILITIES: Facility[] = [
  "security_24h", "cctv", "keycard", "parking", "ev_charger",
  "pool", "kids_pool", "jacuzzi", "sauna", "steam_room",
  "fitness", "garden", "playground", "jogging_track", "rooftop",
  "coworking", "library", "meeting_room", "laundry", "convenience_store",
  "restaurant", "shuttle", "bbq", "pet_area",
];
export const AMENITIES: Amenity[] = [
  "fully_furnished", "air_conditioner", "water_heater", "refrigerator", "microwave",
  "stove", "washing_machine", "tv", "internet", "bed", "wardrobe", "sofa",
  "desk", "dining_table", "bathtub", "digital_lock",
];
export const ROOM_STATUSES: RoomStatus[] = ["available", "reserved", "occupied", "maintenance", "unlisted"];
export const ROOM_TYPES: RoomType[] = ["studio", "one_bedroom", "two_bedroom", "three_bedroom", "duplex", "penthouse"];

export const takesDate = (status: RoomStatus) => status === "available" || status === "reserved";

export type NumberField = "sizeSqm" | "bedrooms" | "bathrooms" | "rent" | "deposit";
const MONEY: NumberField[] = ["rent", "deposit"];
const WHOLE: NumberField[] = ["bedrooms", "bathrooms"];

export type RoomForm = Omit<RoomRequest, NumberField | "availableFrom"> & Record<NumberField, string> & { availableFrom: string };

export const BLANK_FORM: RoomForm = {
  propertyName: "", address: "", latitude: null, longitude: null, building: "", floor: "", number: "",
  type: "studio", sizeSqm: "", bedrooms: "", bathrooms: "",
  status: "available", availableFrom: "", rent: "", deposit: "",
  facilities: [], amenities: [], description: "",
};

const numberText = (field: NumberField, value: number | null) =>
  value === null ? "" : String(MONEY.includes(field) ? value / 100 : value);

export const roomToForm = (r: Room): RoomForm => ({
  propertyName: r.propertyName, address: r.address, latitude: r.latitude, longitude: r.longitude, building: r.building, floor: r.floor, number: r.number,
  type: r.type, sizeSqm: numberText("sizeSqm", r.sizeSqm), bedrooms: numberText("bedrooms", r.bedrooms),
  bathrooms: numberText("bathrooms", r.bathrooms), status: r.status, availableFrom: r.availableFrom ?? "",
  rent: numberText("rent", r.rent), deposit: numberText("deposit", r.deposit),
  facilities: FACILITIES.filter((f) => r.facilities.includes(f)),
  amenities: AMENITIES.filter((a) => r.amenities.includes(a)),
  description: r.description,
});

/** Parses a number input; `undefined` means the text isn't a valid value. */
function parseNumber(field: NumberField, text: string): number | null | undefined {
  const s = text.trim().replaceAll(",", "");
  if (!s) return null;
  const n = Number(s);
  if (!Number.isFinite(n) || n < 0) return undefined;
  if (WHOLE.includes(field)) return Number.isInteger(n) ? n : undefined;
  return MONEY.includes(field) ? Math.round(n * 100) : n;
}

/** The request for a form, and which fields can't be sent as they are. */
export function formToRequest(form: RoomForm): { request: RoomRequest; invalid: Set<keyof RoomForm> } {
  const invalid = new Set<keyof RoomForm>();
  const numbers = {} as Record<NumberField, number | null>;
  for (const field of ["sizeSqm", "bedrooms", "bathrooms", "rent", "deposit"] as NumberField[]) {
    const value = parseNumber(field, form[field]);
    if (value === undefined) invalid.add(field);
    numbers[field] = value ?? null;
  }
  if (!form.propertyName.trim()) invalid.add("propertyName");
  if (!form.number.trim()) invalid.add("number");
  return {
    request: { ...form, ...numbers, availableFrom: takesDate(form.status) ? form.availableFrom || null : null },
    invalid,
  };
}

export const sameForm = (a: RoomForm, b: RoomForm) => JSON.stringify(a) === JSON.stringify(b);
