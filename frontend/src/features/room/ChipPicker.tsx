"use client";

import { CheckIcon } from "lucide-react";
import { cn } from "@/lib/utils";

/** Pick any number of options from a fixed list: one toggle button each. */
export function ChipPicker<T extends string>({
  options,
  labels,
  value,
  onChange,
  disabled,
  labelledBy,
}: {
  /** Every option, in the order to show and keep them. */
  options: T[];
  labels: Record<T, string>;
  value: T[];
  onChange: (value: T[]) => void;
  disabled?: boolean;
  labelledBy?: string;
}) {
  return (
    <div role="group" aria-labelledby={labelledBy} className="flex flex-wrap gap-2">
      {options.map((option) => {
        const on = value.includes(option);
        return (
          <button
            key={option}
            type="button"
            aria-pressed={on}
            disabled={disabled}
            onClick={() => onChange(options.filter((o) => (o === option ? !on : value.includes(o))))}
            className={cn(
              "flex h-(--control-sm) cursor-pointer items-center gap-1.5 rounded-full border px-3 text-sm transition-colors outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-60",
              on ? "border-primary bg-secondary text-secondary-foreground" : "bg-card hover:bg-muted",
            )}
          >
            {on && <CheckIcon className="size-3.5" strokeWidth={3} />}
            {labels[option]}
          </button>
        );
      })}
    </div>
  );
}
