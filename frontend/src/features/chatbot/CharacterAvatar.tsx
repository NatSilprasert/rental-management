import { cn } from "@/lib/utils";

/** A character's face. Its name is written beside it, so the image has no text of its own. */
export function CharacterAvatar({ personality, className }: { personality: string; className?: string }) {
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={`/characters/${personality}.svg`} alt="" className={cn("aspect-square shrink-0 bg-muted object-cover", className)} />
  );
}
