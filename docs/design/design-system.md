# OpenDesk — Visual Design System
Status: Accepted  
Issue: #11

## 1. Overview
OpenDesk uses a restrained modern SaaS aesthetic: teal accents, slate neutrals, clear hierarchy, subtle borders and minimal elevation. Both light and dark palettes are specified; light is the approved MVP default. Theme switching (FR-050) remains outside the committed MVP. Use React, Tailwind CSS and shadcn/ui. This specification complements the approved wireframes rather than changing their functionality.

## 2. Design principles
- Prioritise ticket content and clear next actions over decoration.
- Use consistent components across all four roles; navigation reflects permissions but never replaces server-side authorisation.
- Use plain language, visible labels and predictable interactions.
- Avoid decorative gradients, excessive shadows and colour-only status indicators.

## 3. Semantic colour tokens
Use semantic CSS custom properties mapped to Tailwind utilities and shadcn/ui tokens. Never hard-code palette values inside individual components.

| Token | Light | Dark | Purpose |
|---|---|---|---|
| background | #F8FAFC | #0F172A | Application canvas |
| foreground | #0F172A | #F1F5F9 | Primary text |
| card | #FFFFFF | #1E293B | Panels |
| card-foreground | #0F172A | #F1F5F9 | Panel text |
| popover | #FFFFFF | #1E293B | Menus and dialogs |
| popover-foreground | #0F172A | #F1F5F9 | Menu text |
| primary | #0F766E | #5EEAD4 | Primary actions |
| primary-foreground | #FFFFFF | #042F2E | Primary action text |
| primary-hover | #115E59 | #2DD4BF | Hover |
| secondary | #E2E8F0 | #334155 | Secondary actions |
| secondary-foreground | #0F172A | #F1F5F9 | Secondary text |
| muted | #F1F5F9 | #334155 | Subtle surfaces |
| muted-foreground | #475569 | #CBD5E1 | Supporting text |
| accent | #CCFBF1 | #134E4A | Selected navigation |
| accent-foreground | #115E59 | #CCFBF1 | Selected text |
| border | #CBD5E1 | #475569 | Decorative separators |
| input | #64748B | #94A3B8 | Interactive boundaries |
| ring | #0F766E | #5EEAD4 | Focus indicator |
| destructive | #B91C1C | #FCA5A5 | Destructive action |
| destructive-foreground | #FFFFFF | #450A0A | Destructive action text |

### 3.1 Status colours
Each status includes a text label; icons are supplementary. Only Open and Closed are mandatory ticket states.

| Status | Light background / text | Dark background / text |
|---|---|---|
| Open / information | #DBEAFE / #1E40AF | #1E3A8A / #DBEAFE |
| Closed / success | #DCFCE7 / #166534 | #14532D / #DCFCE7 |
| Unassigned / neutral | #E2E8F0 / #334155 | #334155 / #E2E8F0 |
| Warning | #FEF3C7 / #92400E | #78350F / #FEF3C7 |
| Error | #FEE2E2 / #991B1B | #7F1D1D / #FEE2E2 |

## 4. Typography
Use locally hosted Inter (subject to licence verification and inclusion of notices), falling back to system-ui, sans-serif. Use system monospace for ticket references and code. Set root size to 100% and use rem units.

| Role | Size / line height | Weight |
|---|---|---|
| Page title | 1.75rem / 2.25rem | 600 |
| Section heading | 1.25rem / 1.75rem | 600 |
| Card heading | 1rem / 1.5rem | 600 |
| Body and form input | 1rem / 1.5rem | 400 |
| Table and navigation | .875rem / 1.25rem | 400–500 |
| Supporting metadata | .8125rem / 1.25rem | 400 |

Use sentence case, semantic headings and readable line lengths (approximately 65–80 characters for prose). Do not truncate essential ticket content.

## 5. Spacing, shape and elevation
Use a 4px base spacing scale: 4, 8, 12, 16, 20, 24, 32, 40, 48 and 64px (expressed in rem). Page padding: 16px mobile, 24–32px desktop. Card padding: 16–24px. Form field gap: 16px. Radius: 6px inputs/buttons, 8px cards, 12px dialogs, pill for statuses. Use borders for cards and a subtle shadow only for floating menus/dialogs. Avoid fixed content heights.

## 6. Layout and responsiveness
- Desktop (1024px and above): 240px sidebar, 64px minimum header, flexible main content.
- Tablet (768–1023px): collapsible sidebar, flexible content.
- Mobile (320–767px): menu drawer, single-column content, stacked ticket cards instead of wide tables.
- Use min-width: 0 for flexible children and wrap long subjects, URLs and messages. No unintended horizontal scrolling at 320 CSS pixels.
- Ticket detail: chronological conversation, reply composer, metadata and permitted actions; metadata stacks above conversation on narrow screens.
- Authentication: centred form with maximum width 420px, visible labels and privacy link.

## 7. Component specification
| Component | Design and behaviour |
|---|---|
| Button | Primary teal, secondary neutral, outline and destructive variants; minimum 44px recommended touch height; visible hover, active, focus, disabled and pending states. Pending action prevents duplicate submission and retains accessible name. |
| Input / textarea | Visible label, hint and associated error; 44px minimum input height; textarea grows or resizes; never rely on placeholder alone. |
| Select / checkbox / switch | Accessible shadcn primitives, keyboard support, clear selected state; switches only for immediate binary settings. |
| Navigation | Lucide outline icons with text; active item uses accent surface and aria-current; hide unavailable destinations. |
| Ticket table | Semantic headers, reference, subject, status and assignee; explicit links; pagination; mobile cards preserve labels and actions. |
| Ticket message | Author, role where relevant, timestamp and safely rendered plain text; distinguish customer and agent by labels, not colour alone. |
| Status badge | Semantic palette and visible status text; not interactive unless implemented as a labelled control. |
| Dialog | Clear title and description, focus management, Escape where safe, return focus to trigger; destructive confirmation names the affected resource. |
| Alert / toast | Inline errors persist until addressed; toast for supplementary success feedback; live region for status updates; no sensitive data. |
| Loading | Skeleton or progress indicator with accessible loading text; avoid layout shift and preserve existing content where appropriate. |
| Empty state | Explain why content is absent and provide a permitted next action. |
| Error state | Plain-language explanation, retry where appropriate, preserve form input except secrets; never expose internal errors. |
| Pagination | Labelled previous/next controls and current page; disable unavailable actions. |

## 8. Interaction and accessibility
Meet NFR-018–021 and NFR-026–027. Normal text contrast >= 4.5:1, large text >= 3:1, meaningful control boundaries and focus indicators >= 3:1 against adjacent colours. Decorative borders are not sufficient as sole control indicators. Use a visible 2px focus ring with 2px offset; ensure it is not obscured by sticky headers. Provide skip link, landmarks, logical tab order, accessible names, associated validation errors and keyboard-operable dialogs. Support 200% text resizing, 320px reflow and reduced motion. Aim for 44x44px touch targets (WCAG 2.2 AA minimum target size is 24x24 CSS pixels subject to exceptions). Never disable browser zoom or password-manager paste. Test actual rendered states including hover and focus, not just token pairs. Automated axe checks complement manual keyboard, zoom and screen-reader testing.

## 9. Icons and motion
Use Lucide icons, typically 16px inline and 20px navigation; label icon-only controls. Decorative icons are hidden from assistive technology. Use 120–180ms transitions for colour and opacity; respect prefers-reduced-motion and avoid essential information conveyed through animation.

## 10. Implementation conventions
Map semantic tokens to shadcn/ui and Tailwind using the selected supported versions during setup. Use reusable component variants rather than page-specific overrides. Keep both palettes in design tokens; no theme switch is required for MVP. Do not introduce external font/CDN dependencies at runtime. Future custom branding must preserve accessible contrast and semantic status colours. Record component exceptions and test them before merge.

## 11. Validation and acceptance
- Verify palette contrast for intended pairings and all rendered interactive states.
- Review representative authentication, ticket list, conversation and administration screens in both palettes.
- Test 320px, 768px and desktop widths, 200% text resize and keyboard navigation.
- Test loading, empty, error, success and disabled states.
- Verify supported browsers and screen-reader announcements during implementation.
- Obtain project owner approval before marking this document Accepted.

## 12. References
- https://www.w3.org/TR/WCAG22/
- https://ui.shadcn.com/docs/theming
- https://tailwindcss.com/docs/theme
- https://lucide.dev/
- https://rsms.me/inter/

These are reference links, not a claim of completed accessibility testing or dependency licence review.
