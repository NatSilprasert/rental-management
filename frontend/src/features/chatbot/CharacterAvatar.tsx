import { cn } from "@/lib/utils";

/** Each character's picture, in `public/characters/`. */
const PICTURES: Record<string, string> = {
  friendly_female: "alice",
  friendly_male: "ben",
  professional_female: "emma",
  professional_male: "daniel",
};

/** A character's face. Its name is written beside it, so the image has no text of its own. */
export function CharacterAvatar({ personality, className }: { personality: string; className?: string }) {
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={`/characters/${PICTURES[personality]}.png`} alt="" className={cn("aspect-square shrink-0 bg-muted object-cover", className)} />
  );
}
