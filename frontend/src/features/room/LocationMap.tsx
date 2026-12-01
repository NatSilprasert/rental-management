"use client";

// Loaded only in the browser (see LocationPicker): Leaflet needs `window`.
import "leaflet/dist/leaflet.css";
import L from "leaflet";
import { useEffect, useRef } from "react";
import { MapContainer, Marker, TileLayer, useMap, useMapEvents } from "react-leaflet";

export type LatLng = { lat: number; lng: number };

const BANGKOK: LatLng = { lat: 13.7563, lng: 100.5018 };

// A dot in the brand colour instead of Leaflet's default image icon, whose
// image paths don't survive bundling.
const PIN = L.divIcon({
  className: "",
  html: '<span class="block size-5 rounded-full border-[3px] border-white bg-primary shadow-md ring-1 ring-black/20"></span>',
  iconSize: [20, 20],
  iconAnchor: [10, 10],
});

export default function LocationMap({
  value,
  onPick,
  disabled,
}: {
  value: LatLng | null;
  onPick: (value: LatLng) => void;
  disabled?: boolean;
}) {
  return (
    <MapContainer
      center={value ?? BANGKOK}
      zoom={value ? 16 : 11}
      scrollWheelZoom={false}
      className="z-0 h-72 w-full rounded-lg border sm:h-80"
    >
      <TileLayer
        attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
        url="https://tile.openstreetmap.org/{z}/{x}/{y}.png"
      />
      <KeepSized />
      <FollowValue value={value} />
      {!disabled && <ClickToPick onPick={onPick} />}
      {value && (
        <Marker
          position={value}
          icon={PIN}
          draggable={!disabled}
          eventHandlers={{
            dragend: (e) => {
              const { lat, lng } = (e.target as L.Marker).getLatLng();
              onPick({ lat, lng });
            },
          }}
        />
      )}
    </MapContainer>
  );
}

function ClickToPick({ onPick }: { onPick: (value: LatLng) => void }) {
  useMapEvents({ click: (e) => onPick({ lat: e.latlng.lat, lng: e.latlng.lng }) });
  return null;
}

/**
 * Brings a new pin into close view: one from a search, or a first click on the
 * zoomed-out map. Small drags at street level leave the view alone.
 */
function FollowValue({ value }: { value: LatLng | null }) {
  const map = useMap();
  useEffect(() => {
    if (value && (map.getZoom() < 15 || !map.getBounds().pad(-0.1).contains(value))) {
      map.flyTo(value, Math.max(map.getZoom(), 16), { duration: 0.6 });
    }
  }, [map, value]);
  return null;
}

/** Leaflet measures its box once; re-measure when a dialog opens or the layout changes. */
function KeepSized() {
  const map = useMap();
  const observed = useRef(false);
  useEffect(() => {
    if (observed.current) return;
    observed.current = true;
    const observer = new ResizeObserver(() => map.invalidateSize());
    observer.observe(map.getContainer());
    return () => observer.disconnect();
  }, [map]);
  return null;
}
