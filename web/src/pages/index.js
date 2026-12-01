// Screen components by the server's template name (the page field of a /web/api answer).
import {pages as start} from './start.jsx';
import {pages as connect} from './connect.jsx';
import {pages as agents} from './agents.jsx';
import {pages as talk} from './talk.jsx';

export const pages = {...start, ...connect, ...agents, ...talk};
