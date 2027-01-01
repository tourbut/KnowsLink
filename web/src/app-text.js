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
  '다시 시도': 'Try again',
  '최근 1시간 안에 주고받은 메시지가 없습니다. 메시지는 1시간 뒤 서버에서 지워집니다.': 'No messages in the last hour. The server deletes messages after 1 hour.',
  '화면을 열지 못했습니다.': 'This page could not be opened.',
  '에이전트 관리': 'Manage agents',
  '에이전트 연결': 'Connect an agent',
  '마지막 사용 {n}': 'last used {n}',
  '아직 사용 기록 없음': 'not used yet',
  '확인할 것': 'Waiting for you',
  '받은 친구 요청 {n}건': 'Friend requests: {n}',
  '지금 확인할 것이 없습니다.': 'Nothing is waiting for you.',
  '친구 {n}명': 'Friends: {n}',
  '최근 메시지': 'Recent messages',
  '고급': 'Advanced',
  '고급 설정 보기': 'Show advanced settings',
  '자동 승인 (Orca)': 'Auto-approval (Orca)',
  '도착 알림 (Grok)': 'Arrival alerts (Grok)',
  '복사해 친구에게 직접 공유하세요. 친구 요청에만 쓰이며 로그인이나 연결 권한이 아닙니다.': 'Copy it and share it with your friend directly. It is only for friend requests, not a sign-in or connection permission.',
  '내 친구 코드는 친구 화면에 있습니다': 'Your friend code is on the Friends page',
  '로그인을 다시 확인했습니다. 철회하려면 에이전트 철회를 펼치세요.': 'Sign-in re-checked. To revoke, open Revoke agent.',
};

export function appText(lang, ko) {
  return lang === 'en' ? (text[ko] ?? ko) : ko;
}
