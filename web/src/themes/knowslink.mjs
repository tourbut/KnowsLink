import {defineTheme} from '@astryxdesign/core/theme';
import {neutralTheme} from '@astryxdesign/theme-neutral';

// KnowsLink brand (mockup B): the site's teal (#005A62, dark #5CC2C7) as the accent seed, tighter corners.
// System fonts only: CSP allows no font-src, so no web font file is ever loaded.
const sans = '"Apple SD Gothic Neo", "Segoe UI", system-ui, sans-serif'; // same stack as the template pages
export const knowslinkTheme = defineTheme({
  name: 'knowslink',
  extends: neutralTheme,
  color: {accent: ['#005A62', '#5CC2C7'], neutralStyle: 'cool'},
  typography: {
    body: {family: 'Malgun Gothic', fallbacks: sans},
    heading: {family: 'Malgun Gothic', fallbacks: sans},
    code: {family: 'ui-monospace', fallbacks: 'SFMono-Regular, Consolas, monospace'},
  },
  radius: {base: 4, multiplier: 0.75},
});
