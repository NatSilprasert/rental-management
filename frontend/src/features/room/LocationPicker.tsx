"use client";

import { ExternalLinkIcon, LoaderCircleIcon, MapPinIcon, MapPinOffIcon } from "lucide-react";
import dynamic from "next/dynamic";
import { useEffect, useId, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { useI18n } from "@/i18n/I18nProvider";
import { cn } from "@/lib/utils";
import type { LatLng } from "./LocationMap";

const LocationMap = dynamic(() => import("./LocationMap"), {
  ssr: false,
  loading: () => <Skeleton className="h-72 w-full rounded-lg sm:h-80" />,
});

// Photon: OpenStreetMap search built for search-as-you-type (Nominatim's
// policy forbids that). Results are kept inside Thailand.
const PHOTON = "https://photon.komoot.io";
const THAILAND = "97.3,5.6,105.7,20.5";

type Place = { title: string; detail: string; address: string; at: LatLng };

type PhotonFeature = {
  geometry: { coordinates: [number, number] };
  properties: Record<string, string | undefined>;
};

function toPlace(f: PhotonFeature): Place {
  const p = f.properties;
  const street = [p.housenumber, p.street].filter(Boolean).join(" ");
  const area = [p.locality, p.district, p.city, p.state, p.postcode];
  const parts = [...new Set([p.name, street, ...area].filter((x): x is string => !!x))];
  return {
    title: parts[0] ?? "",
    detail: parts.slice(1).join(", "),
    address: parts.join(", "),
    at: { lat: f.geometry.coordinates[1], lng: f.geometry.coordinates[0] },
  };
}

// Photon names places in English or as written locally (Thai).
const photonLang = (locale: string) => (locale === "en" ? "en" : "default");

async function searchPlaces(query: string, locale: string, signal: AbortSignal): Promise<Place[]> {
  const url = `${PHOTON}/api/?limit=6&bbox=${THAILAND}&lang=${photonLang(locale)}&q=${encodeURIComponent(query)}`;
  const res = await fetch(url, { signal });
  if (!res.ok) throw new Error(`search failed: ${res.status}`);
  const body: { features: PhotonFeature[] } = await res.json();
  return body.features.map(toPlace).filter((p) => p.title);
}

async function addressAt(at: LatLng, locale: string): Promise<string | null> {
  try {
    const res = await fetch(`${PHOTON}/reverse?lang=${photonLang(locale)}&lat=${at.lat}&lon=${at.lng}`);
    if (!res.ok) return null;
    const body: { features: PhotonFeature[] } = await res.json();
    return body.features[0] ? toPlace(body.features[0]).address : null;
  } catch {
    return null;
  }
}

export type LocationChange = { address?: string; location?: LatLng | null };

/**
 * One address box that searches the map as you type: picking a suggestion
 * fills the address and drops the pin. Clicking or dragging on the map moves
 * the pin and fills in the address found there.
 */
export function LocationPicker({
  address,
  location,
  onChange,
  disabled,
}: {
  address: string;
  location: LatLng | null;
  onChange: (change: LocationChange) => void;
  disabled?: boolean;
}) {
  const { locale, t } = useI18n();
  const id = useId();
  const listId = `${id}-places`;
  const [results, setResults] = useState<Place[]>([]);
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const [state, setState] = useState<"idle" | "loading" | "error">("idle");
  // Only text the user typed is searched, not an address filled in for them.
  const [typed, setTyped] = useState<string | null>(null);
  const box = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const query = typed?.trim() ?? "";
    if (query.length < 2) return;
    const controller = new AbortController();
    const timer = setTimeout(() => {
      searchPlaces(query, locale, controller.signal)
        .then((places) => {
          setResults(places);
          setActive(-1);
          setState("idle");
        })
        .catch((e: unknown) => {
          if ((e as Error).name !== "AbortError") setState("error");
        });
    }, 250);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [typed, locale]);

  // Close the list when focus or a click goes elsewhere.
  useEffect(() => {
    const close = (e: PointerEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", close);
    return () => document.removeEventListener("pointerdown", close);
  }, []);

  const choose = (place: Place) => {
    onChange({ address: place.address, location: place.at });
    setTyped(null);
    setResults([]);
    setOpen(false);
  };

  const pin = async (at: LatLng) => {
    onChange({ location: at });
    const found = await addressAt(at, locale);
    if (found) onChange({ address: found });
  };

  const showList = open && (typed?.trim().length ?? 0) >= 2;

  return (
    <div className="flex flex-col gap-3">
      <div ref={box} className="relative flex flex-col gap-1.5">
        <Label htmlFor={id}>{t.rooms.fields.address}</Label>
        <div className="relative">
          <Input
            id={id}
            role="combobox"
            aria-expanded={showList}
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={active >= 0 ? `${listId}-${active}` : undefined}
            autoComplete="off"
            placeholder={t.map.searchPlaceholder}
            value={address}
            disabled={disabled}
            className="pr-9"
            onChange={(e) => {
              const text = e.target.value;
              onChange({ address: text });
              setTyped(text);
              setOpen(true);
              if (text.trim().length < 2) {
                setResults([]);
                setState("idle");
              } else {
                setState("loading");
              }
            }}
            onFocus={() => typed && setOpen(true)}
            onKeyDown={(e) => {
              if (!showList) return;
              if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                e.preventDefault();
                const step = e.key === "ArrowDown" ? 1 : -1;
                setActive((i) => (results.length ? (i + step + results.length) % results.length : -1));
              } else if (e.key === "Enter") {
                // Choose a suggestion instead of submitting the room form.
                e.preventDefault();
                const place = results[active] ?? results[0];
                if (place) choose(place);
              } else if (e.key === "Escape") {
                setOpen(false);
              }
            }}
          />
          {state === "loading" && (
            <LoaderCircleIcon className="absolute top-1/2 right-3 size-4 -translate-y-1/2 animate-spin text-muted-foreground" />
          )}
        </div>

        {showList && (
          <ul
            id={listId}
            role="listbox"
            className="absolute inset-x-0 top-full z-20 mt-1 max-h-72 overflow-y-auto rounded-xl border bg-popover p-1.5 shadow-lg"
          >
            {results.map((place, i) => (
              <li
                key={`${place.at.lat},${place.at.lng},${i}`}
                id={`${listId}-${i}`}
                role="option"
                aria-selected={i === active}
                className={cn(
                  "flex cursor-pointer items-start gap-2.5 rounded-md px-3 py-2 text-sm",
                  i === active ? "bg-accent" : "hover:bg-accent",
                )}
                // Keep focus in the input so the list doesn't close first.
                onPointerDown={(e) => e.preventDefault()}
                onClick={() => choose(place)}
              >
                <MapPinIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                <span className="min-w-0">
                  <span className="block font-semibold">{place.title}</span>
                  {place.detail && <span className="block text-muted-foreground">{place.detail}</span>}
                </span>
              </li>
            ))}
            {state !== "loading" && results.length === 0 && (
              <li className="px-3 py-2 text-sm text-muted-foreground">
                {state === "error" ? t.map.searchFailed : t.map.noResults}
              </li>
            )}
            {state === "loading" && results.length === 0 && (
              <li className="px-3 py-2 text-sm text-muted-foreground">{t.map.searching}</li>
            )}
          </ul>
        )}
      </div>

      <LocationMap value={location} onPick={(at) => void pin(at)} disabled={disabled} />

      <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
        <p className="mr-auto text-muted-foreground">{location ? t.map.pinned : disabled ? t.map.empty : t.map.hint}</p>
        {location && (
          <a
            href={`https://www.google.com/maps/search/?api=1&query=${location.lat},${location.lng}`}
            target="_blank"
            rel="noreferrer"
            className="flex items-center gap-1 font-semibold text-primary hover:underline"
          >
            <ExternalLinkIcon className="size-4" />
            {t.map.openInGoogle}
          </a>
        )}
        {location && !disabled && (
          <Button type="button" variant="ghost" size="sm" onClick={() => onChange({ location: null })}>
            <MapPinOffIcon />
            {t.map.clear}
          </Button>
        )}
      </div>
    </div>
  );
}
