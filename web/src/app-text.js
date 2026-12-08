// The few labels only the web app needs (theme mode, loading, a failed call). Every other string is template text
// from src/i18n/dict.json; add here only what no server page ever said.
const text = {
  '화면 모드': 'Display mode',
  '화면: 시스템': 'Theme: System',
  '화면: 밝게': 'Theme: Light',
  '화면: 어둡게': 'Theme: Dark',
  '불러오는 중': 'Loading',
  '선택하세요': 'Select',
  '서버에 연결하지 못했습니다. 잠시 뒤 다시 시도하세요.': 'Could not reach the server. Try again shortly.',
  '화면을 열지 못했습니다.': 'This page could not be opened.',
  '에이전트 관리': 'Manage agents',
  '에이전트 연결': 'Connect an agent',
  '마지막 사용 {n}': 'last used {n}',
  '확인할 것': 'Needs you',
  '받은 친구 요청 {n}건': 'Friend requests: {n}',
  '지금 확인할 것이 없습니다.': 'Nothing waits for you.',
  '친구 {n}명': 'Friends: {n}',
  '최근 메시지': 'Recent messages',
};

export function appText(lang, ko) {
  return lang === 'en' ? (text[ko] ?? ko) : ko;
}
