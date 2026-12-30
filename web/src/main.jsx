// Entry point: loads the theme styles and asks for the opening screen's data, code and text at once, while the app
// itself (mount.jsx) is still downloading.
import '@astryxdesign/core/reset.css';
import '@astryxdesign/core/astryx.css';
import './themes/built/knowslink.css';
import './page.css';
import {prefetch} from './api.js';
import {loadLang} from './i18n.js';
import {openFailed} from './open-failed.js';
import {groupAt, loadGroup} from './pages/index.js';
import {browserLang} from './view.js';

prefetch(location.pathname + location.search);
// A failure here is not final: the app asks again and shows it.
loadGroup(groupAt(location.pathname)).catch(() => {});
loadLang(browserLang(navigator.language)).catch(() => {});
import('./mount.jsx').catch(() => openFailed(browserLang(navigator.language)));
