# VeloDrive — Interface Design

Design contract for Phase 5. Everything here is a decision, not a suggestion: build to these values. The interactive prototype that proves them lives at [`docs/design/prototype.html`](docs/design/prototype.html).

Method: Apple's *Designing Fluid Interfaces* (WWDC18) and *Principles of Great Design* (WWDC26), applied to a dense, working file surface. Content first, chrome recedes, every motion starts from the current on-screen value.

## 1. Principles

1. **Purpose — the drive is the content.** No decorative dashboards, no stats strip. If a control does not help find, open, or act on a file, it is not on screen.
2. **Agency — never trap, never punish.** Destructive folder delete asks once, names what dies, and cannot be mistaken. Everything else is one click and reversible by re-action (rename, move, share, unshare).
3. **Familiarity — Finder/Drive reflexes.** Click selects, double-click opens, chevron disagrees with nothing, Escape always closes the topmost layer, breadcrumbs are clickable.
4. **Craft — the invisible details.** Size-specific tracking, hairline separators, empty states with a real next step, no layout shift on hover.
5. **Restraint in motion — fast, short, interruptible.** Motion exists to explain where a thing came from and where it went, never to perform. At most two properties animate; always transform/opacity.

## 2. Tokens

CSS variables in `resources/css/app.css` (`:root` + `[data-theme="dark"]`), consumed through Tailwind 4 `@theme` utilities. Prototype uses the same names.

### Color — light

| Token | Value | Use |
| --- | --- | --- |
| `--vd-canvas` | `#F5F5F7` | page background |
| `--vd-surface` | `#FFFFFF` | cards, rows, inputs, sheets |
| `--vd-surface-translucent` | `rgba(255,255,255,0.72)` | sidebar, toolbar, floating chrome |
| `--vd-surface-sunken` | `#EDEDEF` | segmented control track, skeletons |
| `--vd-ink` | `#1D1D1F` | primary text, icons |
| `--vd-ink-2` | `#6E6E73` | secondary text, metadata |
| `--vd-ink-3` | `#8E8E93` | disabled text, placeholders |
| `--vd-hairline` | `rgba(0,0,0,0.08)` | separators, card borders |
| `--vd-accent` | `#0071E3` | primary actions, links, active nav |
| `--vd-accent-hover` | `#0068CE` | hover on filled accent |
| `--vd-accent-tint` | `rgba(0,113,227,0.10)` | selected rows, active nav fill |
| `--vd-danger` | `#D70015` | destructive text, delete button |
| `--vd-danger-tint` | `rgba(215,0,21,0.10)` | destructive hover |
| `--vd-success` | `#248A3D` | upload complete |
| `--vd-warning` | `#B25000` | expiry warnings |
| `--vd-focus` | `rgba(0,113,227,0.40)` | focus ring |
| `--vd-shadow-sm` | `0 1px 2px rgba(0,0,0,.06), 0 1px 1px rgba(0,0,0,.04)` | cards at rest |
| `--vd-shadow-md` | `0 4px 16px rgba(0,0,0,.08), 0 1px 3px rgba(0,0,0,.06)` | hover lift, popovers |
| `--vd-shadow-lg` | `0 24px 64px rgba(0,0,0,.18), 0 2px 8px rgba(0,0,0,.08)` | dialogs, sheets |

### Color — dark (`[data-theme="dark"]`)

`--vd-canvas:#0E0E10`, `--vd-surface:#1C1C1E`, `--vd-surface-translucent:rgba(28,28,30,0.72)`, `--vd-surface-sunken:#2C2C2E`, `--vd-ink:#F5F5F7`, `--vd-ink-2:#A1A1A6`, `--vd-ink-3:#6E6E73`, `--vd-hairline:rgba(255,255,255,0.10)`, `--vd-accent:#0A84FF`, `--vd-accent-hover:#3395FF`, `--vd-accent-tint:rgba(10,132,255,0.16)`, `--vd-danger:#FF453A`, `--vd-success:#30D158`, `--vd-warning:#FF9F0A`. Shadows stay, but with black at higher opacity.

Theme switch: `prefers-color-scheme` by default, user override stored in `localStorage.vd-theme` (`"light" | "dark" | "system"`), applied as `data-theme` on `<html>` before first paint (inline script in `app.html`) to avoid flash.

### Type

System font first — it already ships optical sizing and legibility tuning; do not load a webfont for the app shell.

```
--vd-font-sans: -apple-system, BlinkMacSystemFont, 'SF Pro Text', 'Segoe UI',
                system-ui, 'Helvetica Neue', Arial, sans-serif;
--vd-font-mono: ui-monospace, 'SF Mono', 'Cascadia Mono', Menlo, Consolas, monospace;
```

| Role | Size / line | Weight | Tracking | Use |
| --- | --- | --- | --- | --- |
| `display` | 34 / 40px | 600 | -0.02em | page title, big number in empty states |
| `title` | 22 / 28px | 600 | -0.01em | dialog titles, section heads |
| `heading` | 17 / 24px | 600 | -0.01em | selected item name in toolbar, card name on hover |
| `body` | 15 / 22px | 400 | 0 | list rows, paragraph copy |
| `caption` | 13 / 18px | 400 | 0 | metadata, helper text |
| `micro` | 11 / 14px | 600 | 0.06em, uppercase | sidebar section labels |

Grid card names: 14 / 19px, weight 500, 2-line clamp with ellipsis (`line-clamp-2`). Breadcrumb items: 15/22, weight 500 for last segment, 400 for ancestors. Numeric columns (size, modified): `font-variant-numeric: tabular-nums`.

### Space, radius, layout

- Spacing is a 4px grid: 4, 8, 12, 16, 20, 24, 32, 40, 48, 64.
- Radius: `--vd-r-sm:6px` (menu items, chips), `--vd-r-md:10px` (buttons, inputs, segmented), `--vd-r-lg:14px` (cards, rows), `--vd-r-xl:18px` (popovers, sheets), `--vd-r-2xl:28px` (modals), `--vd-r-full:999px`.
- Sidebar 248px fixed; toolbar 56px sticky; content max-width 1200px with 24px gutters (32px ≥1440px).
- Grid: `repeat(auto-fill, minmax(168px, 1fr))`, gap 12px, card aspect ratio 4/3 tile + 2 lines text.
- List: row 56px, columns `minmax(0,1fr) 160px 120px 96px 40px` (name, location, size, modified, actions); below 1200px drop location, below 1024px drop size.
- Breakpoints: `sm 640`, `md 768`, `lg 1024`, `xl 1200`.

### Motion

| Token | Value | Use |
| --- | --- | --- |
| `--vd-ease-out` | `cubic-bezier(.22,1,.36,1)` | default; things entering/settling |
| `--vd-ease-in` | `cubic-bezier(.4,0,1,1)` | exits only |
| `--vd-ease-sheet` | `cubic-bezier(.32,.72,0,1)` | sheets, modals, popovers |
| hover | 120ms | color, background |
| press | 100ms | transform `scale(.97)` on pointer-down, committed on pointer-up |
| control | 200ms | toggles, segmented thumb |
| sheet in | 320ms, opacity + `translateY(8px) → 0` + `scale(.98) → 1`, from the trigger when anchored | dialogs, popovers |
| sheet out | 180ms, ease-in, fade only | closing |
| preview | 260ms, opacity + `scale(.985) → 1` | preview modal |
| toast | 240ms in / 160ms out | toast |

Springs are the mental model, CSS transitions are the implementation because Phase 5 adds no animation dependency. Interruptible things (uploads, drag) update from live state, never restart from a target. `prefers-reduced-motion: reduce` → duration 0ms, opacity-only fades where a state change would otherwise be invisible.

## 3. Components

All components are hand-built with Tailwind 4 + inline SVG icons (24px grid, 1.5px stroke, `currentColor`; no icon dependency added). Shared components live in `resources/js/components/`.

- **Button** — heights: `sm 28`, `md 36`, `lg 44`. Filled accent (white text), tinted (`accent-tint` bg, accent text), ghost (transparent, hover `rgba(0,0,0,.05)`), destructive (danger text / filled danger for confirm). Press `scale(.97)`, never animate layout. Icon+label gap 6px. Primary actions always verb-first ("Upload files", "New folder").
- **Icon button** — 36×36, radius 10, ghost; tooltip (delay 500ms, 13px pill, surface + shadow-md) for icon-only controls; `aria-label` always present.
- **Input / text field** — 36px, radius 10, surface, 1px hairline; focus: accent border + 3px `--vd-focus` ring, no layout shift; error: danger border + caption below; label uses `micro` or floating? Use visible 13px label above for forms, placeholder never replaces label.
- **Segmented control** — 32px track (`surface-sunken`, radius 10, padding 2), thumb slides (`transform`, 200ms); active label ink, inactive ink-2; `role="tablist"` with arrow keys.
- **Nav item** — 36px, radius 10, icon 18 + label 15/22 500; hover `rgba(0,0,0,.04)`; active: accent-tint + accent icon + ink text; focus ring inside.
- **Grid card** — surface, radius 14, hairline, shadow-sm; 1px inner top highlight (`inset 0 1px 0 rgba(255,255,255,.6)` light only); icon tile 56×56 with type color; hover shadow-md + `translateY(-1px)`; selected: `accent` 1.5px ring + accent-tint; actions kebab appears on hover/selected without shifting text.
- **List row** — 56px; icon 24; hover `rgba(0,0,0,.03)`; selected accent-tint; kebab hover-revealed; focus-visible ring inset.
- **Dialog** — centered card 480px (share), 400px (confirm), radius 28, shadow-lg, on scrim `rgba(0,0,0,.32)` + `backdrop-filter: blur(6px)`; enter 320ms ease-sheet; focus trap, Escape cancels, return focus to trigger on close.
- **Sheet (mobile)** — full-width bottom sheet with 28px top corners, grabber, safe-area padding.
- **Toast** — bottom center, surface + shadow-lg, radius full, 13px, icon 16, auto 4s, max 2 stacked, `role="status"`.
- **Skeleton** — `surface-sunken` blocks with 1.6s opacity pulse (opacity-only, reduced-motion safe); never spinners over 300ms.
- **Avatar** — 28/36px circle, initials, deterministic hue from user id (8 muted hues, always ink-white text).
- **Empty state** — 96px soft illustration (SVG, single accent stroke), `display` 22px title, caption ink-2, primary action; centered in content, max 360px copy.
- **File-type icon tile** — 56/24px, rounded 12/6, background = type tint at 12% alpha, glyph at full tint: image `#0071E3` (photo), pdf `#D70015` (doc), text `#248A3D` (lines), archive `#B25000` (box), audio `#AF52DE` (wave), video `#FF9500` (play), generic/other `#6E6E73` (doc). Type derives from `mime_type` prefix; extension label rendered inside tile for pdf/zip.

## 4. Screens

### 4.1 App shell (Drive)

```
┌──────────────┬─────────────────────────────────────────────────────────────┐
│  VeloDrive   │  ☰ My Drive / Design / Assets          [search] [▦|☰] [↥] │
│              ├─────────────────────────────────────────────────────────────┤
│  My Drive  ● │  Folders                                                    │
│  Shared      │  [ card ] [ card ] [ card ]                                 │
│  Recent      │  Files                                                      │
│              │  [ card ] [ card ] [ card ] [ card ] [ card ]               │
│  ▓▓▓▓▓░░ 42% │                                                             │
│  (avatar)    │                                                             │
└──────────────┴─────────────────────────────────────────────────────────────┘
```

- Sidebar is a translucent material over the canvas, content scrolls beneath; hairline right edge only when content passes under. Nav: **My Drive**, **Shared with me**, **Recent**. Single-section labels only when second group appears (Shared with me). Bottom: storage meter (used of 15 GB, 4px bar, `caption` numbers) + user row (avatar, name, sign out in popover).
- Toolbar: mobile menu button (hidden ≥1024), breadcrumb trail (last segment 500, ancestors ink-2, chevrons 16px, hover underline; overflow collapses middle segments into "…" popover), flex spacer, search field, segmented grid/list, icon button "New folder", primary "Upload".
- Content: page title `display` for root ("My Drive") with item count caption; folders section only if folders exist; then files. Selection toolbar: when ≥1 selected, toolbar's right side swaps to "N selected | Download | Share | Delete | ✕ clear" (200ms cross-fade, no layout shift because reserved height). Bulk download zips not supported server-side in Phase 5 → selection actions only single-item: **Open, Rename, Move, Share, Download, Delete**; multi-select is deferred, keep single-select for Phase 5 (Apple simplicity).
- Sort: by name (A–Z) and modified (newest) — small "Sort" menu in toolbar overflow, not a second toolbar row.

### 4.2 Grid vs list

Same data, same interactions. Toggle persists in `localStorage.vd-view`. Grid for scanning covers/names; list for scanning metadata. Toggle animates the thumb 200ms; content cross-fades `opacity+scale(.995)` 160ms — no layout morph of items.

### 4.3 Breadcrumbs & navigation

Click crumb → navigate to that folder. Keyboard: `⌘↑`/`Alt+↑` = parent. Drop a dragged file onto a crumb → moves current file? Out of scope. Browser back works: navigation uses Inertia visits (`router.get`) so history is real; scroll position restored on back.

### 4.4 Upload

- Primary button opens file picker (multiple). Also drag-and-drop anywhere: on `dragenter` count > 0 show full-window overlay (material: `rgba(255,255,255,.55)` light + `blur(8px)` + dashed accent inset 16px) with upload icon + "Drop to upload to Design / Assets"; `dragover` preventDefault; `dragleave`/`drop` clears; folder drop is ignored (files only, backend is files-only).
- Upload queue = bottom-right floating card 320px (surface, shadow-lg, radius 18), header "Uploading 2 of 5" + collapse chevron. Rows: type icon 24, name 13px truncate, 2px progress bar (accent, determinate when possible, indeterminate shimmer otherwise), percent caption, cancel `✕`. Concurrency 3, 51200 KB per file limit enforced client-side with inline "File is larger than 50 MB" error row. Errors: row turns danger-tint, caption error, "Retry" text button. Success: row checks green for 600ms, then removed; card auto-dismisses with toast "3 files uploaded". Progress uses XHR `upload.onprogress` (fetch lacks upload progress); cancellation aborts request.
- New folder: inline dialog (400px) with name field, "Create" primary; creates in the current folder, appears with a 200ms enter (opacity + `scale(.98)` → 1) and becomes selected. Duplicate names allowed by backend but UI does not special-case.
- Refresh after mutations: optimistic insert/remove + background Inertia reload of the current page; on error, revert and toast.

### 4.5 Context actions

Trigger: kebab (hover/selected/focus) and right-click anywhere on the card/row. Menu: 224px, radius 18, shadow-md, materialize from the trigger (transform-origin at trigger), 160ms, items 32px with 16px icons + shortcuts right-aligned (`caption`). Items: Open (Enter), Rename (F2 / double-click name in list), Move…, Share…, Download, Delete (danger text, separate group below hairline). Keyboard: up/down, Enter, Escape. Menu is `role="menu"`; trigger `aria-haspopup="menu"`, `aria-expanded`.

- Rename: inline dialog, input prefilled with name selected up to extension; Enter submits, Esc cancels; validation = same rules as create (1–255, required).
- Move: dialog with folder tree (single column, indented, expandable, current folder excluded, root "My Drive" option); disabled destinations = current folder and its descendants. Confirm "Move here". Backend `PATCH /folders/{id}` + `parent_id`; files moving is not in the API yet → **Move for files requires a backend delta** (see §7); Phase 5 can ship selectable-based folder move and file move once `PATCH /files/{id}` exists.
- Share: see §4.6. Download: `GET /files/{id}` (link click downloads; for images, preview instead?). For folders, no download (no zip backend) → menu hides Download for folders. Delete: confirm dialog naming cascade for folders ("Delete 'Design'? 12 files and 3 folders inside will be permanently deleted.") red filled "Delete folder"; files confirm simpler ("Delete 'brief.pdf'? This can't be undone.").

### 4.6 Share dialog

Sheet 480px (desktop centered; mobile bottom sheet). Title "Share 'brief.pdf'" + close.

- **People** tab: input "Add people by email" with a 3-result autocomplete popover (avatar, name, email), role select (Viewer/Editor), "Share" button (disabled until a valid user is picked). Existing shares list: avatar, name + email, role dropdown, remove `✕` (revokes). Empty: "Not shared with anyone yet." Helper copy: "People you share with can view or edit."
- **Link** tab (files only): toggle "Anyone with the link", role (Viewer/Editor), expiry segmented ("24 hours", "7 days", "30 days", "Never"), copy button with 2s "Copied" swap, note "Anyone with this link can view and download. The link works until it expires." Folder tab shows "Folder links aren't supported yet." muted state (matches backend limit).
- Copy-link for existing `token` shares; expires_at shown as relative ("Expires in 6 days", warning color <24h).
- Errors map from API: duplicate share → inline "Already shared with this person."; self-share → "You already own this item."; not owner → dialog closes and toast "You don't have permission to share this item." (API returns 404).

### 4.7 Preview modal

Backdrop `rgba(0,0,0,.82)` + `blur(8px)`; enter opacity+`scale(.985)` 260ms. Top bar: type icon + name (`heading`) + caption "2.4 MB · PNG · Modified 2 days ago"; actions: Open in new tab (images/pdf), Download, Share, Close. Content:
- Images: `object-fit: contain`, max 92vw/78vh, radius 12, shadow-lg, double-click zoom toggle? Keep simple: click to zoom 1.5× centered, click again reset (transform-only, 200ms). Arrow keys navigate siblings (prev/next chevrons appear on hover, keyboard always).
- PDF: `<iframe>` on `GET /files/{id}` (inline `Content-Disposition` may force download; if so show a "Open PDF" fallback card with explanation — verify during implementation).
- Text: fetch `GET /files/{id}`, render `<pre>` mono 13/20 on surface, max 72ch; truncate at 512 KB with "Open original".
- Video/audio: native `<video controls>`/`<audio controls>` with accent tint poster area.
- Unknown: card with icon + "No preview available" + Download button.
- Fetch text via `Accept: text/*`; guard against HTML/SVG injection (render as text only, never `dangerouslySetInnerHTML`).
- Esc closes; backdrop click closes; focus trapped; body scroll locked.

### 4.8 Shared with me

Title "Shared with me", caption "Items others have shared with you." Sections: People-shared list (grantor avatar, item name, role chip, expiry). Clicking a shared folder navigates into it (backend allows it); clicking a shared file opens preview. Link shares are not listed here (no endpoint), only user shares (`GET /shared`). Empty state: "Nothing shared with you yet. When someone shares a file or folder, it shows up here."

### 4.9 Recent

`GET /files?all=true&sort=recent&page=1` — **needs `sort` param (backend delta)**. UI groups by "Today", "Yesterday", "Earlier this week", "Older" from `updated_at`; rows are full-width list rows with location column (breadcrumb path — needs parent path; fallback: show folder name only or omit location if not resolvable with current API → show type + size + updated). Phase 5 decision: show recent files without location column; caption uses size + updated. Empty: "No recent files."

### 4.10 Search

Search field expands on focus (240 → 320px, 160ms width — the one intentional layout animation, capped). Debounced 250ms, `GET /files?all=true&q=…` and `GET /folders?all=true&q=…` in parallel; results page (Inertia visit to `/search?q=` or client-side?) — **Phase 5 ships client-side search results panel** under the toolbar: grouped "Folders" then "Files" with counts, "N results for “report”" caption, Enter opens first result. No result: "No matches for “report”." + hint. Escape clears. Highlight matched substring in names with `accent` background at 12% (no bolding layout shift). Pagination: "Show more" button appends next page.

### 4.11 Public share page (`/shared/{token}`)

Guest, no app shell. Minimal top bar: VeloDrive wordmark + "Shared by {owner name?}" — backend returns no owner in `publicShare`; show only brand and "Shared file" caption (or add owner to DTO — small backend delta, see §7). Centered card 520px radius 28 surface shadow-lg: large type tile 72, file name (`title`, wraps), caption "PDF · 2.4 MB", primary large Download button with download icon, secondary "Preview" (images only; opens preview modal on this page). Expiry line under button: "This link expires in 6 days." Expired/unknown token: same card, clock icon in warning tint, title "This link has expired", body "Ask the owner for a new link.", ghost "Go to VeloDrive" → `/`. Rate limited: warning icon, "Too many downloads. Try again in a minute." (HTTP 429). Page background: canvas with subtle radial accent tint at 6% behind card.

### 4.12 Auth (login / register) — required prerequisite

The framework leaves login/registration routes to the app; without them the drive is unreachable in a browser. Phase 5 therefore ships `/login` and `/register` (plus `/logout`) as part of the UI, with routes named `login` (framework redirects guests there) and `dashboard`/`home` pointing at the drive.

Split layout ≥900px: left 54% canvas panel with brand mark, `display` line "Your files, in motion." + caption "Everything you own, one calm surface." and a faint grid motif (1px lines at 4% ink, radial accent glow at 8%); right 46% surface panel centered form card 380px: title `title` "Sign in to VeloDrive", fields Email, Password (with show/hide icon button), "Remember me" checkbox + "Forgot password?" (out of scope → hidden until Phase 6), primary "Sign in", divider, "New to VeloDrive? Create an account". Field errors inline under fields; credential failure: form-level danger caption above fields + `aria-live`. Loading: button shows inline 16px spinner and keeps width (no layout shift). Register: Name, Email, Password, Confirm password; inline validation; success logs in and lands on My Drive. On mobile, panel only (brand compressed to a 28px mark + wordmark header).

### 4.13 States

- **Loading**: skeletons matching final layout (grid: 8 cards; list: 6 rows), 1.6s pulse, no layout jump.
- **Empty folder**: centered illustration (open folder outline), title "This folder is empty", caption "Upload files or create a folder to get started.", primary "Upload files" + ghost "New folder".
- **Empty search**: "No matches for “…”" + caption "Try a different name, or check Shared with me."
- **Error**: inline banner (danger tint, radius 12, 1px danger border at 30%) with message + "Try again"; document-level 404/500 use the existing `Error` page restyled to tokens.
- **Offline**: (Phase 6) skip.

## 5. Interaction rules

- **Press feedback on pointer-down**, not click; `transform: scale(.97)` 100ms; release commits.
- **Click selects; double-click opens** (file → preview, folder → navigate). Enter opens the selected item. Space toggles selection in list? Keep: arrows move focus, Enter opens, `⌘/Ctrl+A` selects all? Single-select Phase 5 → skip select-all.
- **Right-click** opens the same context menu at pointer, clamped to viewport.
- **Keyboard**: arrow keys move roving tabindex through cards/rows; Enter opens; `F2` rename; `Delete`/`Backspace` confirm delete; `⌘/Ctrl+K` or `/` focuses search; `Alt+←` back, `Alt+↑` parent; Tab order: sidebar → toolbar → content.
- **No layout shift**: hover actions are absolutely positioned; selection ring is inset/box-shadow; toolbar reserved for selection bar height.
- **Hover only where a pointer exists** (`@media (hover: hover)`); touch gets no sticky hover.
- **Drag & drop upload** supports dragging over cards? No — dropping a file *onto a folder card* moves the OS file? Out of scope. Dropping always uploads to the current folder.
- **Optimistic mutations** for rename/create/delete/share with rollback + error toast on failure.
- **Never block input during transitions**; Escape closes the topmost layer immediately.

## 6. Accessibility & adaptation

- Contrast: body text ≥ 4.5:1 (ink on canvas 16.9:1, ink-2 on canvas 5.6:1, accent on white 4.6:1 for large/UI; accent used for text only at ≥15px 500 → verify 4.5 for captions; primary button white on `#0071E3` = 4.8:1). Never `ink-3` for essential text.
- Focus visible: 3px `--vd-focus` ring + 2px offset on every interactive element; roving tabindex in grid.
- Dialogs: `role="dialog" aria-modal="true"`, labelled by title, focus trap, Escape, restore focus.
- Menus: `role="menu"`, `menuitem`, arrow keys, type-ahead.
- Live regions: uploads `aria-live="polite"` aggregated ("2 of 5 uploaded"); toasts `role="status"`; errors `role="alert"`.
- Dropzone: announce drag state once; keyboard path always available (Upload button).
- Keyboard shortcut hints in menus (`caption`, ink-3, right aligned).
- `prefers-reduced-motion`: fades only; `prefers-reduced-transparency`: solid surfaces, no blur; `prefers-contrast: more`: 1px ink hairline borders, stronger text.
- Dynamic type: all sizes in `rem`, spacing in `rem`, layouts reflow (grid minmax in rem).
- Touch targets ≥ 44px on touch (rows 56px, buttons 36 visual but 44 hit area).
- Mobile: bottom tab bar (My Drive / Shared / Recent) replaces sidebar, 64px + safe-area; toolbar single row (breadcrumb truncate + search icon + overflow); grid 2 columns; dialogs become bottom sheets; upload queue card full-width above tab bar; context menu becomes action sheet.

## 7. Data contract & required backend deltas

Phase 5 UI renders from Inertia page props (initial data) and mutates through the existing JSON endpoints.

**New Inertia page handlers/routes** (Phase 5): `GET /login`, `POST /login`, `GET /register`, `POST /register`, `POST /logout`; authenticated `GET /drive`, `GET /drive/{folder}`, `GET /shared-with-me`, `GET /recent`, `GET /search`, guest `GET /shared/{token}` (Inertia page); `/` redirects to `/drive` (authed) or `/login` (guest). Shared props must include `auth.user {id,name,email}` and `flash`.

**Small backend deltas needed** (all additive, scope-conscious):
1. **Share by email lookup**: share dialog autocompletes people by email. Add `GET /users?q=` (owner-authenticated, returns up to 5 `{id,name,email}`, excludes self). Alternative: accept `email` in `POST /shares`; the lookup endpoint keeps the existing `grantee_id` contract intact and is reused for "Shared with me" names. Recommend the lookup endpoint.
2. **File move/rename**: move dialog needs `PATCH /files/{id}` accepting `original_name` and/or `folder_id` (folder move already exists). Without it, file move/rename is unavailable; Phase 5 could ship folder rename/move only. Recommend adding `PATCH /files/{id}` (owner/editor policy) because the context menu is specified for files too.
3. **Recent**: `GET /files?all=true&sort=recent` (order by `updated_at` desc) — one query param on the existing index.
4. **New folder from upload button**: already covered by `POST /folders`.
5. **Public share DTO**: include `owner.name` (and optionally `folder` info) in `GET /shared/{token}` so the page can say "Shared by Putu" instead of a generic caption. Small DTO addition.
6. **Preview of text files**: text fetch needs the raw response (`GET /files/{id}` already returns the file); ensure `Content-Disposition` stays `attachment` for downloads but preview uses a query flag `?inline=1` (or `Content-Disposition: inline` when `Accept` is text) — confirm during implementation; if not available, use `fetch` + `Blob` which works with attachment disposition. No backend change strictly needed.

**No new frontend dependencies.** Icons: inline SVG components. Progress: XHR. Motion: CSS. State: React `useState`/`useReducer` + Inertia router; no state library.

## 8. Phase 5 build order (for the implementation turn)

1. Tokens + root layout (`AppLayout`: sidebar, toolbar, mobile tab bar) + shared props (`auth.user`, flash, drive props).
2. Auth pages + routes + logout, `/` redirect.
3. Drive grid/list + breadcrumbs + navigation + empty/loading states.
4. Upload (picker + drag-drop + queue), new folder, rename (dialog), move (dialog tree).
5. Context menu + delete confirm + toasts.
6. Share dialog (people/link) + Shared with me + public share page.
7. Preview modal (image/text/pdf/video) + keyboard shortcuts.
8. Search (client-side results panel) and Recent.
9. Responsive pass, dark mode pass, reduced-motion pass, `npm run types:check` + `npm run check` + `npm run build`.

## 9. Prototype

[`docs/design/prototype.html`](docs/design/prototype.html) is a self-contained, no-build reference of this document: tokens, shell, grid/list, selection, hover, context menu, share sheet, upload dropzone + queue, preview, delete confirm, empty state, search results, public share page, login, mobile layout, light/dark. It is a design artifact, not production code — do not import it.

Open it directly (`file://…/docs/design/prototype.html`) or serve `docs/design/` with any static server; no build step. Deep links:

- `#clean` — hide the prototype control bar for presentation.
- `#view=list` — list layout instead of the card grid.
- `#theme=dark` — dark tokens.
- `#state=share|upload|drop|confirm|preview|empty|search` — render a single interaction state.
- `#screen=login|public` — auth and public share pages.
- `#mobile` — phone-frame preview of the responsive layout.

Rendered states live in [`docs/design/screens/`](docs/design/screens/):

| # | State | File |
| --- | --- | --- |
| 01 | Drive grid, light | `01-drive-grid.png` |
| 02 | Drive list, light | `02-drive-list.png` |
| 03 | Search results | `03-search.png` |
| 04 | Share sheet (people) | `04-share-dialog.png` |
| 05 | Upload queue | `05-upload-queue.png` |
| 06 | Drag-and-drop overlay | `06-drop-overlay.png` |
| 07 | Delete confirmation | `07-delete-confirm.png` |
| 08 | File preview | `08-preview.png` |
| 09 | Empty folder | `09-empty-state.png` |
| 10 | Public share page | `10-public-share.png` |
| 11 | Login / auth error state | `11-login.png` |
| 12 | Dark theme | `12-dark-theme.png` |
| 13 | Mobile (phone frame) | `13-mobile.png` |

## 10. Non-goals (Phase 5)

- Trash / restore, file versioning, star/favourites, tags, thumbnails generation, multi-select bulk actions, folder download zip, link-share folders, trash can undo, real-time collaboration, offline mode, animations that move layout, custom fonts.
