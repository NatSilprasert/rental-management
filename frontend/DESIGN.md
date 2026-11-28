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
| `input` | `#878D96` | Text field borders (3.3:1 against white) |

### Status

| Token | Value | Use |
|---|---|---|
| `success` / `success-foreground` | `#C9FFC4` / `#0E6027` * | Positive states, e.g. a room that is available |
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

**Manrope** for Latin, **IBM Plex Sans Thai** for Thai (Manrope has no Thai glyphs). Both load in `src/app/layout.tsx`. Geist Mono for codes and links.

Body is 16px, weight 500. Headings and anything emphasised are weight 600. There is no other weight step, so use `font-semibold` for emphasis (`font-medium` equals body text).

| Utility | Size / line height | Use |
|---|---|---|
| `text-6xl` | 60 / 80 | Marketing hero |
| `text-4xl` | 40 / 58 | Marketing section title |
| `text-3xl` | 30 / 44 | App page title, centred wordmark |
| `text-2xl` | 24 / 35 | Card title, header wordmark |
| `text-xl` | 20 / 29 | Section title, dialog title, empty state |
| `text-lg` | 18 / 25 | Lead paragraph |
| `text-base` | 16 / 25 | Body, inputs, tabs, descriptions |
| `text-sm` | 14 / 21 | Buttons, navigation, captions |
| `text-xs` | 12 / 18 | Badges, smallest labels |

## Radius

| Utility | Value | Use |
|---|---|---|
| `rounded-sm` | 4px | Badges and tags |
| `rounded-md`, `rounded-lg` | 8px | Inputs, text (`ghost`) buttons, menu items, notices |
| `rounded-xl` | 12px | Menus and popovers |
| `rounded-3xl` | 32px | Cards, dialogs, lists |
| `rounded-full` | pill | Buttons, selects, navigation items, avatars |

## Control sizes

| Button `size` | Height | Padding | Text | Use |
|---|---|---|---|---|
| `lg` | 48px (`--control-lg`) | 0 30px | 16px | Main call to action, buttons beside an input |
| `default` | 41px (`--control-md`) | 0 16px | 14px | Everything else |
| `sm` | 36px (`--control-sm`) | 0 12px | 14px | Actions inside list rows |
| `xs` * | 32px | 0 12px | 12px | Very dense UI |

Icon buttons (`icon`, `icon-sm`, `icon-lg`) are squares of the same heights.

- **Input**: 48px, `rounded-md`, 1px `input` border, padding 14px 8px, 16px text.
- **Select**: pill, 1px `border`, 48px; `size="sm"` (36px) inside list rows.
- **Badge**: `rounded-sm`, padding 4px 10px, 12px semibold.

## Layout and spacing

- The page is `bg-surface` (set on `body`). Anything that groups content sits on `bg-card`.
- Cards and lists: `rounded-3xl border-2 bg-card`. Padding 24px vertical, 32px horizontal (24px on small screens). The `Card` component already does this.
- List rows: `px-6 sm:px-8 py-4` (`py-5` for large single-line rows).
- App headers: `h-20 border-b bg-card px-6 lg:px-16`.
- Content width: `max-w-page` (1100px) with `px-6 py-12`.

## Sign-in page

Two columns from `lg` up on `bg-card`; only the form on smaller screens.

- Left: content left-aligned in a `max-w-104` (416px) column: `<Brand />` at `text-3xl`, page title (34px, `text-3xl` on small screens), one line of muted `text-base`, error notice, Google button, link to `/privacy` (public, no sign-in needed).
- Google button: `size="lg"`, `variant="outline"`, `h-13 rounded-xl` (52px). This softer shape is only for third-party sign-in; other buttons stay pills.
- Right: a `bg-primary rounded-3xl` panel inset 16px at top, right and bottom (no left margin, so the form keeps equal white space on both sides), with faint tiles, `DashboardArt`, a centred headline and one line.
- `DashboardArt` is a single SVG coloured by tokens with made-up data. Keep it in step with the real product.

## Components

- **Brand**: always `<Brand />` from `src/components/Brand.tsx`: the blue wordmark, with no icon or mark beside it.
- **Buttons**: one `default` (primary) button per view for the main action. Use `outline` or `ghost` for the rest, `destructive` for deletion.
- **Google sign-in**: `outline` button with the multicolour "G", never on a blue fill.
- **Navigation**: selected item uses `bg-secondary text-secondary-foreground`; selected tab uses `border-primary text-primary`.
- **Status**: never rely on colour alone; pair it with a label.

## Adding a token

1. Add the raw value under `palette` in `globals.css`.
2. Add a semantic token that points to it.
3. Expose it in `@theme inline` as `--color-<name>`.
4. Document it here, with its contrast if it carries text.
