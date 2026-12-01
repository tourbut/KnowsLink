// Entry point: loads the Astryx and KnowsLink theme styles, then mounts the app.
import {createRoot} from 'react-dom/client';
import '@astryxdesign/core/reset.css';
import '@astryxdesign/core/astryx.css';
import './themes/built/knowslink.css';
import './page.css';
import {App} from './app.jsx';
import {adoptLayerRules} from './layer-rules.js';

adoptLayerRules();

createRoot(document.getElementById('root')).render(<App />);
