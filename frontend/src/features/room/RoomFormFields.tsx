"use client";

import { SelectField } from "@/components/SelectField";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import type { Dictionary } from "@/i18n/dictionaries";
import { useI18n } from "@/i18n/I18nProvider";
import { cn } from "@/lib/utils";
import { ChipPicker } from "./ChipPicker";
import { LocationPicker } from "./LocationPicker";
import { AMENITIES, FACILITIES, ROOM_STATUSES, ROOM_TYPES, type RoomForm, takesDate } from "./roomForm";

type Section = keyof Dictionary["rooms"]["sections"];
type TextField = Exclude<keyof RoomForm, "type" | "status" | "facilities" | "amenities" | "latitude" | "longitude" | "address">;

/**
 * Every field of a room, in sections. "page" puts each section in its own
 * card; "dialog" stacks them with smaller headings.
 */
export function RoomFormFields({
  form,
  onChange,
  invalid,
  variant,
  editable = () => true,
  projectNames = [],
  photos,
}: {
  form: RoomForm;
  /** Receives an update to apply to the latest form (so late answers, like a found address, don't undo newer edits). */
  onChange: (update: (form: RoomForm) => RoomForm) => void;
  /** Fields to mark as wrong. */
  invalid: Set<keyof RoomForm>;
  variant: "page" | "dialog";
  editable?: (field: keyof RoomForm) => boolean;
  /** Projects already used in this workspace, suggested while typing. */
  projectNames?: string[];
  /** The photos section's content; no section when left out. */
  photos?: React.ReactNode;
}) {
  const { t } = useI18n();
  const f = t.rooms.fields;
  const set = <K extends keyof RoomForm>(key: K, value: RoomForm[K]) => onChange((f) => ({ ...f, [key]: value }));

  const text = (field: TextField, opts: { hint?: string; placeholder?: string; numeric?: "decimal" | "numeric"; date?: boolean; wide?: boolean; list?: string } = {}) => {
    const id = `room-${field}`;
    return (
      <div className={cn("flex flex-col gap-2", opts.wide && "sm:col-span-2")}>
        <Label htmlFor={id}>{f[field]}</Label>
        <Input
          id={id}
          type={opts.date ? "date" : "text"}
          inputMode={opts.numeric}
          list={opts.list}
          required={field === "projectName" || field === "number"}
          placeholder={opts.placeholder}
          value={form[field]}
          disabled={!editable(field)}
          aria-invalid={invalid.has(field) || undefined}
          onChange={(e) => set(field, e.target.value)}
        />
        {opts.hint && <p className="text-sm text-muted-foreground">{opts.hint}</p>}
      </div>
    );
  };

  const choice = <K extends "type" | "status">(field: K, options: { value: RoomForm[K]; label: string }[]) => (
    <div className="flex flex-col gap-2">
      <Label htmlFor={`room-${field}`}>{f[field]}</Label>
      <SelectField
        id={`room-${field}`}
        value={form[field]}
        options={options}
        disabled={!editable(field)}
        onChange={(v) => set(field, v)}
      />
    </div>
  );

  const section = (key: Section, children: React.ReactNode, grid = true) => {
    const s = t.rooms.sections[key];
    const body = grid ? <div className="grid items-start gap-4 sm:grid-cols-2 lg:grid-cols-3">{children}</div> : children;
    if (variant === "dialog") {
      return (
        <section className="flex flex-col gap-3">
          <div>
            <h3 id={`section-${key}`} className="text-base font-semibold">{s.title}</h3>
            <p className="text-sm text-muted-foreground">{s.text}</p>
          </div>
          {body}
        </section>
      );
    }
    return (
      <section className="flex flex-col gap-3 sm:gap-5">
        <div>
          <h2 id={`section-${key}`} className="text-xl font-semibold">{s.title}</h2>
          <p className="text-base text-muted-foreground">{s.text}</p>
        </div>
        <div className="rounded-xl border bg-card px-4 py-4 sm:px-8 sm:py-6">{body}</div>
      </section>
    );
  };

  return (
    <div className={cn("flex flex-col", variant === "dialog" ? "gap-6" : "gap-6 sm:gap-8")}>
      {photos && section("photos", photos, false)}
      {section(
        "info",
        <>
          {text("projectName", { placeholder: f.projectNamePlaceholder, list: "room-project-names", wide: true })}
          <datalist id="room-project-names">
            {projectNames.map((name) => (
              <option key={name} value={name} />
            ))}
          </datalist>
          {text("number")}
          {text("building")}
          {text("floor")}
          {choice("type", ROOM_TYPES.map((v) => ({ value: v, label: t.rooms.type[v] })))}
          {text("sizeSqm", { numeric: "decimal" })}
          {text("bedrooms", { numeric: "numeric" })}
          {text("bathrooms", { numeric: "numeric" })}
        </>,
      )}
      {section(
        "location",
        <LocationPicker
          address={form.address}
          location={form.latitude !== null && form.longitude !== null ? { lat: form.latitude, lng: form.longitude } : null}
          disabled={!editable("address")}
          onChange={(change) =>
            onChange((f) => ({
              ...f,
              ...(change.address !== undefined && { address: change.address }),
              ...(change.location !== undefined && {
                latitude: change.location?.lat ?? null,
                longitude: change.location?.lng ?? null,
              }),
            }))
          }
        />,
        false,
      )}
      {section(
        "rent",
        <>
          {choice("status", ROOM_STATUSES.map((v) => ({ value: v, label: t.rooms.status[v] })))}
          {takesDate(form.status) && text("availableFrom", { date: true })}
          {text("rent", { numeric: "decimal" })}
          {text("deposit", { numeric: "decimal" })}
        </>,
      )}
      {section(
        "facilities",
        <ChipPicker
          labelledBy="section-facilities"
          options={FACILITIES}
          labels={t.rooms.facility}
          value={form.facilities}
          disabled={!editable("facilities")}
          onChange={(v) => set("facilities", v)}
        />,
        false,
      )}
      {section(
        "amenities",
        <ChipPicker
          labelledBy="section-amenities"
          options={AMENITIES}
          labels={t.rooms.amenity}
          value={form.amenities}
          disabled={!editable("amenities")}
          onChange={(v) => set("amenities", v)}
        />,
        false,
      )}
      {section(
        "description",
        <Textarea
          aria-labelledby="section-description"
          placeholder={f.descriptionPlaceholder}
          value={form.description}
          disabled={!editable("description")}
          className="min-h-32"
          onChange={(e) => set("description", e.target.value)}
        />,
        false,
      )}
    </div>
  );
}
