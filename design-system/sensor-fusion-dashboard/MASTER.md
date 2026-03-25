# Design System Master File

> **LOGIC:** When building a specific page, first check `design-system/pages/[page-name].md`.
> If that file exists, its rules **override** this Master file.
> If not, strictly follow the rules below.

---

**Project:** Sensor Fusion Dashboard
**Theme:** Void Ops
**Generated:** 2026-03-25
**Category:** Defense / Real-Time Ops Dashboard

---

## Global Rules

### Color Palette

| Role | Hex | CSS Variable |
|------|-----|--------------|
| Background | `#0A0A0F` | `--color-bg` |
| Surface | `#12121A` | `--color-surface` |
| Surface Elevated | `#1C1C2A` | `--color-surface-elevated` |
| Border | `#2A2A3A` | `--color-border` |
| Primary / Success | `#00FF88` | `--color-primary` |
| Data / Info | `#00D4FF` | `--color-data` |
| Danger / Alert | `#FF3366` | `--color-danger` |
| Warning | `#FFAA00` | `--color-warning` |
| Text Primary | `#E0E0E0` | `--color-text` |
| Text Muted | `#6B6B7A` | `--color-muted` |

**Color Notes:** Void Ops — military terminal. #00FF88 for active/success, #00D4FF for data readouts, #FF3366 for critical alerts, #FFAA00 for warnings.

### Typography

- **All text:** JetBrains Mono (single font system)
- **Heading weights:** 500–700
- **Body weights:** 400
- **Data values:** 400, 12–13px, letter-spacing: 0
- **Labels/headers:** 400, 9–10px, letter-spacing: 1.5px, uppercase
- **Google Fonts:** [JetBrains Mono](https://fonts.google.com/share?selection.family=JetBrains+Mono:wght@400;500)

**CSS Import:**
```css
@import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:ital,wght@0,400;0,500;0,700&display=swap');
```

### Spacing Variables

| Token | Value | Usage |
|-------|-------|-------|
| `--space-xs` | `4px` / `0.25rem` | Tight gaps |
| `--space-sm` | `8px` / `0.5rem` | Icon gaps, inline spacing |
| `--space-md` | `16px` / `1rem` | Standard padding |
| `--space-lg` | `24px` / `1.5rem` | Section padding |
| `--space-xl` | `32px` / `2rem` | Large gaps |
| `--space-2xl` | `48px` / `3rem` | Section margins |
| `--space-3xl` | `64px` / `4rem` | Hero padding |

### Shadow Depths

| Level | Value | Usage |
|-------|-------|-------|
| `--shadow-sm` | `0 1px 2px rgba(0,0,0,0.05)` | Subtle lift |
| `--shadow-md` | `0 4px 6px rgba(0,0,0,0.1)` | Cards, buttons |
| `--shadow-lg` | `0 10px 15px rgba(0,0,0,0.1)` | Modals, dropdowns |
| `--shadow-xl` | `0 20px 25px rgba(0,0,0,0.15)` | Hero images, featured cards |

---

## Component Specs

### Border Radius
All elements use sharp corners: `border-radius: 2px` max. No rounded corners.

### Glow Effects
Active/focused elements: `box-shadow: 0 0 8px rgba(0,255,136,0.3)` (primary glow)
Data elements: `box-shadow: 0 0 6px rgba(0,212,255,0.25)` (data glow)
Alert elements: `box-shadow: 0 0 6px rgba(255,51,102,0.3)` (danger glow)

### Buttons

```css
.btn-primary {
  background: #00FF88;
  color: #0A0A0F;
  padding: 10px 20px;
  border-radius: 2px;
  font-family: 'JetBrains Mono', monospace;
  font-weight: 700;
  font-size: 12px;
  letter-spacing: 1px;
  text-transform: uppercase;
  border: none;
  cursor: pointer;
  transition: all 150ms ease;
}
.btn-primary:hover { box-shadow: 0 0 12px rgba(0,255,136,0.5); }

.btn-secondary {
  background: transparent;
  color: #E0E0E0;
  border: 1px solid #2A2A3A;
  padding: 10px 16px;
  border-radius: 2px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
  cursor: pointer;
  transition: all 150ms ease;
}
.btn-secondary:hover { border-color: #00FF88; color: #00FF88; }
```

### Cards / Panels

```css
.panel {
  background: #12121A;
  border: 1px solid #2A2A3A;
  border-radius: 2px;
  padding: 16px;
}
.panel-header {
  font-size: 9px;
  letter-spacing: 1.5px;
  text-transform: uppercase;
  color: #6B6B7A;
  padding-bottom: 8px;
  border-bottom: 1px solid #2A2A3A;
  margin-bottom: 12px;
}
.panel.active { border-color: #00FF8844; box-shadow: 0 0 8px rgba(0,255,136,0.15); }
```

### Inputs

```css
.input {
  background: #0A0A0F;
  border: 1px solid #2A2A3A;
  border-radius: 2px;
  padding: 8px 12px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
  color: #E0E0E0;
  transition: border-color 150ms ease;
}
.input:focus { border-color: #00FF88; outline: none; box-shadow: 0 0 0 2px rgba(0,255,136,0.15); }
```

### Navigation

```css
/* Nav tabs */
.nav-tab { color: #6B6B7A; font-size: 12px; padding: 4px 0; border-bottom: 2px solid transparent; transition: all 150ms; }
.nav-tab:hover { color: #E0E0E0; }
.nav-tab.active { color: #00FF88; border-bottom-color: #00FF88; }

/* Sidebar items */
.sidebar-item { padding: 8px 12px; border-left: 2px solid transparent; border-radius: 0 2px 2px 0; transition: all 150ms; cursor: pointer; }
.sidebar-item:hover { background: #1C1C2A; }
.sidebar-item.active { background: #1C1C2A; border-left-color: #00FF88; }
```

### Status Indicators
```css
.dot-active   { background: #00FF88; width: 8px; height: 8px; border-radius: 50%; }
.dot-degraded { background: #FFAA00; width: 8px; height: 8px; border-radius: 50%; }
.dot-offline  { background: #FF3366; width: 8px; height: 8px; border-radius: 50%; }
```

### Alert Items
```css
.alert-critical { border-left: 2px solid #FF3366; background: rgba(255,51,102,0.08); padding: 8px 10px; }
.alert-warning  { border-left: 2px solid #FFAA00; background: rgba(255,170,0,0.08);  padding: 8px 10px; }
.alert-success  { border-left: 2px solid #00FF88; background: rgba(0,255,136,0.08);  padding: 8px 10px; }
```

### Scrollbars
```css
::-webkit-scrollbar { width: 3px; height: 3px; }
::-webkit-scrollbar-track { background: #0A0A0F; }
::-webkit-scrollbar-thumb { background: #2A2A3A; border-radius: 2px; }
```

---

## Style Guidelines

**Style:** Dark Mode (OLED)

**Keywords:** Dark theme, low light, high contrast, deep black, midnight blue, eye-friendly, OLED, night mode, power efficient

**Best For:** Night-mode apps, coding platforms, entertainment, eye-strain prevention, OLED devices, low-light

**Key Effects:** Minimal glow (text-shadow: 0 0 10px), dark-to-light transitions, low white emission, high readability, visible focus

### Page Pattern

**Pattern Name:** Real-Time / Operations Landing

- **Conversion Strategy:** For ops/security/iot products. Demo or sandbox link. Trust signals.
- **CTA Placement:** Primary CTA in nav + After metrics
- **Section Order:** 1. Hero (product + live preview or status), 2. Key metrics/indicators, 3. How it works, 4. CTA (Start trial / Contact)

---

## Anti-Patterns (Do NOT Use)

- ❌ Light mode default
- ❌ Slow rendering

### Additional Forbidden Patterns

- ❌ **Emojis as icons** — Use SVG icons (Heroicons, Lucide, Simple Icons)
- ❌ **Missing cursor:pointer** — All clickable elements must have cursor:pointer
- ❌ **Layout-shifting hovers** — Avoid scale transforms that shift layout
- ❌ **Low contrast text** — Maintain 4.5:1 minimum contrast ratio
- ❌ **Instant state changes** — Always use transitions (150-300ms)
- ❌ **Invisible focus states** — Focus states must be visible for a11y

---

## Pre-Delivery Checklist

Before delivering any UI code, verify:

- [ ] No emojis used as icons (use SVG instead)
- [ ] All icons from consistent icon set (Heroicons/Lucide)
- [ ] `cursor-pointer` on all clickable elements
- [ ] Hover states with smooth transitions (150-300ms)
- [ ] Light mode: text contrast 4.5:1 minimum
- [ ] Focus states visible for keyboard navigation
- [ ] `prefers-reduced-motion` respected
- [ ] Responsive: 375px, 768px, 1024px, 1440px
- [ ] No content hidden behind fixed navbars
- [ ] No horizontal scroll on mobile
