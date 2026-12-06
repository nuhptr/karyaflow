# Style architecture

`main.css` is the only stylesheet registered in `nuxt.config.ts`. It is a composition root: it imports modules and declares no rules of its own. Styles are grouped by **purpose**, not by utility type.

## Layers

- `tokens.css` — single source of truth for colors and fonts (`@theme`).
- `base.css` — element defaults applied once in `@layer base`.
- `layouts/` — styles owned by a Nuxt layout.
- `pages/` — styles owned by a page route.
- `components/` — styles owned by a Vue component.

## Modules

| Module | Purpose |
| --- | --- |
| `layouts/default.css` | Floating canvas shell and mobile top bar |
| `layouts/auth.css` | Auth backdrop, brand block, panel |
| `pages/base.css` | Page section rhythm, alerts, loading, empty states |
| `pages/companies.css` | Companies listing grid |
| `pages/company-overview.css` | Stat and shortcut grids on a company dashboard |
| `pages/employees.css` | Filter bar grid |
| `pages/teams.css` | Team card grid |
| `pages/roles.css` | Role card grid |
| `pages/auth.css` | Login/register titles, form, footer |
| `components/sidebar.css` | Navigation sidebar, section labels, and pinned user profile card |
| `components/buttons.css` | Interchangeable button variants |
| `components/forms.css` | Fields, form grids, checkbox, action rows |
| `components/cards.css` | Entity cards, avatars, stat cards, responsibility list |
| `components/table.css` | Employee table and status pills |
| `components/modal.css` | Native dialog primitives |
| `components/autocomplete.css` | Reka UI autocomplete primitives |

## Rules

- Each file stays under 120 lines and has exactly one reason to change (SRP).
- Styles are declared inside `@layer components` using Tailwind v4 `@apply` and design tokens; templates only reference semantic class names.
- Add a variant by composing existing classes rather than changing a component's structure (OCP).
- All variants of a role share the same base contract, so they are substitutable (LSP).
- Templates depend on semantic class names, never on raw Tailwind declarations (DIP/ISP).
- Keep raw Tailwind classes only for one-off values with no reusable role.
