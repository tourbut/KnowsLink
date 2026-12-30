// The display mode choice: light, dark or the system setting; it stays in this browser only.
import {Selector} from '@astryxdesign/core/Selector';
import {appText} from './app-text.js';
import {useApp} from './ui.jsx';

export default function ModeBox({size = 'sm'}) {
  const {lang, mode, setMode} = useApp();
  const options = [
    {value: 'system', label: appText(lang, '화면: 시스템')},
    {value: 'light', label: appText(lang, '화면: 밝게')},
    {value: 'dark', label: appText(lang, '화면: 어둡게')},
  ];
  return <Selector label={appText(lang, '화면 모드')} isLabelHidden size={size} options={options} value={mode} onChange={setMode} />;
}
