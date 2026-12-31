---
id: via54lab-uix-design-standard-llm
version: 7.2.0
status: canonical
audience: [llm, ai-agent, code-generator, skill, ide-copilot]
visual_anchor: via54.net (Marvis Porcelain Daylight x Apple Liquid Glass x Signal Blue #0866FF)
dtcg_tokens: ../tokens/via54lab-design-system.dtcg.json
brand_manifest: ./via54Lab_Brand_Assets_Machine.json
apple_copy_styleguide: ./via54Lab_Apple_Copy_Styleguide.json
human_edition: ./via54Lab_UIX_Design_Standard_v7_Human.md
human_pdf: ./via54Lab_Brand_UIX_Standard_v7_Human.pdf
lan_ssot_url: http://10.0.0.197:5000/portal/assets/tokens/via54Lab_UIX_Design_Standard_v7_LLM.md
standards_synthesized: [GitHub Primer, HuggingFace Hub, Figma UI3, W3C DTCG 2025.10, Tencent TDesign, Marvis HIG, Apple HIG]
---

# via54Lab UI/UIX & Brand Specification v7.2 (LLM / Agent Executable Contract)

> **Purpose**: Load this document into ANY LLM, coding agent, or system prompt when building, refactoring, or auditing ANY via54Lab web app, NAS portal, desktop GUI, OS theme, browser extension, or CLI/TUI.
> **Normative terms**: `MUST`, `MUST NOT`, `SHOULD` follow RFC-2119.

---

## 1. Visual Identity Core (Non-Negotiable Defaults)

- **Primary aesthetic**: Calm, high-clarity scientific instrument. **Marvis Porcelain Daylight** is the default light theme; **Carbon Dark** is the default dark theme for apps/desktops; **Cosmic Navy Dark** is reserved for NOC telemetry screens, dark heroes, and brand covers.
- **Color balance rule**: `≥ 75%` neutral porcelain/carbon surface + dark ink; Signal Blue (`#0866FF` light / `#0A84FF` dark) strictly for focus, active states, links, and primary highlights. Primary button pills `MUST` use high-contrast ink (`#111318` on light, `#F5F7FA` on dark) rather than neon gradients.
- **Brand essence**: `via54Lab · Scalable Automation Lab` — Local-first sovereign AI systems.

---

## 2. Canonical Design Tokens (Exact Values)

### 2.1 Color Modes

| Token (`--v54-*`) | Light: Porcelain (Default) | Dark: Carbon | Cosmic: NOC Only |
| :--- | :--- | :--- | :--- |
| `--v54-bg` / `surface-0` | `#F5F6F8` | `#111215` | `#040D24` |
| `--v54-card` / `surface-1` | `#FFFFFF` | `#1D1E22` | `#091536` |
| `--v54-subtle` / `surface-2` | `#EEF0F4` | `#25272D` | `#0F204B` |
| `surface-3` | `#E8F0FC` | `#2C2E35` | `#162B61` |
| `--v54-border` | `rgba(0,0,0,0.07)` | `rgba(255,255,255,0.08)` | `rgba(56,189,248,0.16)` |
| `--v54-border-strong` | `rgba(0,0,0,0.12)` | `rgba(255,255,255,0.14)` | `rgba(56,189,248,0.38)` |
| `--v54-text` / `text-primary` | `#111318` | `#F5F7FA` | `#F4F8FF` |
| `--v54-text-secondary` | `#4B5565` | `#A8B0BE` | `#CBD9F2` |
| `--v54-text-muted` | `#7A8496` | `#768092` | `#8EA6D0` |
| `--v54-accent` | `#0866FF` | `#0A84FF` | `#38BDF8` |
| `--v54-accent-hover` | `#0052D9` | `#409CFF` | `#7DD3FC` |
| `--v54-accent-soft` | `rgba(8,102,255,0.10)` | `rgba(10,132,255,0.16)` | `rgba(56,189,248,0.16)` |
| `--v54-pill-ink` / `pill-text` | `#111318` / `#FFFFFF` | `#F5F7FA` / `#111215` | `#0866FF` / `#FFFFFF` |
| `--v54-green` / `-ink` | `#34C759` / `#167934` | `#30D158` / `#6CE48A` | `#34D399` / `#6CE48A` |
| `--v54-amber` / `-ink` | `#FF9500` / `#9A5500` | `#FF9F0A` / `#FFC057` | `#FBBF24` / `#FFC057` |
| `--v54-red` / `-ink` | `#FF3B30` / `#B42318` | `#FF453A` / `#FF827A` | `#F87171` / `#FF827A` |
| `--v54-purple` / `-ink` | `#AF52DE` / `#7D2BA8` | `#BF5AF2` / `#DA98FB` | `#A78BFA` / `#DDD6FE` |
| `--v54-glass` (chrome only) | `rgba(255,255,255,0.76)` | `rgba(28,29,34,0.76)` | `rgba(9,21,54,0.80)` |
| `--v54-focus-ring` | `0 0 0 3px rgba(8,102,255,0.28)` | `0 0 0 3px rgba(10,132,255,0.36)` | `0 0 0 3px rgba(56,189,248,0.38)` |

### 2.2 Signal Blue 10-Step Ramp
`50:#EEF5FF` · `100:#D9E8FF` · `200:#B8D4FF` · `300:#85B8FF` · `400:#4D97FF` · `500:#1E88FF` · **`600:#0866FF`** · `700:#0047D6` · `800:#003EC4` · `900:#071842` · `950:#040D24`.

### 2.3 Product Suite Family Accents (`tool_registry.json v7.0`)
- `core`: `#0A84FF → #0866FF → #0B2A7A` (fold `#7DD3FC`)
- `productivity`: `#38BDF8 → #0EA5E9 → #1D4ED8` (fold `#BAE6FD`)
- `science`: `#2DD4BF → #14B8A6 → #0F5E59` (fold `#99F6E4`)
- `creative`: `#A78BFA → #7C3AED → #4C1D95` (fold `#DDD6FE`)
- `ai`: `#22D3EE → #0891B2 → #164E63` (fold `#A5F3FC`)
- `portal`: `#1E3A8A → #0F1E4A → #050B1E` (fold `#38BDF8`)

### 2.4 Typography, Grid, Concentric Radii & Motion (v7.1 Self-Hosted Variable WOFF2)
- **Self-Hosted Fonts CSS**: `fonts/via54lab-fonts.css` (`http://10.0.0.197:5000/portal/assets/tokens/fonts/via54lab-fonts.css` — bundles `via54 Inter`, `via54 Space Grotesk`, `via54 JetBrains Mono` SIL-OFL variable WOFF2, zero Google Fonts dependency).
- **Display**: `"via54 Space Grotesk", "via54 Inter", "PingFang SC", "HarmonyOS Sans SC", "MiSans", "Noto Sans SC", "Source Han Sans SC", "Hiragino Sans GB", "Microsoft YaHei UI", sans-serif` (`text-wrap: balance`)
- **Sans**: `"via54 Inter", "PingFang SC", "HarmonyOS Sans SC", "MiSans", "Noto Sans SC", "Source Han Sans SC", "Hiragino Sans GB", "Microsoft YaHei UI", sans-serif` (`font-feature-settings: "cv02" 1, "cv03" 1, "cv04" 1, "cv11" 1, "ss01" 1`)
- **Editorial Serif**: `"Noto Serif SC", "Source Han Serif SC", "Songti SC", Georgia, serif` (manifestos/quotes only)
- **Mono**: `"via54 JetBrains Mono", "Maple Mono", "JetBrains Mono", "SF Mono", "Cascadia Code", "Noto Sans SC", ui-monospace, Consolas, monospace` (`font-feature-settings: "liga" 1, "calt" 1, "zero" 1; font-variant-numeric: tabular-nums lining-nums;`)
- **Global Rules**: `font-optical-sizing: auto; font-synthesis: none; text-autospace: normal; line-break: strict;` — NEVER place `Microsoft YaHei UI` before `Noto Sans SC` / `HarmonyOS Sans SC` / `PingFang SC`, and NEVER load Google Fonts from China/LAN surfaces.
- **Scale**: Hero `clamp(2.125rem,4vw,3.25rem)` · H1 `32px` · H2 `24px` · H3 `20px` · Title `17px` · Body `15px (lh 1.58–1.65)` · SM `13px` · Label `12px` · Micro mono `10.5–11px` (charts/badges only).
- **Spacing (8pt/4px)**: `4, 8, 12, 16, 20, 24, 32, 40, 48, 64 px`. Container max `1280px`. Navbar height `60px` (logo `28–30px`). Min touch target `44px`.
- **Concentric Radii (`R_outer = R_inner + padding`)**: Shell/Modal `24px` · Card Lg `20px` · Card `16px` · Control `12px` · Input `10px` · SM `8px` · Pill `9999px`.
- **Motion**: Spring `cubic-bezier(0.22,1.18,0.36,1)` · Standard `cubic-bezier(0.25,0.1,0.25,1)` · `fast=150ms` · `std=240ms` · `slow=380ms`.
- **Shadows (no neon glows)**: `xs: 0 1px 3px rgba(0,0,0,.03)` · `sm: 0 2px 8px rgba(0,0,0,.04)` · `md: 0 12px 32px rgba(0,0,0,.06)` · `lg: 0 20px 48px rgba(0,0,0,.09)`.

---

## 3. Hard Invariants (R1–R13 — MUST NOT Violate)

- **R1 (Dual Theme)**: MUST expose explicit UI toggle for Light and Dark themes (never rely solely on `prefers-color-scheme`).
- **R2 (3-State Mode)**: MUST support `light | dark | system`.
- **R3 (Bilingual i18n)**: MUST support `zh-CN` (source) and `en-US` (dictionary fallback to Chinese, zero runtime error on missing key).
- **R4 (Persistence)**: MUST persist in `localStorage['via54_theme']` and `localStorage['via54_lang']` (CLI/desktop: config file or `VIA54_THEME`/`VIA54_LANG`).
- **R5 (Zero FOUC)**: Web `<head>` MUST include a synchronous blocking bootstrap script setting `data-theme` and `lang` before first paint (never `defer`).
- **R6 (Token Only)**: MUST consume `--v54-*` CSS vars or W3C DTCG JSON tokens. MUST NOT hardcode ad-hoc hex colors in components.
- **R7 (Untranslated Brands)**: MUST keep `via54`, `via54Lab`, `via54Nexus`, `via54SciForge`, `via54Helm`, `via54SocialROI`, `via54MedSlide`, `via54MindNote`, `via54Download` verbatim in English & Chinese UIs.
- **R8 (Accessibility & Contrast)**: Body text and buttons MUST meet WCAG 2.2 `≥ 4.5:1` (large/UI `≥ 3:1`). Theme/lang switches MUST include `role="group"`, `aria-pressed`, and visible `:focus-visible` ring.
- **R9 (4-Tier Responsive Logos)**:
  - Height `≥ 64px` (Hero/Cover/README): `via54lab-lockup-horizontal[-dark].svg` (with subtitle)
  - Height `24–48px` (Navbar/Header): `via54lab-lockup-navbar[-dark].svg` (**MUST NOT include subtitle**, `whitespace-nowrap`)
  - Vertical/Splash `≥ 160px`: `via54lab-lockup-vertical[-dark].svg`
  - Micro `≤ 28px` / Favicon / Icon: `via54lab-mark[-squircle|-dark|-mono-black|-mono-white].svg`
  - Dark backgrounds MUST use `-dark` variants; clear space `≥ 0.25X`; never stretch, tilt, or add conflicting patterns.
- **R10 (Glass Chrome Only)**: `backdrop-filter: blur(24px) saturate(180%)` is ONLY allowed on sticky headers, floating docks, modals, and popovers. Reading cards, data tables, and chart tooltips MUST have opaque solid backgrounds.
- **R11 (Data & Charts)**: Numeric KPIs, ports, latencies, and currency MUST use `font-variant-numeric: tabular-nums`. Prefer lightweight inline SVG charts with solid tooltips, real colored legend dots (never all-grey), and `<clipPath>` rounded segmented bars.
- **R12 (Motion & Native Primitives)**: MUST honor `@media (prefers-reduced-motion: reduce)`. Modals SHOULD use native `<dialog closedby="any">`. Interactive elements MUST define all 8 states (`default`, `hover`, `active`, `focus-visible`, `disabled`, `loading`, `empty`, `error`). Minimum touch target `44px`.
- **R13 (Apple Human-Language Copy Gate — 说人话)**: UI titles, subtitles, navigation items, KPI labels, and buttons MUST speak directly to the user in plain, outcome-first language (see `./via54Lab_Apple_Copy_Styleguide.json`). MUST NOT expose internal implementation jargon (`AES-256-GCM`, `?mode=ro + AST`, `Basic Auth`, `归一化`, `耗散代谢`, `双核闭环`, `FTS5`, `LiteLLM`) in user-facing headings/subtitles. MUST NOT use red error badges (`X`) for intentionally unconfigured or standby items — use calm neutral muted badges (`待命` / `Standby`). MUST NOT mix untranslated English table headers into Chinese UI.

---

## 4. Platform Integration Contracts

- **Web / HTML**: Block-load theme script in `<head>`, link `via54-marvis-hig.css` + `via54-ui-kit.css`, mount `[data-v54-theme-host]` & `[data-v54-lang-host]`, annotate text with `data-i18n`.
- **Tailwind v4 / React**: Import `via54-tailwind-bridge.css`; map classes to `--v54-*` semantic tokens so light/dark switches instantly without rebuilding CSS.
- **Synology NAS / Low-Power 2-Core**: MUST degrade gracefully — avoid full-screen SVG blur filters and heavy runtime chart libraries; serve pre-compressed `.gz` static assets.
- **Windows 11 / Desktop GUI (WinUI 3, Tauri, PySide6, Tkinter)**: Read `tokens/via54-desktop-palette.json` (`light` / `dark` keys) and `themes/windows-terminal-via54lab.json`; background tasks MUST run hidden (`via54-run.exe`).
- **Linux (Ubuntu GNOME / Wayland / GTK4 / Qt6)**: Apply `themes/linux-gtk4-via54lab.css` (`@define-color` overrides) or equivalent Qt6 QSS semantic colors.
- **macOS (SwiftUI / Ghostty / iTerm2)**: Use `themes/macos-swiftui-via54lab.json`; allow native `.ultraThinMaterial` ONLY on sidebars/toolbars.
- **CLI / TUI**: MUST accept `--theme light|dark` and `--lang zh|en` flags and read `VIA54_THEME` / `VIA54_LANG` env vars. Map ANSI status colors cleanly to Signal Blue / HIG Green / Amber / Red.
- **Browser Extensions**: Fixed `390px` (popup) / `520px` (compact panel) layout, `overflow-x: hidden`, Tier 2/4 emblem in single-line header.

---

## 5. Brand Voice & UX Copywriting Contract ("说人话" — Apple Style)

- **Tone**: Calm, precise, user-centric, outcome-first, evidence-grounded (Apple-style restraint). Say what it solves in plain words.
- **Machine Lexicon**: `./via54Lab_Apple_Copy_Styleguide.json` (6 principles, forbidden buzzwords, 30+ jargon→human rewrite pairs, microcopy templates).
- **DO (ZH)**: `"把五台设备，理成一台顺手的机器。"` / `"数据留本机，机密不外泄，重活也能稳稳接住。"` / `"默认思考深度"` / `"只读数据查询"` / `"待命"` (neutral gray)
- **DO (EN)**: `"Five machines. One calm control room."` / `"Runs on your machines. Keeps your secrets. Ships real work."` / `"Default Reasoning Depth"` / `"Read-Only Data Query"`
- **MUST NOT**:
  - Superlative hype (`"颠覆性"`, `"业界领先"`, `"极致体验"`, `"赋能"`, `"闭环"`, `"抓手"`, `"revolutionary"`, `"next-gen magic"`, `"synergy"`).
  - Parenthetical internal jargon in titles (`"在线大模型 API（AES-256-GCM 加密金库）"`, `"严格只读 SQL 查询台（引擎级 ?mode=ro + AST 拦截）"`, `"系统级遥测控制面（Basic Auth）"`).
  - Alarming red `X` error icons for intentionally disabled/standby items.
  - English-only table headers inside Chinese UI mode.
- **Canonical Footer Tagline**:
  - ZH: `"是客人，是伙伴，也是好友。我们把复杂的算法，打磨成趁手、踏实、真正为你省时间的好工具。"`
  - EN: `"Guests, partners, and friends. We turn heavy algorithms into calm, dependable tools that give you your time back."`
- **Locked Emblem**: **D4 Arch-Cut Master** (`/// via` + `54` optical ribbon + architectural `LAB`). NEVER use legacy v5 `A1` plain-54 construction grid.
- **Mascot IP (`Oracle v2` ONLY)**: Use `mascot/oracle_v2/{crystal_aurora,jade_velvet,flocked_plush,obsidian_gold}/{front,front_blink,happy,magic,crystal,sleep}.webp` or `mascot/oracle_v2/fab/oracle-fab-{light,dark}[-hover]-hd.png`. Legacy v1 `mascot/png/` & Dec 15 `mascot/3d/renders/` are archived — MUST NOT use in new deliverables. MUST NOT clutter dense data tables or alert logs.

---

## 6. Minimal Head Bootstrap (Copy-Paste Ready for Web)

```html
<script>
(function () {
  var p = new URLSearchParams(location.search);
  var t = p.get('theme') || localStorage.getItem('via54_theme') || 'system';
  var resolved = t === 'system'
    ? (matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light')
    : (t === 'dark' ? 'dark' : 'light');
  var l = p.get('lang') || localStorage.getItem('via54_lang') || 'zh-CN';
  document.documentElement.setAttribute('data-theme', resolved);
  document.documentElement.lang = l.startsWith('en') ? 'en-US' : 'zh-CN';
})();
</script>
```

---

## 7. Mandatory Agent Pre-Delivery Self-Audit

Before declaring ANY UI task complete, verify:
1. `[ ]` Zero hardcoded hex colors outside token files (`--v54-*` only).
2. `[ ]` Light + Dark + System modes toggle and persist across reload with zero flash.
3. `[ ]` `zh-CN` / `en-US` toggle works; brand names remain untranslated.
4. `[ ]` Logo matches exact height tier (`navbar` without subtitle for `24–48px`).
5. `[ ]` Cards, tables, and tooltips have solid opaque backgrounds; glass only on chrome.
6. `[ ]` Numeric columns use `tabular-nums`; chart legends have colored dots.
7. `[ ]` Contrast `≥ 4.5:1`, `:focus-visible` ring visible, `prefers-reduced-motion` respected.
8. `[ ]` Copy is concise, plain-language, free of marketing fluff.
9. `[ ]` R13 Apple Human-Language Copy verified (zero internal jargon, zero hype, localized Chinese table headers, calm neutral standby badges).
