// Astryx 0.7.17 Layer adds its position-try rules as an inline <style id="astryx-layer-slide-rules">, which the CSP
// (style-src 'self') blocks. The same rules go in as a constructed sheet (CSSOM, outside style-src), and a marker with
// that id makes ensureSlideRules find it and add nothing.
// shortcut: imports a file outside the package exports; recheck on an Astryx upgrade.
import {SLIDE_RULES_ID, slideRulesCss} from '../node_modules/@astryxdesign/core/dist/Layer/layerSlideRules.js';

export function adoptLayerRules(doc = document) {
  if (doc.getElementById(SLIDE_RULES_ID)) return;
  const sheet = new doc.defaultView.CSSStyleSheet();
  sheet.replaceSync(slideRulesCss());
  doc.adoptedStyleSheets = [...doc.adoptedStyleSheets, sheet];
  const marker = doc.createElement('meta');
  marker.id = SLIDE_RULES_ID;
  doc.head.append(marker);
}
