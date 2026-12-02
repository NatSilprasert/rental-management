# Rentique Design System

The source of truth for colour, type and surfaces in the web app. Tokens live in [`src/app/globals.css`](src/app/globals.css).

## Direction

A calm, bright tool for people who manage rooms: white cards on a very light blue-grey canvas, black text, and one strong blue that marks what you can act on.

Colour, typography, radius, spacing and control sizes follow the public website of [Smoobu](https://www.smoobu.com/) (computed styles of its home and pricing pages, desktop width, read on 2026-11-27). Do not use Smoobu's logo, wordmark style, illustrations or copy.

Light theme only.

## How tokens work

```
palette   --palette-blue-60: #0f62fe        raw value, never used in components
semantic  --primary: var(--palette-blue-60) meaning
utility   bg-primary, text-primary          what components write
```

Components use semantic utilities only. No hex values, no `--palette-*`, and no Tailwind default colours (`bg-blue-500`) in `.tsx` files. The one exception is third-party brand marks such as the Google "G".

## Colour

### Brand

| Token | Value | Use |
|---|---|---|
| `primary` | `#0F62FE` | Primary buttons, links, wordmark, active tab, focus ring |
| `primary-hover` | `#0353E9` * | Hover on primary buttons |
| `primary-foreground` | `#FFFFFF` | Text on primary |
| `secondary` / `secondary-foreground` | `#EDF5FF` / `#0043CE` * | Selected navigation, quiet badges and buttons |
| `accent` / `accent-foreground` | `#EDF5FF` / `#000000` | Highlighted item in menus and selects |

### Neutrals

| Token | Value | Use |
|---|---|---|
| `surface` | `#F7F8FB` | Page canvas |
| `card`, `popover`, `background` | `#FFFFFF` | Cards, headers, lists, menus, inputs |
| `foreground` | `#000000` | Headings and body text |
| `muted` | `#F2F4F8` | Skeletons, avatar fallback, notices, row hover |
| `muted-foreground` | `#697077` | Secondary text |
| `border` | `#DDE1E6` | Dividers, card and select borders |
| `input` | `#DDE1E6` | Form field borders, matching `border`. Only 1.3:1 on white, below the 3:1 WCAG asks of field edges; chosen for the lighter look, so every field needs a visible label |

### Status

| Token | Value | Use |
|---|---|---|
| `success` / `success-foreground` | `#C9FFC4` / `#0E6027` * | Positive states, e.g. a room that is available |
| `owner` / `owner-foreground` | `#E8DAFF` / `#6929C4` * | The owner role badge (5.9:1) |
| `warning` / `warning-foreground` | `#FFE9B8` / `#8A4B00` * | Waiting on someone, e.g. a pending invitation (5.7:1) |
| `highlight` / `highlight-foreground` | `#F2FFBD` / `#000000` | Announcements. Use sparingly |
| `destructive` | `#BA1B23` * | Delete actions and errors |

\* Not observed on Smoobu (this applies to `*` anywhere in this file). Added so every state is covered and readable.

### Contrast (WCAG 2.1)

Body text needs 4.5:1.

| Pair | Ratio |
|---|---|
| white on `primary` | 5.0 |
| white on `primary-hover` | 6.1 |
| `primary` on white / on `surface` | 5.0 / 4.7 |
| `secondary-foreground` on `secondary` | 7.1 |
| `muted-foreground` on white / `surface` / `muted` | 5.0 / 4.7 / 4.6 |
| `success-foreground` on `success` | 6.8 |

Smoobu also uses a lighter grey, `#878D96` (`--palette-gray-50`), for text. It reaches only 3.3:1 on white, so Rentique does not use it for text.

## Typography

**Manrope** for Latin, **IBM Plex Sans Thai** for Thai (Manrope has no Thai glyphs). Both load in `src/app/[lang]/layout.tsx`. Geist Mono for codes and links.

Body is 16px, weight 500. Headings and anything emphasised are weight 600. There is no other weight step, so use `font-semibold` for emphasis (`font-medium` equals body text).

| Utility | From 640px | Phones | Use |
|---|---|---|---|
| `text-6xl` | 60 / 80 | 60 / 80 | Marketing hero |
| `text-4xl` | 40 / 58 | 40 / 58 | Marketing section title |
| `text-3xl` | 30 / 44 | 24 / 34 | Large wordmark |
| `text-2xl` | 24 / 35 | 20 / 28 | **Every page title**, card title |
| `text-xl` | 20 / 29 | 16 / 24 | Section title, dialog title |
| `text-lg` | 18 / 25 | 15 / 22 | Lead paragraph |
| `text-base` | 16 / 25 | 14 / 21 | Body, tabs, subtext |
| `text-sm` | 14 / 21 | 13 / 19 | Buttons, navigation, captions |
| `text-xs` | 12 / 18 | 12 / 18 | Badges, smallest labels |

**The workspace is smaller.** Under `/w/[wid]` body text is the size of the sidebar's labels, from 640px up. `useCompactType` sets `data-type="compact"` on `<html>`, so dialogs and menus match; sign-in, onboarding and invitations keep the sizes above. Phones are the same everywhere.

| In the workspace, from 640px | Size |
|---|---|
| `text-3xl` | 24 / 35 |
| `text-2xl` (page title) | 20 / 29 |
| `text-xl` (section title), `text-lg` | 16 |
| `text-base`, `text-sm`, field text | 14 / 21 |
| `lg` controls and form fields | 40px |
| `default` and `sm` controls | 36px |

Sizes switch through the `--type-*` and `--control-*` variables in `globals.css`, so write one utility and don't add `sm:text-…` for it. Controls are 30 / 34 / 38px on phones. Text in form fields is `--type-field`: 14px on phones, except iOS where it stays 16px so the page doesn't zoom on focus. The sign-in page sets `data-type="fixed"` and keeps the larger sizes everywhere. On phones, side padding drops to 16px and gaps tighten.

## Writing

Subtext (the muted line under a title, row hints, dialog descriptions, empty states, notices) is **one short sentence with no full stop**. Join two ideas with a comma or drop one. Long-form text such as the privacy policy is normal prose.

## Languages

Thai and English, each under its own path: `/th/…` and `/en/…`. Paths in this document are written without the prefix.

- A path without a prefix (invitation links, the Google sign-in return) is redirected to the language last viewed (`locale` cookie), else the browser's, else Thai (`src/proxy.ts`).
- All text lives in `src/i18n/dictionaries/`. `en.ts` defines the shape and `th.ts` must match it, so a missing string fails the type check. Never write visible text, `aria-label` or `placeholder` straight into a component. The privacy policy is the exception, in `privacy/_content/`.
- Client components read `useI18n()`, server components `await getI18n()`.
- Import `Link`, `useRouter` and `usePathname` from `@/i18n/navigation`, not from Next: write hrefs without the prefix and they add it.
- Dates go through `formatDate` (Thai shows the Buddhist year).
- API errors arrive in English; `th.ts` translates them by their wording, so add an entry when the backend gains a message. Show them with `useErrorMessage()`.
- The language is switched with `LanguageMenu`: beside the bell in the top bar (outlined, no language name on phones), top centre of the form half on sign-in, top right on onboarding and invitations, in the privacy header. Switching reloads the page, so don't offer it where that would lose something shown only once.
- Thai text is usually longer or taller than English: check both, on a phone width too.

## Radius

| Utility | Value | Use |
|---|---|---|
| `rounded-sm` | 4px | Badges and tags |
| `rounded-md`, `rounded-lg` | 8px | Inputs, text (`ghost`) buttons, menu items, notices |
| `rounded-xl` | 12px | Menus, popovers, cards, dialogs, lists |
| `rounded-3xl` | 32px | The sign-in showcase panel |
| `rounded-full` | pill | Buttons, selects, the search box, avatars |

## Control sizes

| Button `size` | Height | Padding | Text | Use |
|---|---|---|---|---|
| `lg` | 48px (`--control-lg`) | 0 30px | 16px | Main call to action, buttons beside an input |
| `default` | 41px (`--control-md`) | 0 16px | 14px | Everything else |
| `sm` | 36px (`--control-sm`) | 0 12px | 14px | Actions inside list rows |
| `xs` * | 32px | 0 12px | 12px | Very dense UI |

Icon buttons (`icon`, `icon-sm`, `icon-lg`) are squares of the same heights.

- **Form fields** (input and select) share one look from `components/ui/styles.ts`: 48px, `rounded-md`, 1px `input` border, 12px side padding, 16px text (smaller in the workspace, see Typography); blue border and ring on focus. `size="sm"` select is 36px.
- **Dropdowns** (menus, submenus, select lists) share one panel (`rounded-xl`, 1px `border`, 6px padding) and one row style (14px, `rounded-md`, `accent` highlight, blue check on the chosen one). Menus are 224–288px wide, or as wide as their trigger; select lists match the field.
- **Choosing one value**: use `<SelectField options={…}>`; for the same choices inside a menu, render `OptionLabel` in radio items. Don't restyle dropdowns where you use them.
- **Badge**: `rounded-sm`, padding 4px 10px, 12px semibold; on phones 2px 6px and 11px. In a list row they sit on one line beside a truncated name, with shorter wording if needed ("Pending").

## Layout and spacing

- The page is `bg-surface` (set on `body`). Anything that groups content sits on `bg-card`.
- Cards, lists and dialogs: `rounded-xl border bg-card` (1px; flatter than Smoobu on purpose). Padding 16px, 20px from 640px (`p-4 sm:p-5`). The `Card` and `Dialog` components already do this.
- List rows: `px-4 sm:px-5 py-3` (`py-2` for table rows).
- Gaps: 20px between sections (`gap-5`), 16px between a page title and its content (`gap-4`), 12px between a section heading and its card and between form fields (`gap-3`), 6px between a label and its field (`gap-1.5`).
- Workspace pages use the full width beside the sidebar, with `px-4 py-4` on phones, `sm:py-6` (24px top and bottom) and `md:px-6` above.

## Workspace layout

Everything under `/w/[wid]` has a sidebar on the left and a top bar over the content.

**Sidebar** (`bg-sidebar`, white, `sidebar-border` right edge, full height and sticky)

- From `lg` up it is `w-60` and can collapse to `w-16` (icons and the workspace tile only; the choice is remembered). Below `lg` it is a left drawer opened from the top bar.
- Collapsing animates: width over 300ms, text fading over 200ms, both off under reduced motion. Nav icons don't move (the workspace tile slides to centre), and hidden text stays mounted.
- Top: wordmark and collapse button in a row the same height as the top bar, with a divider.
- Middle: items 40px high, `rounded-lg`, 18px icon and 14px label. Selected: `bg-sidebar-accent text-sidebar-accent-foreground` (7.1:1) with a 4px `sidebar-primary` bar on the sidebar edge. Unbuilt pages are dimmed and tagged "Soon". Main pages at the top, Settings at the bottom.
- Bottom, under a divider: workspace switcher, a bordered `rounded-lg` row with a 32px `bg-secondary rounded-md` building-icon tile, name, your role and an up/down chevron. Its menu opens upward with the workspaces and "New workspace".

**Top bar** (56px, 64px from `lg`; controls are 36px; `bg-card` with a bottom border, `px-4`, `md:px-6`, so it lines up with the page content)

- Left: pill search box with the shortcut hint (an icon button below `sm`). It jumps to pages and workspaces; ⌘K or Ctrl+K opens it.
- Right: the language button, notifications (outline round icon button) and the account menu.

## Onboarding

There is no workspace list. `/w` opens the last-used workspace (or the first one). Until registration is complete, or without a workspace, every `/w` page redirects to `/onboarding` (`RequireOnboarded`); only invitation links and the privacy policy stay reachable.

No top bar and no card, just the wordmark centred at the top (not a link, as there is nowhere else to go). The page is `bg-card` with a blue-white `secondary` wash behind its top 320px, and one `max-w-md` column centred both ways on the screen:

1. **Picture** (144px high on phones, 192px above). Drawings go in `public/onboarding/` and are listed in `StepArt.tsx`, on a transparent background: navy `#0B1F51` line art filled with white and the palette blues only.
2. Centred `text-2xl` title, one line of subtext, then the fields.
3. Two equal `rounded-xl` large buttons: "Back" (`bg-muted`, left arrow) and the main action (blue, right arrow). The first visit to step 1 has no Back.
4. **Dots**, one per step, below the buttons; the current one is a 24px blue pill.

While it loads, only the loader shows: no wordmark and no account line.

Pinned to the bottom of the page: "Signed in as … Sign out", so the wrong account isn't stuck.

Steps: **workspace** (name; required), **invite** (rows of email and role; its main button says "Skip" while empty) and **source** ("How did you hear about us?" as radio cards; required). Nothing is created until "Finish" on the last step; until then the answers are a draft kept for the tab. If people were invited, one more screen without dots lists their one-time links before "Go to workspace".

A user stays on onboarding until their registration is complete: they finished this flow or accepted an invitation.

## Invitation page

`/invite/[token]` uses the same `CenteredScreen` as onboarding: wordmark at the top, the account line at the bottom, and in the middle a picture (176px, 240px from 640px), a centred heading, the role summary (`rounded-xl` bordered row with a shield tile) and two equal buttons, "Not now" (`bg-muted`) and "Accept invite". A wrong account gets a `warning` note and "Switch account"; used, expired or unknown links get a heading and "Go to home".

## Sign-in page

Two columns from `lg` up on `bg-card`; only the form on smaller screens.

- Left: content left-aligned in a `max-w-104` (416px) column: `<Brand />` at `text-3xl`, page title (34px, `text-3xl` on small screens), one line of muted `text-base`, error notice, Google button, link to `/privacy` (public, no sign-in needed).
- Google button: `size="lg"`, `variant="outline"`, `h-13 rounded-xl` (52px). This softer shape is only for third-party sign-in; other buttons stay pills.
- Right: a `bg-primary rounded-3xl` panel inset 16px at top, right and bottom (no left margin, so the form keeps equal white space on both sides), with faint tiles, `DashboardArt`, a centred headline and one line.
- `DashboardArt` is a single SVG coloured by tokens with made-up data. Keep it in step with the real product.

## Components

- **Cursor**: everything clickable shows `cursor-pointer`. `Button`, select and menu items include it, and `globals.css` covers other buttons; add it yourself to any other clickable element. Disabled controls don't.
- **People list**: one white card, rows with inset dividers: 36px avatar, name with badges (role, status), muted email, and a "⋯" menu holding every action for that row. Members and pending invitations share the list.
- **Settings page**: each section is a `text-xl` heading with one muted line, then a card of rows (`SettingRow`: title and help on the left, control on the right, stacked on small screens). Save and Cancel sit in the card's `bg-muted/50` footer. Destructive actions go last, under "Danger zone", in a card with a faint destructive border.
- **Loader**: `<Loader />`, a 40px grid of blocks rippling in blue, centred on a screen that is still loading (onboarding and the way into a workspace, through `LoadingScreen`). Nothing else shows beside it: the sidebar and top bar appear with the workspace. Content areas keep skeletons.
- **Brand**: always `<Brand />` from `src/components/Brand.tsx`: the blue wordmark, with no icon or mark beside it.
- **Buttons**: one `default` (primary) button per view for the main action. Use `outline` or `ghost` for the rest, `destructive` for deletion.
- **Google sign-in**: `outline` button with the multicolour "G", never on a blue fill.
- **Navigation**: see Workspace layout; selected tab uses `border-primary text-primary`.
- **Toasts**: call `useToast()` (`src/lib/useToast.ts`), never sonner's `toast`. A white card, 320px wide, 20px corners, 1px `border` and a faint shadow, top centre: a 28px round dot tinted with the status colour around its glyph, a semibold 14px heading that says how it went over a muted 12px message, and a grey close button. No countdown bar. Colours are the `--toast-*` tokens; they carry no text, as the heading says the status. Styles are in `components/ui/toast.css`.
- **Lists to search through** (rooms): one card holding, from the top, tabs for the status with a count pill each (the selected one underlined in `primary`) and a "More filters" button; a row of search box and dropdowns (what to show and the order); the extra filters in a `bg-muted/50` strip when opened; then a table with a tinted `bg-secondary/60` header, a 72×56px cover beside the name and address, and a view button and "⋯" menu at the end of each row. The whole row opens the record. Narrow screens drop columns and move the key ones under the name.
- **Chatbot page**: a title with a subtitle like the other pages, then two panes. On the left, one card with underline tabs (Personality, Business info, Custom replies): a `primary` dot marks a tab with unsaved changes and Custom replies shows "on/total". Each tab is sections with a `text-lg` heading and a muted hint, split by a separator. Personality is four portrait cards (the picture on a `muted` tile, `secondary` when chosen, with a `primary` ring and tick; the figure stands on the card's bottom edge, so the empty space under it in the pictures is cut off; the name and "tone · หญิง/ชาย" under it), the greeting as a LINE bubble on the `chat` backdrop, then the four fixed replies, each with a link back to the character's own. Business info is one tall field with a character count, and the files uploaded to answer from as a list (icon, name, type and size, a remove button); for now the files are only listed, nothing is uploaded. Custom replies are a list of rows (the question guideline, with the reply under it in muted text, and a switch), each opening a dialog with just those two fields. Personality and Business info save together from one sticky bar that appears only when something changed and says how many. The pretend chat is drawn as the LINE app, beside the settings on the right from `xl` (sticky); on narrower screens a "Try chat" button at the top right of the heading opens it in a modal that is just the chat, with no frame around it: the bar's back arrow closes it, its menu icon becomes a start-over button once there are messages, and the chat is kept while it's closed: a `chat` backdrop with a soft cloud, a top bar (back arrow, bold name, search, call and menu, for show), a "Today" pill, round bubbles with a small tail at the top corner and the time low beside them (the customer's in `chat-sent` green on the right, the bot's white on the left beside its picture), and a bar to type in (plus and mic for show). Empty, it offers sample questions as chips; the bot types with three bouncing dots; room cards and photos scroll sideways under the bubble, a map pin is a card that opens Google Maps, and quick-reply buttons sit under them.
- **Characters' faces** are the flat blue-and-navy illustrations in `public/characters/` (`alice.png`, `ben.png`, `emma.png`, `daniel.png`, 1024px, transparent background), chosen by the character's key in `CharacterAvatar`. They are the owner's own artwork, so replace the file and keep the name rather than redrawing them in code.
- **Switch**: `<Switch />` for turning one thing on or off at once, without a save button.
- **Status**: never rely on colour alone; pair it with a label. A dot sits before the label. Room statuses: available `success`, reserved `warning`, occupied `secondary`, under repair `destructive`, not for rent `muted`. Where the member may change it, the badge opens a menu.
- **Record pages** (a room): sections like the settings page, but each card holds a grid of labelled fields (3 columns from `lg`). One form for the page; a sticky bar with "Discard" and "Save" appears only when something changed.
- **Adding a record** with many fields: one large dialog (`max-w-4xl`) with the same sections stacked under small headings, a scrolling body and a fixed footer.
- **Picking several from a fixed list** (shared facilities, in-room amenities): pill toggle buttons that wrap; picked ones are `bg-secondary` with a `primary` border and a check.
- **Photos**: a grid of 4:3 thumbnails (`rounded-lg`), the first one tagged "Cover", each with a "⋯" menu (make cover, remove), and a dashed tile to add more that shows the count (up to 20). Photos are shrunk to 2048px JPEG in the browser before upload, which also drops EXIF location data.
- **Map**: one address box that searches as you type (Photon, OpenStreetMap data, kept to Thailand) with suggestions in a dropdown; picking one fills the address and drops the pin. Clicking or dragging on the map moves the pin and fills in the address found there. Leaflet with OpenStreetMap tiles (attribution kept), 288px high (320px from `sm`), `rounded-lg border`; the pin is a `primary` dot with a white ring. Scroll-wheel zoom is off so the page still scrolls.
- **Money**: the API sends satang (1/100 baht); show it with `formatBaht`, edit it in baht.

## Adding a token

1. Add the raw value under `palette` in `globals.css`.
2. Add a semantic token that points to it.
3. Expose it in `@theme inline` as `--color-<name>`.
4. Document it here, with its contrast if it carries text.
