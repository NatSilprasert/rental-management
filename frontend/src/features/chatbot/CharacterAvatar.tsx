import { cn } from "@/lib/utils";

/** Each character's picture, in `public/characters/`. */
const PICTURES: Record<string, string> = {
  friendly_female: "alice",
  friendly_male: "ben",
  professional_female: "emma",
  professional_male: "daniel",
};

/**
 * A character's face. Its name is written beside it, so the image has no text
 * of its own. The pictures leave some empty space around the figure, so it's
 * moved down and enlarged a little: the figure stands on the bottom edge of
 * the frame, whether that's a square or a circle.
 */
export function CharacterAvatar({ personality, className }: { personality: string; className?: string }) {
  return (
    <span className={cn("relative block aspect-square shrink-0 overflow-hidden bg-muted", className)}>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img src={`/characters/${PICTURES[personality]}.png`} alt="" className="size-full origin-bottom translate-y-[9%] scale-110 object-cover" />
    </span>
  );
}
