// Mounts the app; its own chunk, so the opening screen's data request does not wait for it.
import {createRoot} from 'react-dom/client';
import {App} from './app.jsx';
import {adoptLayerRules} from './layer-rules.js';

adoptLayerRules();

createRoot(document.getElementById('root')).render(<App />);
