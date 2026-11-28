// Class lists shared between components so controls can't drift apart.

/** Border, radius and states of every form field (input, select). */
export const FIELD =
  "rounded-md border border-input bg-card text-(length:--type-field) transition-colors outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:bg-muted disabled:opacity-60 aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20";

/** The floating panel of every dropdown (menus, submenus, select lists). */
export const POPUP =
  "z-50 max-h-(--available-height) origin-(--transform-origin) overflow-x-hidden overflow-y-auto rounded-xl border bg-popover p-1.5 text-popover-foreground shadow-lg outline-none duration-100 data-[side=bottom]:slide-in-from-top-2 data-[side=inline-end]:slide-in-from-left-2 data-[side=inline-start]:slide-in-from-right-2 data-[side=left]:slide-in-from-right-2 data-[side=right]:slide-in-from-left-2 data-[side=top]:slide-in-from-bottom-2 data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:overflow-hidden data-closed:fade-out-0 data-closed:zoom-out-95";

/** One row inside a dropdown. */
export const ITEM =
  "relative flex w-full cursor-pointer items-center gap-2.5 rounded-md px-3 py-2 text-left text-sm outline-hidden select-none focus:bg-accent focus:text-accent-foreground data-disabled:pointer-events-none data-disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4";

/** Rows that can be ticked: room on the right for the check. */
export const CHECK_ITEM = `${ITEM} pr-10`;
export const CHECK_MARK = "pointer-events-none absolute right-3 flex size-4 items-center justify-center text-primary";
