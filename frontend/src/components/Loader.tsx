"use client";

import { useLayoutEffect, useRef } from "react";
import { useI18n } from "@/i18n/I18nProvider";

// When each block of the 3×3 grid lights up (ms): a ripple from the top left.
const DELAYS = [0, 100, 200, 100, 200, 200, 300, 300, 400];

/** A small grid of blocks that light up in turn, for a screen that is still loading. */
export function Loader() {
  const { t } = useI18n();
  const ref = useRef<HTMLDivElement>(null);

  // All loaders keep the same time, so one screen handing over to the next
  // doesn't restart the ripple.
  useLayoutEffect(() => {
    ref.current?.getAnimations({ subtree: true }).forEach((animation) => (animation.startTime = 0));
  }, []);

  return (
    <div ref={ref} role="status" aria-label={t.common.loading} className="grid grid-cols-3 gap-0.5">
      {DELAYS.map((delay, i) => (
        <span
          key={i}
          className="size-3 animate-block-ripple rounded-[2px] motion-reduce:animate-none motion-reduce:bg-(--block)"
          style={
            {
              // Fades from the brand blue to a pale one, block by block.
              "--block": `color-mix(in srgb, var(--primary) ${100 - i * 8}%, var(--card))`,
              animationDelay: `${delay}ms`,
            } as React.CSSProperties
          }
        />
      ))}
    </div>
  );
}

/** The loader alone in the middle of the screen. */
export function LoadingScreen() {
  return (
    <div className="flex flex-1 items-center justify-center p-6">
      <Loader />
    </div>
  );
}
