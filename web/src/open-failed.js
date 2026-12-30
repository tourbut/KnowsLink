// The app's own chunk did not load (a tab from before a redeploy, or no network), so React cannot draw: reload once for
// the new build, and if that does not help show the error page's words and its button in plain elements.
import {appText} from './app-text.js';
import {reloadOnce} from './view.js';

export function openFailed(lang, storage = globalThis.sessionStorage, reload = () => location.reload()) {
  if (navigator.onLine !== false && reloadOnce(storage, reload)) return;
  const add = (tag, text, props) => Object.assign(document.createElement(tag), {textContent: appText(lang, text)}, props);
  const main = add('main', '', {className: 'page open-failed'});
  main.append(
    add('h1', '화면을 열지 못했습니다.'),
    add('p', '서버에 연결하지 못했습니다. 잠시 뒤 다시 시도하세요.', {role: 'alert'}),
    add('button', '다시 시도', {type: 'button', onclick: reload}),
  );
  document.documentElement.lang = lang;
  document.getElementById('root').replaceChildren(main);
}
