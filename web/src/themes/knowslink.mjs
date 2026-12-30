// KnowsLink brand (Graphite): near-neutral grays with an ink accent, made by themePalette from two seeds.
// Dark mode lifts the accent to a light gray so the primary button reads as light-on-dark, not another gray.
// System fonts only: CSP allows no font-src, so no web font file is ever loaded.
import {defineTheme} from '@astryxdesign/core/theme';
import {themePalette} from '@astryxdesign/core/palette';
import {neutralTheme} from '@astryxdesign/theme-neutral';

const sans = '"Apple SD Gothic Neo", "Segoe UI", system-ui, sans-serif'; // same stack as the template pages
export const knowslinkTheme = defineTheme({
  name: 'knowslink',
  extends: neutralTheme,
  palette: themePalette({accent: '#2B2F36', neutral: '#71717A', vibrancy: 10}),
  // on-accent does not follow an accent override (defineTheme docs), so both are set as one pair; the focus ring
  // takes the same ink so nav items, buttons and links show one ring color.
  tokens: {
    '--color-accent': ['#2B2F36', '#E4E4E7'],
    '--color-on-accent': ['#FFFFFF', '#18181B'],
    '--focus-outline-color': ['#2B2F36', '#E4E4E7'],
    // Buttons and inputs in the page body are at least 44px high (service-member-ui.md, SAR-UX-ISSUES-002 U7-A).
    '--size-element-md': '44px',
    '--size-element-lg': '48px',
  },
  typography: {
    body: {family: 'Malgun Gothic', fallbacks: sans},
    heading: {family: 'Malgun Gothic', fallbacks: sans},
    code: {family: 'ui-monospace', fallbacks: 'SFMono-Regular, Consolas, monospace'},
  },
  radius: {base: 4, multiplier: 0.75},
});
