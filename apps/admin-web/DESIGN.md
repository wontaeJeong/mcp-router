# MCP Router Admin Design Contract

## 0. Research Log

- Reference: Linear-inspired dark operational tooling. Its near-black luminance stack, sparse indigo action color, technical mono metadata, and dense navigation fit a control plane without copying its brand.
- Direction: a quiet observatory. The canvas is near-black, panels lift through luminance rather than heavy shadows, and route health is the only saturated signal. The memorable moment is the route detail workspace: configuration, rules, and preview read as one focused operational surface.

## 1. Foundations

- Canvas: `--canvas`; panels: `--panel`, `--surface`, `--surface-hover`; all colors are CSS variables declared in `styles.css`.
- Accent is reserved for primary actions and active navigation. Status colors are semantic only.
- Spacing uses `--space-1` through `--space-8` on a 4px base. Radius uses `--radius-sm`, `--radius-md`, and `--radius-pill`.
- Type uses `ui-sans-serif` for interface text and `ui-monospace` for identifiers, URLs, pointers, and JSON. Type scale: `--text-xs` through `--text-2xl`.

## 2. Layout

- Desktop has a fixed left rail and a single scrollable workspace. Mobile turns the rail into a compact top navigation and stacks all split panes.
- Content uses a 1200px reading boundary, compact toolbars, and low-contrast separators. Tables collapse to labeled rows at narrow widths.

## 3. Interaction And Motion

- Buttons and rows transition only `background-color`, `border-color`, `color`, `opacity`, and `transform` over `--motion-fast`.
- Focus uses the visible `--focus-ring`; all controls retain native semantic elements and labels.
- `prefers-reduced-motion` removes transitions.

## 4. Accessibility Constraints

- Minimum 44px touch targets for top-level navigation and primary actions.
- Status always has text in addition to color. Errors are announced with `role="alert"`.
- Drawers use `aside` with a labelled heading; sensitive values are never rendered.

## 5. Reusable Primitives

- `Button`: primary, quiet, danger, and loading states.
- `Panel`: default and recessed variants for grouped operations.
- `Field`: label, hint, input, invalid state.
- `Status`: enabled, disabled, success, warning, and failure text states.
- `DataState`: loading, error, and empty data states.

## 6. Accepted Debt

- The current OpenAPI contract models `upstreamSecret` as an open object. The UI submits `{ bearerToken }` or `{ headers }` as a write-only value; integration must align Session B's parser and document these variants explicitly before release.
- No icon package is a dependency; compact text labels are used instead of decorative icons.
