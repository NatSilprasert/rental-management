"use client";

import { ArrowDownWideNarrowIcon, SearchIcon } from "lucide-react";
import { SelectField } from "@/components/SelectField";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useI18n } from "@/i18n/I18nProvider";
import { ALL, BEDROOM_FILTERS, extraFilterCount, NO_FILTERS, type RoomFilters, SORTS } from "./roomFilters";
import { ROOM_TYPES } from "./roomForm";

type Props = {
  filters: RoomFilters;
  onChange: (change: Partial<RoomFilters>) => void;
  /** Property names to choose from. */
  properties: string[];
};

const SELECT = "w-auto min-w-36 flex-1 lg:min-w-40 lg:flex-none";

/** Search box and the dropdowns that are always shown. */
export function RoomsToolbar({ filters, onChange, properties }: Props) {
  const { t } = useI18n();

  return (
    <div className="flex flex-wrap gap-2">
      <div className="relative w-full lg:w-auto lg:min-w-56 lg:flex-1">
        <SearchIcon className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          type="search"
          aria-label={t.rooms.search}
          placeholder={t.rooms.search}
          value={filters.search}
          onChange={(e) => onChange({ search: e.target.value })}
          className="pl-9 sm:pl-9"
        />
      </div>
      <SelectField
        className={SELECT}
        value={filters.property}
        options={[{ value: ALL, label: t.rooms.allProperties }, ...properties.map((p) => ({ value: p, label: p }))]}
        onChange={(property) => onChange({ property })}
      />
      <SelectField
        className={SELECT}
        icon={<ArrowDownWideNarrowIcon />}
        value={filters.sort}
        options={SORTS.map((s) => ({ value: s, label: t.rooms.sort[s] }))}
        onChange={(sort) => onChange({ sort })}
      />
      <SelectField
        className={SELECT}
        value={filters.type}
        options={[{ value: ALL, label: t.rooms.allTypes }, ...ROOM_TYPES.map((r) => ({ value: r, label: t.rooms.type[r] }))]}
        onChange={(type) => onChange({ type })}
      />
    </div>
  );
}

/** The filters behind "More filters": rent range and bedrooms. */
export function MoreRoomFilters({ filters, onChange, id }: Omit<Props, "properties"> & { id: string }) {
  const { t } = useI18n();
  const rent = (field: "rentMin" | "rentMax", label: string) => (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={`${id}-${field}`}>{label}</Label>
      <Input
        id={`${id}-${field}`}
        inputMode="numeric"
        className="w-40"
        value={filters[field]}
        // Digits only, so the filter never has to guess what was meant.
        onChange={(e) => onChange({ [field]: e.target.value.replace(/\D/g, "") })}
      />
    </div>
  );

  return (
    <div id={id} className="flex flex-wrap items-end gap-3 rounded-lg bg-muted/50 p-3">
      {rent("rentMin", t.rooms.rentMin)}
      {rent("rentMax", t.rooms.rentMax)}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor={`${id}-bedrooms`}>{t.rooms.fields.bedrooms}</Label>
        <SelectField
          id={`${id}-bedrooms`}
          className="w-40"
          value={filters.bedrooms}
          options={[
            { value: ALL, label: t.rooms.anyBedrooms },
            ...BEDROOM_FILTERS.map((n) => ({ value: n, label: n === "3" ? "3+" : n })),
          ]}
          onChange={(bedrooms) => onChange({ bedrooms })}
        />
      </div>
      {extraFilterCount(filters) > 0 && (
        <Button
          variant="ghost"
          onClick={() => onChange({ rentMin: NO_FILTERS.rentMin, rentMax: NO_FILTERS.rentMax, bedrooms: NO_FILTERS.bedrooms })}
        >
          {t.rooms.clearFilters}
        </Button>
      )}
    </div>
  );
}
