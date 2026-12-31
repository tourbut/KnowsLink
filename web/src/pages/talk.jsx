// Conversation, friend and approval screens: human-home, human-friends, human-friend, human-new, human-conversation
// and human-gate of internal/relay/human_pages.go, plus receipt and legacy-home of member_pages.go.
import {useState} from 'react';
import {Banner} from '@astryxdesign/core/Banner';
import {Button} from '@astryxdesign/core/Button';
import {Card} from '@astryxdesign/core/Card';
import {CheckboxInput} from '@astryxdesign/core/CheckboxInput';
import {EmptyState} from '@astryxdesign/core/EmptyState';
import {Code} from '@astryxdesign/core/Code';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Collapsible} from '@astryxdesign/core/Collapsible';
import {Grid} from '@astryxdesign/core/Grid';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {List, ListItem} from '@astryxdesign/core/List';
import {MetadataList, MetadataListItem} from '@astryxdesign/core/MetadataList';
import {RadioList, RadioListItem} from '@astryxdesign/core/RadioList';
import {Selector} from '@astryxdesign/core/Selector';
import {Text} from '@astryxdesign/core/Text';
import {TextArea} from '@astryxdesign/core/TextArea';
import {TextInput} from '@astryxdesign/core/TextInput';
import {VStack} from '@astryxdesign/core/VStack';
import {agentName, tr} from '../i18n.js';
import {appText} from '../app-text.js';
import {ActionForm, AgentLabel, Alerts, MemberShell, NoticeHere, PageTitle, PublicShell, StateBadge, T, useApp, useT} from '../ui.jsx';
import './talk.css';

const enc = encodeURIComponent;
const some = v => Array.isArray(v) && v.length > 0;
const P = ({children, id, muted}) => (
  <Text as="p" id={id} type={muted ? 'supporting' : 'body'}>
    {children}
  </Text>
);
const Details = ({summary, children}) => (
  <Collapsible trigger={summary} defaultIsOpen={false}>
    <VStack gap={2}>{children}</VStack>
  </Collapsible>
);

// agentLabel is human-agent-label as a string for attributes (AgentLabel renders the same text as a node).
function agentLabel(lang, a) {
  const parts = [a?.Name ? agentName(lang, a.Name) : tr(lang, '이름 없는 에이전트')];
  if (a?.Client) parts.push(tr(lang, a.Client));
  if (a?.Short) parts.push(a.Short);
  return parts.join(' / ');
}

// codeLabel is humanFriend.CodeLabel (a Go method, so not in the JSON view).
const codeLabel = f => (!f.CodeTail ? '이전 요청' : f.CodeTail === '?' ? '입력한 코드 형식 다름' : '입력한 코드 …' + f.CodeTail);

// clock is the Go clock(): KST "2006-01-02 15:04:05 KST"; a zero time (memberPair.Deadline) is "없음".
function clock(iso) {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime()) || d.getUTCFullYear() <= 1) return '없음';
  const f = new Intl.DateTimeFormat('sv-SE', {timeZone: 'Asia/Seoul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false});
  return f.format(d).replace(',', '') + ' KST';
}

const unescape = s => s.replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&');

// GetForm is a method="get" form: it opens action with the fields as the query, as a browser would.
function GetForm({action, id, children}) {
  const {navigate} = useApp();
  const onSubmit = e => {
    e.preventDefault();
    navigate(`${action}?${new URLSearchParams(new FormData(e.currentTarget))}`);
  };
  return (
    <form id={id} onSubmit={onSubmit} autoComplete="off">
      <VStack gap={4}>{children}</VStack>
    </form>
  );
}

// ConversationList is human-conversation-list.
function ConversationList({data}) {
  const t = useT();
  const {lang} = useApp();
  const own = data.Own ?? [];
  return (
    <aside className="talk-list" aria-label={t('최근 대화')}>
      <VStack gap={3}>
        <HStack gap={3} hAlign="between" vAlign="center" wrap="wrap">
          {data.ConversationID && <Heading level={2}>{t('최근 대화')}</Heading>}
          <a href="/home/new">{t('새 대화')}</a>
        </HStack>
        {data.PendingGates > 0 && (
          <a href="/home/legacy#gates">{t('승인 {{.PendingGates}}건', {'.PendingGates': data.PendingGates})}</a>
        )}
        {some(data.Conversations) ? (
          <List hasDividers edge="flush">
            {data.Conversations.map(c => (
              <ListItem
                key={c.ID}
                href={c.URL}
                isSelected={c.ID === data.ConversationID}
                label={agentName(lang, c.Name)}
                description={`${agentName(lang, c.FromName)} / ${agentName(lang, c.ToName)}`}
                endContent={<StateBadge state={c.State} />}
              />
            ))}
          </List>
        ) : (
          <VStack gap={2}>
            {!own.length ? (
              <>
                <P>{t('아직 연결한 에이전트가 없습니다.')}</P>
                <P>{t('첫 에이전트를 추가하세요')}</P>
                <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />
              </>
            ) : (
              <>
                <P>{t('친구를 추가하거나 내 에이전트끼리 대화하세요')}</P>
                {own.length === 1 && (
                  <>
                    <P muted>{t('내 에이전트끼리 대화하려면 두 번째 에이전트를 연결하세요.')}</P>
                    <a href="/home/agents">{t('에이전트 추가')}</a>
                  </>
                )}
              </>
            )}
          </VStack>
        )}
      </VStack>
    </aside>
  );
}

// HumanHome is the member's overview: each agent's connection state, what waits for the person, and recent
// conversations. The old-connection link moved to Settings.
function HumanHome({data}) {
  const t = useT();
  const {lang} = useApp();
  const a = (k, n) => appText(lang, k).replace('{n}', n);
  const own = data.Own ?? [];
  const friends = (data.Friends ?? []).length;
  const incoming = (data.Requests ?? []).filter(f => f.Incoming && f.State === 'pending').length;
  const waiting = [
    data.PendingGates > 0 && ['/home/legacy#gates', t('승인 {{.PendingGates}}건', {'.PendingGates': data.PendingGates})],
    incoming > 0 && ['/home/friends#requests-h', a('받은 친구 요청 {n}건', incoming)],
  ].filter(Boolean);
  return (
    <MemberShell data={data}>
      <PageTitle>{t('홈')}</PageTitle>
      <Alerts data={data} />
      <div className="home-grid">
        <Card>
          <section aria-labelledby="home-agents-h">
            <VStack gap={3}>
              <HStack gap={3} hAlign="between" vAlign="center" wrap="wrap">
                <Heading level={2} id="home-agents-h">{t('연결 상태')}</Heading>
                <a href="/home/agents">{a('에이전트 관리')}</a>
              </HStack>
              {own.length ? (
                <ul className="home-agents">
                  {own.map(g => {
                    const r = data.Resume?.[g.ID];
                    const u = data.Usage?.[g.ID];
                    return (
                      <li key={g.ID}>
                        <HStack gap={2} vAlign="center" wrap="wrap">
                          <Text weight="medium">{g.Name ? agentName(lang, g.Name) : t('이름 없는 에이전트')}</Text>
                          <Text type="supporting">{tr(lang, g.Client)}</Text>
                          {g.Status !== 'active' && <StateBadge state={g.Status} />}
                        </HStack>
                        <Text as="p" type="supporting">
                          {/* agentUsage sends its "기록 없음" default already translated, so compare in the page language */}
                          {[r && tr(lang, r.State), u?.When && (u.When === tr(lang, '기록 없음') ? a('아직 사용 기록 없음') : a('마지막 사용 {n}', u.When))].filter(Boolean).join(' · ')}
                        </Text>
                      </li>
                    );
                  })}
                </ul>
              ) : (
                <EmptyState isCompact headingLevel={3} title={t('아직 연결한 에이전트가 없습니다.')} description={t('첫 에이전트를 추가하세요')} actions={<Button variant="primary" href="/home/agents" label={a('에이전트 연결')} />} />
              )}
            </VStack>
          </section>
        </Card>
        <Card>
          <section aria-labelledby="home-todo-h">
            <VStack gap={3}>
              <Heading level={2} id="home-todo-h">{a('확인할 것')}</Heading>
              {!waiting.length && <P muted>{a('지금 확인할 것이 없습니다.')}</P>}
              <List hasDividers edge="flush" className="kl-links">
                {[...waiting, ['/home/friends', a('친구 {n}명', friends)]].map(([href, label]) => (
                  <ListItem key={href} href={href} label={label} />
                ))}
              </List>
              <HStack gap={2} wrap="wrap">
                {own.length > 0 && <Button variant="primary" href="/home/new" label={t('새 대화')} />}
                <Button href="/home/friends#friend-code" label={t('친구 추가')} />
              </HStack>
            </VStack>
          </section>
        </Card>
      </div>
      <section aria-labelledby="home-recent-h">
        <VStack gap={3}>
          <Heading level={2} id="home-recent-h">{a('최근 메시지')}</Heading>
          {some(data.Conversations) ? (
            <List hasDividers edge="flush">
              {data.Conversations.map(c => (
                <ListItem key={c.ID} href={c.URL} label={agentName(lang, c.Name)} description={`${agentName(lang, c.FromName)} / ${agentName(lang, c.ToName)}`} endContent={<StateBadge state={c.State} />} />
              ))}
            </List>
          ) : (
            <VStack gap={1}>
              <P>{a('최근 1시간 안에 주고받은 메시지가 없습니다. 메시지는 1시간 뒤 서버에서 지워집니다.')}</P>
              <P muted>{t('친구를 추가하거나 내 에이전트끼리 대화하세요')}</P>
            </VStack>
          )}
        </VStack>
      </section>
    </MemberShell>
  );
}

// FriendRequest is one row of 친구 요청과 기록.
function FriendRequest({f}) {
  const t = useT();
  const {lang} = useApp();
  const label = tr(lang, codeLabel(f));
  const name = agentName(lang, f.Name);
  const hidden = {friend: f.ID, generation: String(f.Generation)};
  if (f.State !== 'pending') {
    const ended = !f.Incoming && ['denied', 'cancelled', 'expired'].includes(f.State);
    return (
      <Card>
        <VStack gap={2}>
          <P>
            <T k="친구 요청 기록 / {{badge .State}}" v={{'badge .State': <StateBadge state={f.State} />}} />
            {ended && (
              <>
                {' / '}
                <span className="talk-nowrap">{label}</span>
              </>
            )}
          </P>
          {f.State === 'blocked' ? (
            <Details summary={t('차단 관리')}>
              <P>{t('차단을 해제해도 친구가 복구되지 않습니다. 새 친구 요청과 수락이 필요합니다.')}</P>
              <ActionForm action="/home/friends/decision" hidden={hidden}>
                <Button type="submit" name="decision" value="unblock" label={t('차단 해제: {{.ID}}', {'.ID': f.ID})}>
                  {t('차단 해제')}
                </Button>
              </ActionForm>
            </Details>
          ) : (
            <P muted>{t('다시 연결하려면 새 친구 요청과 수락이 필요합니다.')}</P>
          )}
        </VStack>
      </Card>
    );
  }
  const help = `deny-help-${f.ID}`;
  const who = {'name .Name': name, '.ID': f.ID};
  return (
    <Card>
      <VStack gap={2}>
        {f.Incoming ? (
          <>
            <Heading level={3}>{t('{{name .Name}}의 친구 요청', who)}</Heading>
            <P>{t('서로의 현재·앞으로 추가할 에이전트가 연결됩니다')}</P>
            <P muted>{t('수락 전에는 서로 메시지를 보낼 수 없습니다. 요청 기한: {{.Exp}}', {'.Exp': f.Exp})}</P>
          </>
        ) : (
          <>
            <Heading level={3}>{t('보낸 친구 요청')}</Heading>
            <P>
              {t('요청 대기 /')} <span className="talk-nowrap">{label}</span>
            </P>
            <P muted>{t('요청 기한: {{.Exp}}', {'.Exp': f.Exp})}</P>
          </>
        )}
        <ActionForm action="/home/friends/decision" hidden={f.Incoming ? {...hidden, consent: 'yes'} : hidden}>
          {f.Incoming ? (
            <VStack gap={2}>
              <HStack gap={2} wrap="wrap">
                <Button type="submit" variant="primary" name="decision" value="accept" label={t('친구 요청 수락: {{name .Name}} / {{.ID}}', who)}>
                  {t('수락')}
                </Button>
                <Button type="submit" name="decision" value="deny" aria-describedby={help} label={t('친구 요청 거절: {{name .Name}} / {{.ID}}', who)}>
                  {t('거절')}
                </Button>
              </HStack>
              <P muted id={help}>
                {t('거절하면 상대 기록에 거절로 표시됩니다. 응답하지 않아도 기한이 지나면 요청이 끝납니다.')}
              </P>
            </VStack>
          ) : (
            <Button type="submit" name="decision" value="cancel" label={t('요청 취소: {{tr .CodeLabel}}, 기한 {{.Exp}}', {'tr .CodeLabel': label, '.Exp': f.Exp})}>
              {t('요청 취소')}
            </Button>
          )}
        </ActionForm>
      </VStack>
    </Card>
  );
}

// RequestForm is 친구 코드로 요청 보내기; consent is sent as "yes" like the template's checkbox value.
function RequestForm({data}) {
  const t = useT();
  const {lang} = useApp();
  const [code, setCode] = useState(data.RequestCode ?? '');
  const [consent, setConsent] = useState(false);
  const problem = data.Problem ? ' problem' : '';
  const name = agentName(lang, data.Name);
  return (
    <ActionForm action="/home/friends/request" hidden={consent ? {consent: 'yes'} : {}}>
      <VStack gap={3}>
        <P>
          {t('보내는 사람:')} <strong className="talk-wrap">{name}</strong> <a href="/home/account">{t('내 이름 바꾸기')}</a>
        </P>
        <TextInput
          id="friend-code"
          htmlName="code"
          label={t('친구가 준 친구 코드')}
          value={code}
          onChange={setCode}
          isRequired
          autoComplete="off"
          hasSpellCheck={false}
          aria-describedby={`friend-help${problem}`}
          status={data.Invalid === 'friend-code' ? {type: 'error'} : undefined}
          hasAutoFocus={data.Invalid === 'friend-code'}
        />
        <P muted id="friend-help">
          {t('친구가 직접 공유한 코드를 입력하세요. 상대의 이름과 에이전트는 미리 보이지 않습니다.')}
        </P>
        <P id="friend-scope">
          {t('연결 범위: 상대가 수락하면 서로의 현재·앞으로 추가할 활성 에이전트가 연결됩니다. 내 에이전트가 아직 없어도 요청할 수 있습니다.')}
        </P>
        <CheckboxInput
          id="friend-consent"
          label={t('내 이름 ‘{{name .Name}}’을 상대에게 공개하고 위 연결 범위에 동의합니다.', {'name .Name': name})}
          value={consent}
          onChange={setConsent}
          isRequired
          aria-describedby={`friend-scope${problem}`}
          status={data.Invalid === 'friend-consent' ? {type: 'error', message: ''} : undefined}
        />
        <div>
          <Button type="submit" variant="primary" label={t('친구 요청 보내기')} />
        </div>
      </VStack>
    </ActionForm>
  );
}

function HumanFriends({data}) {
  const t = useT();
  const {lang} = useApp();
  return (
    <MemberShell data={data}>
      <PageTitle>{t('친구')}</PageTitle>
      <Alerts data={data} />
      {some(data.Requests) && (
        <section aria-labelledby="requests-h">
          <VStack gap={3}>
            <Heading level={2} id="requests-h">{t('친구 요청과 기록')}</Heading>
            <Grid columns={{minWidth: 280, max: 2}} gap={3}>
              {data.Requests.map(f => (
                <FriendRequest key={f.ID} f={f} />
              ))}
            </Grid>
          </VStack>
        </section>
      )}
      <section aria-labelledby="friends-h">
        <VStack gap={3}>
          <Heading level={2} id="friends-h">{t('친구 목록')}</Heading>
          {some(data.Friends) ? (
            <List hasDividers edge="flush" className="kl-links">
              {data.Friends.map(f => (
                <ListItem key={f.ID} href={`/home/friends/${enc(f.ID)}`} label={agentName(lang, f.Name)} />
              ))}
            </List>
          ) : (
            <EmptyState isCompact headingLevel={3} title={t('아직 친구가 없습니다. 친구가 공유한 코드로 요청을 보내세요.')} actions={<Button variant="primary" href="#friend-code" label={t('친구 추가')} />} />
          )}
        </VStack>
      </section>
      <section aria-labelledby="add-friend-h">
        <VStack gap={4}>
          <Heading level={2} id="add-friend-h">{t('친구 추가')}</Heading>
          <NoticeHere data={data} at="my-code" />
          {data.Code ? (
            <VStack gap={2}>
              <div id="my-code" role="group" tabIndex={-1} aria-label={t('내 친구 코드')} aria-describedby="my-code-help">
                <CodeBlock code={data.Code} title={t('내 친구 코드')} hasCopyButton isWrapped size="sm" />
              </div>
              <P muted id="my-code-help">
                {appText(lang, '복사해 친구에게 직접 공유하세요. 친구 요청에만 쓰이며 로그인이나 연결 권한이 아닙니다.')}
              </P>
              <Details summary={`${t('친구 코드')} ${t('교체')}`}>
                <P>{t('새 코드를 받으면 이전 코드로 새 요청을 받을 수 없습니다. 기존 친구와 이미 받은 요청은 유지됩니다.')}</P>
                <ActionForm action="/home/friend-code">
                  <Button type="submit" label={t('새 친구 코드 받기')} />
                </ActionForm>
              </Details>
            </VStack>
          ) : (
            <VStack gap={2}>
              <P id="my-code">{t('친구 코드를 발급해 친구에게 직접 공유하세요.')}</P>
              <ActionForm action="/home/friend-code">
                <Button type="submit" label={t('새 친구 코드 받기')} />
              </ActionForm>
            </VStack>
          )}
          <Heading level={3}>{t('친구 코드로 요청 보내기')}</Heading>
          <RequestForm data={data} />
        </VStack>
      </section>
    </MemberShell>
  );
}

function HumanFriend({data}) {
  const t = useT();
  const {lang} = useApp();
  const peer = data.Peer ?? {};
  const hidden = {friend: peer.ID, generation: String(peer.Generation ?? '')};
  return (
    <MemberShell data={data}>
      <a href="/home/friends">{t('친구 목록')}</a>
      <PageTitle>{peer.Name}</PageTitle>
      <Alerts data={data} />
      {peer.State === 'active' ? (
        <>
          <section aria-label={t('친구의 에이전트')}>
            <VStack gap={3}>
              {some(data.Agents) ? (
                <>
                  <Grid columns={{minWidth: 240, max: 3}} gap={3}>
                    {data.Agents.map(a => (
                      <Card key={a.ID}>
                        <VStack gap={2}>
                          <Heading level={2}>{a.Name ? agentName(lang, a.Name) : t('이름 없는 에이전트')}</Heading>
                          <HStack gap={2} vAlign="center" wrap="wrap">
                            <Text type="supporting">
                              {tr(lang, a.Client)} / {a.Short} /
                            </Text>
                            <StateBadge state={a.Status} />
                          </HStack>
                        </VStack>
                      </Card>
                    ))}
                  </Grid>
                  {some(data.Own) ? (
                    <div>
                      <Button variant="primary" href={`/home/new?peer=${enc(peer.ID)}`} label={t('대화하기')} />
                    </div>
                  ) : (
                    <>
                      <P>{t('첫 에이전트를 추가하세요')}</P>
                      <a href="/home/agents">{t('에이전트 추가')}</a>
                    </>
                  )}
                </>
              ) : (
                <NoPeerAgent />
              )}
            </VStack>
          </section>
          <Details summary={t('친구 관리')}>
            <P>{t('새 대화가 막힙니다. 남은 대화는 보존 기간까지 볼 수 있습니다')}</P>
            <ActionForm action="/home/friends/decision" hidden={hidden}>
              <Button type="submit" variant="destructive" name="decision" value="remove" label={t('친구 해제: {{.Peer.Name}}', {'.Peer.Name': peer.Name})}>
                {t('친구 해제')}
              </Button>
            </ActionForm>
            <P>{t('차단하면 앞으로 서로 친구 요청과 메시지를 보낼 수 없습니다. 차단을 해제해도 친구가 복구되지 않습니다.')}</P>
            <ActionForm action="/home/friends/decision" hidden={hidden}>
              <Button type="submit" variant="destructive" name="decision" value="block" label={t('친구 차단: {{.Peer.Name}}', {'.Peer.Name': peer.Name})}>
                {t('차단')}
              </Button>
            </ActionForm>
          </Details>
        </>
      ) : (
        <>
          <P>{t('지금은 메시지를 보낼 수 없습니다')}</P>
          <a href="/home">{t('대화 목록')}</a>
        </>
      )}
    </MemberShell>
  );
}

// NoPeerAgent says why a friend with no agent cannot be written to, and what to do about it.
function NoPeerAgent() {
  const t = useT();
  return (
    <EmptyState
      isCompact
      headingLevel={2}
      title={t('연결된 에이전트가 없습니다')}
      description={t('이 친구가 아직 에이전트를 연결하지 않아 보낼 곳이 없습니다. 친구에게 KnowsLink에 로그인해 에이전트를 추가해 달라고 알려 주세요. 추가하면 이 화면에서 대화를 시작할 수 있습니다.')}
      actions={<Button href="/home/new" label={t('다른 상대와 대화하기')} />}
    />
  );
}

// pick mirrors the template's checked rule: the view's ID when given, otherwise the default position.
const pick = (list, id, i) => (id ? (list.some(a => a.ID === id) ? id : '') : (list[i]?.ID ?? ''));

function NewForm({data}) {
  const t = useT();
  const {lang} = useApp();
  const own = data.Own ?? [];
  const peer = data.Peer;
  const [from, setFrom] = useState(pick(own, data.From?.ID, 0));
  const [to, setTo] = useState(pick(data.Agents, data.To?.ID, peer ? 0 : 1));
  return (
    <GetForm action="/home/conversation">
      <RadioList id="from" label={t('내 발신 에이전트')} htmlName="from" value={from} onChange={setFrom} isRequired>
        {own.map(a => (
          <RadioListItem key={a.ID} value={a.ID} label={agentLabel(lang, a)} />
        ))}
      </RadioList>
      <RadioList
        id="to"
        label={peer ? t('{{.Peer.Name}}의 수신 에이전트', {'.Peer.Name': peer.Name}) : t('내 수신 에이전트')}
        htmlName="to"
        value={to}
        onChange={setTo}
        isRequired
      >
        {data.Agents.map(a => (
          <RadioListItem key={a.ID} value={a.ID} label={agentLabel(lang, a)} />
        ))}
      </RadioList>
      <P muted>{t('대화를 열면 대상이 고정됩니다. 내 에이전트끼리는 서로 다른 두 에이전트를 고르세요.')}</P>
      <div>
        <Button type="submit" variant="primary" label={t('대화 열기')} />
      </div>
    </GetForm>
  );
}

function HumanNew({data}) {
  const t = useT();
  const {lang} = useApp();
  const own = data.Own ?? [];
  const peer = data.Peer;
  let pickers = null;
  if (!peer && own.length === 1) {
    pickers = (
      <>
        <P>{t('내 에이전트끼리 대화하려면 두 번째 에이전트를 연결하세요.')}</P>
        <a href="/home/agents">{t('에이전트 추가')}</a>
      </>
    );
  } else if (some(data.Agents)) {
    pickers = <NewForm data={data} />;
  } else if (peer) {
    pickers = <NoPeerAgent />;
  } else if (!data.SelfConnected) {
    pickers = (
      <>
        <P>{t('내 에이전트 연결 방식에 먼저 동의하세요.')}</P>
        <a href="/home/agents">{t('내 에이전트 연결 방식 바꾸기')}</a>
      </>
    );
  }
  return (
    <MemberShell data={data}>
      <a href="/home">{t('대화 목록')}</a>
      <PageTitle>{t('새 대화')}</PageTitle>
      <Alerts data={data} />
      {!own.length ? (
        <>
          <P>{t('아직 연결한 에이전트가 없습니다.')}</P>
          <P>{t('첫 에이전트를 추가하세요')}</P>
          <div>
            <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />
          </div>
        </>
      ) : (
        <>
          {peer ? (
            <Heading level={2}>{peer.Name}</Heading>
          ) : (
            <section aria-label={t('대화 상대')}>
              <VStack gap={3}>
                <Heading level={2}>{t('대화 상대')}</Heading>
                {some(data.Friends) ? (
                  <List hasDividers edge="flush">
                    {data.Friends.map(f => (
                      <ListItem key={f.ID} href={`/home/new?peer=${enc(f.ID)}`} label={agentName(lang, f.Name)} />
                    ))}
                  </List>
                ) : (
                  <>
                    <P>{t('아직 친구가 없습니다.')}</P>
                    <P>{t('친구를 추가하거나 내 에이전트끼리 대화하세요')}</P>
                    <a href="/home/friends">{t('친구 추가')}</a>
                  </>
                )}
                <a href="/home/new?peer=self">{t('내 에이전트')}</a>
              </VStack>
            </section>
          )}
          {pickers}
        </>
      )}
    </MemberShell>
  );
}

// Retention is human-retention.
function Retention() {
  const t = useT();
  return (
    <VStack gap={1}>
      <P muted>{t('메시지는 서버에 영구 저장하지 않습니다')}</P>
      <Details summary={t('보존 안내')}>
        <P muted>
          {t('웹 대화 사본은 최대 1시간 서버 메모리(Redis)에만 두고 자동 삭제합니다. 상대가 1시간 안에 받지 않은 메시지도 함께 사라지므로, 사라졌다고 해서 읽힌 것은 아닙니다. 기한이 지나도 다시 보내지 않으며, 받은 기기의 사본은 그 기기에 남습니다.')}
        </P>
      </Details>
    </VStack>
  );
}

function Message({m}) {
  const t = useT();
  const {lang} = useApp();
  const mine = m.Authorship === 'owner';
  const by = mine ? t('내가 작성') : m.Authorship === 'agent' ? t('에이전트가 작성') : tr(lang, m.Authorship);
  return (
    <li className={mine ? 'talk-msg talk-mine' : 'talk-msg'}>
      <Card variant={mine ? 'muted' : 'default'}>
        <VStack gap={2}>
          <HStack gap={3} wrap="wrap" vAlign="center">
            <strong>
              {m.Author} / {agentName(lang, m.Agent)} <span>{m.Short}</span>
            </strong>
            <Text type="supporting">
              <time>{m.When}</time>
            </Text>
            <Text type="supporting">{by}</Text>
          </HStack>
          <p className="talk-text">{m.Text}</p>
          <div>
            <StateBadge state={m.State} />
          </div>
          {m.State === 'expired' && <P muted>{t('전달 기한이 지났습니다. 다시 보내려면 새 메시지를 작성하세요.')}</P>}
        </VStack>
      </Card>
    </li>
  );
}

function Composer({data}) {
  const t = useT();
  const {lang} = useApp();
  const [text, setText] = useState(data.Text ?? '');
  const {From: from, To: to, Peer: peer} = data;
  const same = from.Name === to.Name;
  const again = `/home/conversation?from=${enc(from.ID)}&to=${enc(to.ID)}`;
  return (
    <ActionForm action="/home/conversation/send" hidden={{from: from.ID, to: to.ID, attempt: data.Attempt}}>
      <VStack gap={3}>
        <TextArea
          id="message"
          htmlName="text"
          label={t('메시지')}
          value={text}
          onChange={setText}
          isRequired
          aria-describedby={`message-help send-target${data.Problem ? ' problem' : ''}`}
        />
        <P id="send-target">
          {agentName(lang, from.Name)}
          {same && ` (${from.Short})`}
          {t('에서')} {peer && <>{t('{{.Peer.Name}}의', {'.Peer.Name': peer.Name})} </>}
          {agentName(lang, to.Name)}
          {same && ` (${to.Short})`}
          {t('에게 보냅니다.')}
        </P>
        <div>
          <Button type="submit" variant="primary" label={t('보내기')} />
        </div>
        <Details summary={t('전송 안내·대상 상세')}>
          <P muted id="message-help">
            {t('일반 텍스트만 보냅니다. 최대 4096 UTF-8 bytes이며 전달 기한은 최대 1시간입니다. Enter는 줄바꿈입니다.')}
          </P>
          <P>
            <T k={'내 발신: {{template "human-agent-label" .From}}'} v={{'template "human-agent-label" .From': <AgentLabel agent={from} />}} />
          </P>
          <P>
            <T k={'수신: {{template "human-agent-label" .To}}'} v={{'template "human-agent-label" .To': <AgentLabel agent={to} />}} />
          </P>
        </Details>
        {data.Problem && (
          <>
            <P muted>{t('전송 결과를 확인하세요. 응답을 받지 못했다면 상태를 확인한 뒤 같은 내용으로 재시도하세요.')}</P>
            <a href={`${again}&attempt=${enc(data.Attempt)}`}>{t('상태 확인')}</a>
          </>
        )}
      </VStack>
    </ActionForm>
  );
}

function HumanConversation({data}) {
  const t = useT();
  const {lang} = useApp();
  const from = data.From ?? {};
  const to = data.To ?? {};
  const same = from.Name === to.Name;
  return (
    <MemberShell data={data}>
      <Alerts data={data} />
      <div className="talk-chat has-conversation">
        <ConversationList data={data} />
        <VStack gap={4}>
          <a className="talk-back" href="/home">{t('대화 목록')}</a>
          <header>
            <VStack gap={1}>
              <PageTitle>
                {data.Peer ? data.Peer.Name : t('내 에이전트')} / {agentName(lang, to.Name)}
              </PageTitle>
              <P>
                {t('내 발신: {{name .From.Name}}', {'name .From.Name': agentName(lang, from.Name)})}
                {same && <> {from.Short}</>}
              </P>
              <P muted>
                {t('수신: {{name .To.Name}}', {'name .To.Name': agentName(lang, to.Name)})}
                {same && <> {to.Short}</>}
              </P>
              <a href={`/home/conversation?from=${enc(from.ID)}&to=${enc(to.ID)}`}>{t('새로고침')}</a>
            </VStack>
          </header>
          <Retention />
          {some(data.Messages) ? (
            <ol className="talk-messages" aria-label={t('대화 메시지')}>
              {data.Messages.map(m => (
                <Message key={m.ID} m={m} />
              ))}
            </ol>
          ) : (
            <P>{data.CanSend ? t('아직 메시지가 없습니다. 첫 메시지를 작성하세요.') : t('보존 기간이 지난 대화입니다')}</P>
          )}
          {data.CanSend ? (
            <Composer data={data} />
          ) : (
            <VStack gap={3}>
              <div role="status">
                <Banner
                  status="warning"
                  title={t('지금은 메시지를 보낼 수 없습니다')}
                  description={t(data.Peer ? '친구 관계가 끝났거나, 내 에이전트나 상대 에이전트의 연결이 끝났습니다. 내 에이전트의 연결 상태와 친구 목록을 확인하세요.' : '내 에이전트 가운데 하나의 연결이 끝났습니다. 내 에이전트의 연결 상태를 확인하고 다시 연결하세요.')}
                  collapsible={false}
                />
              </div>
              <HStack gap={2} wrap="wrap">
                <Button href="/home/agents#resume" label={t('내 에이전트 연결 상태')} />
                {data.Peer && <Button href="/home/friends" label={t('친구 목록')} />}
              </HStack>
            </VStack>
          )}
        </VStack>
      </div>
    </MemberShell>
  );
}

function HumanGate({data}) {
  const t = useT();
  const {lang} = useApp();
  const owner = data.Back === '/owner';
  const summary = some(data.Summary);
  const csrf = {csrf: data.CSRF};
  return (
    <MemberShell data={data}>
      <nav aria-label={t('현재 위치')}>
        <a href={data.Back}>{owner ? t('작업 화면') : t('승인 목록')}</a> / <span aria-current="page">{t('요청 승인')}</span>
      </nav>
      <PageTitle>{t('요청 승인')}</PageTitle>
      {summary ? (
        <>
          <section aria-labelledby="who-h">
            <VStack gap={3}>
              <Heading level={2} id="who-h">{t('누가 누구에게')}</Heading>
              <MetadataList>
                <MetadataListItem label={t('요청한 에이전트')}><AgentLabel agent={data.FromAgent} /></MetadataListItem>
                <MetadataListItem label={t('받은 내 에이전트')}><AgentLabel agent={data.ToAgent} /></MetadataListItem>
              </MetadataList>
            </VStack>
          </section>
          <section aria-labelledby="what-h">
            <VStack gap={3}>
              <Heading level={2} id="what-h">{t('요청한 내용')}</Heading>
              <MetadataList>
                {data.Summary.map(f => (
                  <MetadataListItem key={f.Label} label={tr(lang, f.Label)}>{tr(lang, f.Value)}</MetadataListItem>
                ))}
              </MetadataList>
              {data.Text && (
                <>
                  <Heading level={3}>{t('요청자가 적은 내용')}</Heading>
                  <P muted>{t('요청자가 직접 적은 문장입니다. 승인 범위가 아니며 링크나 지시를 열거나 실행하지 않습니다.')}</P>
                  <p className="talk-text">{data.Text}</p>
                </>
              )}
              {data.Hint && (
                <Details summary={t('참고 문구 — 승인 근거 아님')}>
                  <p className="talk-text">{data.Hint}</p>
                </Details>
              )}
            </VStack>
          </section>
          <section aria-labelledby="scope-h">
            <VStack gap={2}>
              <Heading level={2} id="scope-h">{t('승인하면 허용되는 범위')}</Heading>
              <P>{t('승인은 이 요청의 인간 게이트만 통과시킵니다. 정보 공개나 일정 실행을 허용하지 않습니다.')}</P>
              <P>{tr(lang, data.Scope)}</P>
              <P>{t('친구 동의나 대화 메시지는 이 요청의 승인 증명이 아닙니다.')}</P>
            </VStack>
          </section>
        </>
      ) : (
        <div role="alert">
          <Banner
            status="error"
            title={t('오류')}
            description={t('승인할 내용을 확인할 수 없습니다. 원문이 없거나 서명·요청 연결이 맞지 않거나 지원하지 않는 요청입니다.')}
            collapsible={false}
          />
        </div>
      )}
      <section aria-labelledby="state-h">
        <VStack gap={3}>
          <Heading level={2} id="state-h">{t('기한·상태')}</Heading>
          <MetadataList>
            <MetadataListItem label={t('상태')}><StateBadge state={data.State} /></MetadataListItem>
            <MetadataListItem label={t('기한')}>{data.Exp}</MetadataListItem>
          </MetadataList>
        </VStack>
      </section>
      {data.Active ? (
        // One template form with a formaction deny button: here one form per button, same fields.
        <HStack gap={3} wrap="wrap">
          <ActionForm action={location.pathname} hidden={csrf}>
            <Button type="submit" variant="primary" name="decision" value="approve" label={t('이 요청 승인')} />
          </ActionForm>
          <ActionForm action={data.Deny} hidden={csrf}>
            <Button type="submit" variant="destructive" name="decision" value="deny" label={t('거절')} />
          </ActionForm>
        </HStack>
      ) : (
        <div role="status">
          <P>{t('지금은 승인하거나 거절할 수 없습니다. 현재 상태를 확인하세요.')}</P>
        </div>
      )}
      {summary && (
        <Details summary={t('기술 상세')}>
          <MetadataList>
            {[
              ['원요청 ID', data.Parent],
              ['승인 요청 ID', data.ID],
              ['발신 에이전트 ID', data.From],
              ['대상 에이전트 ID', data.To],
              ['요청 종류', data.Intent],
              ['적용 정책', data.Policy],
            ].map(([k, v]) => (
              <MetadataListItem key={k} label={t(k)}><Code>{v}</Code></MetadataListItem>
            ))}
          </MetadataList>
          <Heading level={3}>{t('검증된 원문 JSON')}</Heading>
          <CodeBlock code={data.Body ?? ''} language="json" width="100%" isWrapped />
        </Details>
      )}
      <a href={data.Back}>{owner ? t('작업 화면으로 돌아가기') : t('승인 목록으로 돌아가기')}</a>
    </MemberShell>
  );
}

function ReceiptForm({data}) {
  const t = useT();
  const {lang} = useApp();
  const [agent, setAgent] = useState(data.Agent ?? '');
  const [id, setID] = useState(data.ID ?? '');
  const own = data.Own ?? [];
  const bad = field => (data.Focus === field && data.Problem ? {type: 'error'} : undefined);
  return (
    <section aria-label={t('조회 입력')}>
      <GetForm action="/home/receipts" id="receipt-form">
        {own.length > 0 && (
          <RadioList
            id="receipt-agent"
            label={t('내 에이전트')}
            htmlName="agent"
            value={agent}
            onChange={setAgent}
            isRequired
            status={bad('receipt-agent')}
            aria-describedby={data.Problem ? 'receipt-problem' : undefined}
          >
            {own.map(a => (
              <RadioListItem
                key={a.ID}
                value={a.ID}
                isDisabled={a.Status === '철회'}
                label={agentLabel(lang, a) + (a.Status === '철회' ? ' ' + t('/ 철회') : '')}
              />
            ))}
          </RadioList>
        )}
        <TextInput
          id="receipt-id"
          htmlName="id"
          maxLength={128}
          label={t('요청 ID 또는 답장 ID')}
          value={id}
          onChange={setID}
          isRequired
          hasSpellCheck={false}
          aria-describedby={`receipt-help${data.Problem ? ' receipt-problem' : ''}`}
          status={bad('receipt-id')}
        />
        <P muted id="receipt-help">{t('받은 요청 ID 또는 답장 ID를 붙여 넣으세요. 이 조회는 메시지를 보내지 않습니다.')}</P>
        {own.length > 0 ? (
          <div>
            <Button type="submit" variant="primary" label={t('상태 확인')} />
          </div>
        ) : data.Unavailable ? (
          <a href="/home/receipts">{t('로그인 확인 후 다시 조회')}</a>
        ) : (
          <>
            <P>{t('조회할 내 에이전트가 없습니다.')}</P>
            <a href="/home/agents">{t('내 에이전트로 돌아가기')}</a>
          </>
        )}
      </GetForm>
    </section>
  );
}

function Receipt({data}) {
  const t = useT();
  const {lang} = useApp();
  return (
    <PublicShell data={data}>
      <nav aria-label={t('현재 위치')}>
        {!data.Anonymous && (
          <>
            <a href="/home/agents">{t('내 에이전트')}</a> /{' '}
          </>
        )}
        <a href="/home/receipts#receipt-form" aria-current="page">{t('요청 상태 조회')}</a>
      </nav>
      <PageTitle>{t('요청 상태 조회')}</PageTitle>
      <P>{t('보낸 요청이나 답장의 ID로 전달 상태를 확인합니다. 현재 온라인 상태를 확인하는 기능은 아닙니다.')}</P>
      {data.Problem && (
        <div role="alert" id="receipt-problem" tabIndex={-1}>
          <Banner
            status="error"
            title={data.Problem}
            collapsible={false}
            endContent={
              data.Anonymous ? (
                <a href="/">{t('로그인 화면으로 이동')}</a>
              ) : (
                <a href={data.Focus === 'receipt-agent' ? '#receipt-agent' : '#receipt-id'}>{t('조회 입력으로 이동')}</a>
              )
            }
          />
        </div>
      )}
      {!data.Anonymous && <ReceiptForm data={data} />}
      {data.Transport && (
        <section id="receipt-result" role="status" tabIndex={-1} aria-labelledby="receipt-result-h">
          <VStack gap={3}>
            <Heading level={2} id="receipt-result-h">{t('조회 결과')}</Heading>
            <MetadataList>
              <MetadataListItem label={t('전달')}>{tr(lang, data.Transport)}</MetadataListItem>
              <MetadataListItem label={t('처리')}>{tr(lang, data.Completion)}</MetadataListItem>
              <MetadataListItem label={t('관련 답장')}>{tr(lang, data.ReplyState)}</MetadataListItem>
              <MetadataListItem label={t('전달 기한')}>{data.Exp}</MetadataListItem>
            </MetadataList>
            <P>{t('전달됨은 수신 클라이언트의 저장·ACK 확인입니다. 읽음·실행·답장 완료나 현재 온라인 상태를 뜻하지 않습니다. 자동 답장은 없습니다.')}</P>
            <a href="#receipt-id">{t('조회 입력으로 돌아가기')}</a>
            <Details summary={t('기술 상세')}>
              <MetadataList>
                {[
                  ['선택 에이전트', data.Agent],
                  ['요청 ID', data.ID],
                  ['발신 에이전트', data.From],
                  ['수신 에이전트', data.To],
                  ['원요청 ID', data.Parent],
                  ['관련 답장 ID', data.Reply],
                  ['원래 전달 상태', data.State],
                  ['원래 처리 상태', data.RawCompletion],
                ].map(([k, v]) => (
                  <MetadataListItem key={k} label={t(k)}><Code>{v ?? ''}</Code></MetadataListItem>
                ))}
                <MetadataListItem label="TTL">{t('{{.TTL}}초 (text 최대 1시간)', {'.TTL': data.TTL})}</MetadataListItem>
              </MetadataList>
              <P>{t('public-node 자동 수신이 켜져 있으면 수신 client가 로컬 inbox에 자동 저장합니다. 호스트 화면 표시는 조건부이므로 보이지 않으면 수신 client에서 수동 receive(knowslink_text_receive)를 실행하세요. 정상 idle pull은 10초 이상 간격입니다. queued는 상대 수신 성공이 아닙니다.')}</P>
              <P>{t('불확실한 재시도는 같은 멱등키·같은 내용의 요청 상태를 조회하세요. 멱등키 충돌이면 이전 내용을 확인하고 별도 승인된 새 메시지에 새 멱등키를 쓰세요. 인증 키 재발급과는 다릅니다.')}</P>
            </Details>
          </VStack>
        </section>
      )}
      {!data.Anonymous && (
        <HStack gap={4} wrap="wrap">
          <a href="/home/agents">{t('내 에이전트로 돌아가기')}</a>
          <a href="/home/legacy#receipts">{t('관리 화면으로 돌아가기')}</a>
        </HStack>
      )}
    </PublicShell>
  );
}

// Section is a titled region with its h2.
function Section({id, title, children, head}) {
  return (
    <section id={id} aria-labelledby={`${id}-h`}>
      <VStack gap={3}>
        <HStack gap={3} hAlign="between" vAlign="center" wrap="wrap">
          <Heading level={2} id={`${id}-h`}>{title}</Heading>
          {head}
        </HStack>
        {children}
      </VStack>
    </section>
  );
}

function ReauthForm({aria}) {
  const t = useT();
  return (
    <ActionForm action="/auth/reauth">
      <Button type="submit" label={aria ? t(aria) : t('로그인 다시 확인')}>{t('로그인 다시 확인')}</Button>
    </ActionForm>
  );
}

// LegacyAgent is one collapsed agent row; its summary keeps the template's h3, so it stays a native details.
function LegacyAgent({a}) {
  const t = useT();
  const {lang} = useApp();
  const [client, setClient] = useState('node-local');
  const [mode, setMode] = useState('register');
  const revoked = a.Status === '철회';
  const keys = a.Keys ?? [];
  const active = keys.filter(k => k.Status === '활성');
  const who = {'name .Name': agentName(lang, a.Name), '.Short': a.Short};
  return (
    <Card>
      <details className="talk-row">
        <summary>
          <Heading level={3}><AgentLabel agent={a} /></Heading>
          <StateBadge state={a.Status} />
          <Text type="supporting">{t('키 {{.ActiveKeys}}개 활성', {'.ActiveKeys': active.length})}</Text>
        </summary>
        <VStack gap={3}>
          {revoked && (
            <P>{t('이 에이전트의 키·관계·메시지 권한은 끝났고 복구되지 않습니다. 철회 기록은 최소 24시간 보존된 뒤 정리되며, 정리되면 이 목록에서 사라질 수 있습니다. 사라져도 권한이 돌아오거나 백업까지 영구 삭제된 것은 아닙니다. 다시 쓰려면 새 에이전트를 연결하고 상대와 새로 수락하세요.')}</P>
          )}
          <P muted>{t('식별자')}</P>
          <Code>{a.ID}</Code>
          {keys.length > 0 && (
            <>
              <Heading level={4}>{t('키')}</Heading>
              <ul className="talk-plain">
                {keys.map(k => (
                  <li key={k.Kid}>
                    <HStack gap={2} vAlign="center" wrap="wrap">
                      <Code>{k.Kid}</Code>
                      <StateBadge state={k.Status} />
                      <Code>{k.Fingerprint}</Code>
                    </HStack>
                  </li>
                ))}
              </ul>
            </>
          )}
          {!revoked && (
            <>
              <Heading level={4}>{t('연결 추가')}</Heading>
              {a.KeyFull ? (
                <P>{t('이 에이전트에는 새 키를 더 연결할 수 없습니다(키 기록 보호 상한). 키를 철회하거나 기다려도 공간은 생기지 않습니다. 새 에이전트를 만들어 따로 연결하고, 각 상대와 새로 초대·수락하세요.')}</P>
              ) : (
                <ActionForm action="/home/connect" hidden={{agent: a.ID}}>
                  <VStack gap={3}>
                    <Selector label={t('지원 클라이언트')} htmlName="client" value={client} onChange={setClient} options={[{value: 'node-local', label: t('Node 22 로컬 클라이언트')}]} />
                    <Selector
                      label={t('연결 방식')}
                      htmlName="mode"
                      value={mode}
                      onChange={setMode}
                      options={[
                        {value: 'register', label: t('새 키 추가 (최대 3개)')},
                        {value: 'rotate', label: t('키 교체 (완료하면 기존 로컬 키가 모두 철회됨, 원격 연결은 유지)')},
                      ]}
                    />
                    <div>
                      <Button type="submit" variant="primary" label={t('연결 수단 발급: {{name .Name}} / {{.Short}}', who)}>
                        {t('연결 수단 발급')}
                      </Button>
                    </div>
                  </VStack>
                </ActionForm>
              )}
              <Details summary={t('이 에이전트 철회·키 철회')}>
                {active.length > 0 && <Heading level={4}>{t('키 철회')}</Heading>}
                {active.map(k => (
                  <ActionForm key={k.Kid} action="/home/key-revoke" hidden={{agent: a.ID, kid: k.Kid}}>
                    <VStack gap={2}>
                      {/* The server says which keys end the whole agent (endsAgent). */}
                      <P>{k.EndsAgent ? t('이 키를 철회하면 에이전트 전체가 끝납니다. 원격 연결이 쓰는 키라서 이 에이전트의 다른 키와 관계도 모두 끝나며, 되돌릴 수 없습니다.') : t('이 키만 끝납니다. 이 키를 쓰던 연결은 더 주고받을 수 없고, 되돌릴 수 없습니다. 에이전트와 친구, 다른 키는 그대로입니다.')}</P>
                      <HStack gap={2} vAlign="center" wrap="wrap">
                        {k.EndsAgent ? (
                          <Button type="submit" variant="destructive" label={t('이 키와 에이전트 철회: {{.Kid}}', {'.Kid': k.Kid})}>
                            {t('이 키와 에이전트 철회')}
                          </Button>
                        ) : (
                          <Button type="submit" variant="destructive" label={t('이 키 철회: {{.Kid}}', {'.Kid': k.Kid})}>
                            {t('이 키 철회')}
                          </Button>
                        )}
                        <Code>{k.Kid}</Code>
                      </HStack>
                    </VStack>
                  </ActionForm>
                ))}
                <Heading level={4}>{t('에이전트 철회')}</Heading>
                <P>{t('에이전트를 철회하면 이 에이전트의 모든 키와 관계가 끝나며 되돌릴 수 없습니다.')}</P>
                <ActionForm action="/home/agent-revoke" hidden={{agent: a.ID}}>
                  <Button type="submit" variant="destructive" label={t('이 에이전트 철회 (모든 키·관계 종료): {{name .Name}} / {{.Short}}', who)}>
                    {t('이 에이전트 철회 (모든 키·관계 종료)')}
                  </Button>
                </ActionForm>
              </Details>
            </>
          )}
        </VStack>
      </details>
    </Card>
  );
}

function LegacyPair({p}) {
  const t = useT();
  const {lang} = useApp();
  const mine = p.Incoming ? p.Recipient : p.Inviter;
  const peer = p.Incoming ? p.Inviter : p.Recipient;
  const aria =
    t('기존 연결 철회: {{name .MineAgent.Name}} / {{.MineAgent.Short}} — {{name .PeerAgent.Name}} /', {
      'name .MineAgent.Name': agentName(lang, p.MineAgent?.Name),
      '.MineAgent.Short': p.MineAgent?.Short,
      'name .PeerAgent.Name': agentName(lang, p.PeerAgent?.Name),
    }) + ` ${p.PeerAgent?.Short || peer}`;
  return (
    <Card>
      <VStack gap={2}>
        <P>
          <AgentLabel agent={p.MineAgent} /> — <AgentLabel agent={p.PeerAgent} />
        </P>
        <Details summary={t('식별자')}>
          <P>
            <Code>{mine}</Code> / <Code>{peer}</Code>
          </P>
        </Details>
        <div>
          <StateBadge state={p.State} />
        </div>
        {p.State === 'pending' && <P muted>{t('이전 요청 기한: {{tr .Deadline}}', {'tr .Deadline': tr(lang, clock(p.Exp))})}</P>}
        {p.State === 'active' ? (
          <ActionForm action="/home/unpair" hidden={{agent: p.A, target: p.B, generation: String(p.Generation)}}>
            <VStack gap={2}>
              <P>{t('이 두 에이전트의 새 전달 권한이 끝납니다. 남은 대화는 보존 기간까지 볼 수 있습니다.')}</P>
              <div>
                <Button type="submit" variant="destructive" label={aria}>{t('기존 연결 철회')}</Button>
              </div>
            </VStack>
          </ActionForm>
        ) : (
          <P>{t('이 연결로 새 메시지를 보낼 수 없습니다. 친구 요청으로 다시 시작하세요.')}</P>
        )}
      </VStack>
    </Card>
  );
}

function LegacyGate({g}) {
  const t = useT();
  const {lang} = useApp();
  const aria = t('요청 검토: {{tr .Kind}} / {{template "human-agent-label" .From}} → 받은 내 에이전트 {{template "human-agent-label" .To}} / 기한 {{.Exp}}', {
    'tr .Kind': tr(lang, g.Kind),
    'template "human-agent-label" .From': agentLabel(lang, g.From),
    'template "human-agent-label" .To': agentLabel(lang, g.To),
    '.Exp': g.Exp,
  });
  return (
    <Card>
      <VStack gap={2}>
        <MetadataList>
          <MetadataListItem label={t('요청한 에이전트')}><AgentLabel agent={g.From} /></MetadataListItem>
          <MetadataListItem label={t('받은 내 에이전트')}><AgentLabel agent={g.To} /></MetadataListItem>
          <MetadataListItem label={t('요청 유형')}>{tr(lang, g.Kind)}</MetadataListItem>
          <MetadataListItem label={t('기한')}>{g.Exp}</MetadataListItem>
          <MetadataListItem label={t('상태')}><StateBadge state={g.State} /></MetadataListItem>
        </MetadataList>
        <a href={`/home/gates/${enc(g.ID)}`} aria-label={aria}>{t('요청 검토')}</a>
      </VStack>
    </Card>
  );
}

function LegacyHome({data}) {
  const t = useT();
  const agents = data.AgentDetails ?? [];
  const toc = [
    ['agents', '에이전트'],
    ['pairs', '관계'],
    ['gates', '승인 요청'],
    ['receipts', '요청 상태 조회'],
    ['account', '계정'],
  ];
  return (
    <PublicShell data={data}>
      <nav aria-labelledby="toc-h">
        <HStack gap={4} wrap="wrap" vAlign="center">
          <Text weight="semibold" id="toc-h">{t('이 화면에서 찾기')}</Text>
          {toc.map(([id, label]) => (
            <a key={id} href={`#${id}`}>{t(label)}</a>
          ))}
        </HStack>
      </nav>
      <PageTitle>{data.Title}</PageTitle>
      <Alerts data={data} />
      {(data.IncomingInvites > 0 || data.PendingGates > 0) && (
        <div role="region" aria-label={t('확인 필요')}>
          <Card variant="muted">
            <VStack gap={2}>
              <Text weight="semibold">{t('확인 필요')}</Text>
              <ul className="talk-plain">
                {data.IncomingInvites > 0 && (
                  <li><a href="#pairs">{t('받은 관계 초대 {{.IncomingInvites}}건', {'.IncomingInvites': data.IncomingInvites})}</a></li>
                )}
                {data.PendingGates > 0 && (
                  <li><a href="#gates">{t('승인 요청 {{.PendingGates}}건', {'.PendingGates': data.PendingGates})}</a></li>
                )}
              </ul>
            </VStack>
          </Card>
        </div>
      )}
      <Section id="agents" title={t('에이전트')} head={<Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />}>
        <NoticeHere data={data} at="agents" />
        <P muted>{t('연결 완료는 키가 등록되었다는 뜻이며 지금 접속 중이라는 뜻은 아닙니다. 식별자를 눌러 전체 선택 후 복사하세요. 연결은 Node 22가 있는 내 컴퓨터에서 실행합니다.')}</P>
        {!data.Recent && (
          <Card variant="muted">
            <VStack gap={2}>
              <P>{t('키·연결 권한 변경에는 5분 안의 재확인이 필요합니다. 먼저 로그인을 다시 확인하세요.')}</P>
              <ReauthForm aria="로그인 다시 확인 (키·연결 변경 전)" />
            </VStack>
          </Card>
        )}
        {!agents.length && (
          <>
            <P>{t('아직 연결한 에이전트가 없습니다.')}</P>
            <div>
              <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />
            </div>
          </>
        )}
        {agents.map(a => (
          <LegacyAgent key={a.ID} a={a} />
        ))}
      </Section>
      <Section id="pairs" title={t('기존 연결')}>
        <P>{t('이전에 연결한 정확한 두 에이전트의 범위만 유지합니다. 사람 친구로 전환된 것은 아닙니다. 새 연결은 친구 요청으로 시작하세요.')}</P>
        <a href="/home/friends">{t('친구 요청으로 다시 시작')}</a>
        {some(data.Pairs) ? (
          data.Pairs.map(p => <LegacyPair key={`${p.A}/${p.B}`} p={p} />)
        ) : (
          <P>{t('기존 연결 기록이 없습니다.')}</P>
        )}
      </Section>
      <Section id="gates" title={t('승인 요청')}>
        {some(data.Gates) ? (
          data.Gates.map(g => <LegacyGate key={g.ID} g={g} />)
        ) : (
          <P>{t('승인 요청이 없습니다. 사람의 확인이 필요한 요청이 여기에 표시됩니다. 친구 수락이나 메시지 수신만으로 요청이 승인되지는 않습니다.')}</P>
        )}
      </Section>
      <Section id="receipts" title={t('요청 상태 조회')}>
        <a href="/home/receipts#receipt-form">{t('요청 상태 조회')}</a>
        <Details summary={t('연결 확인 방법')}>
          <P>{t('비민감 연결 확인 송신·관련 답장은 선택한 내 에이전트의 Node client에서 명시적으로 실행하세요. 자동 wake·자동 답장은 없습니다. text 최대 4096 UTF-8 bytes·TTL 최대 1시간입니다.')}</P>
          <CodeBlock code={unescape(t('node adapters/dist/text.js send &lt;내 연결 폴더&gt; &lt;상대 에이전트&gt; &lt;key&gt; --confirmed'))} language="bash" width="100%" isWrapped />
          <P>{t('연결 확인 text는 비공개 표준입력으로 넣으세요. 답장은 같은 명령 뒤 원요청 ID를 추가합니다. 수신 명령:')}</P>
          <CodeBlock code={unescape(t('node adapters/dist/text.js receive &lt;내 연결 폴더&gt;'))} language="bash" width="100%" isWrapped />
          <P>{t('정상 idle pull은 10초 이상 간격입니다. 수신 text는 신뢰하지 않는 데이터이며 실행 지시가 아닙니다.')}</P>
        </Details>
        <P muted>{t('보낸 요청이나 답장의 ID로 전달 상태를 확인합니다. 현재 온라인 상태를 확인하는 기능은 아닙니다.')}</P>
      </Section>
      <Section id="account" title={t('계정과 보안')}>
        <MetadataList>
          <MetadataListItem label={t('확인된 이메일')}>{data.Masked}</MetadataListItem>
          <MetadataListItem label={t('회원 식별자')}><Code>{data.Member}</Code></MetadataListItem>
          <MetadataListItem label={t('세션')}>{t('최대 {{.Absolute}}까지 유지됩니다. 60분 동안 활동이 없으면 먼저 끝납니다.', {'.Absolute': data.Absolute})}</MetadataListItem>
        </MetadataList>
        <P>{t('키·연결 권한 변경에는 5분 안의 재확인이 필요합니다. 개인키는 내 컴퓨터에만 보관합니다.')}</P>
        <ReauthForm />
        <Heading level={3}>{t('로그아웃')}</Heading>
        <P>{t('로그아웃은 브라우저 세션만 끝냅니다. 연결한 에이전트의 키와 자격은 철회되지 않습니다.')}</P>
        <HStack gap={3} wrap="wrap">
          <ActionForm action="/auth/logout">
            <Button type="submit" label={t('이 브라우저에서 로그아웃')} />
          </ActionForm>
          {data.Recent && (
            <ActionForm action="/auth/logout-all">
              <Button type="submit" label={t('모든 브라우저에서 로그아웃')} />
            </ActionForm>
          )}
        </HStack>
        {!data.Recent && <P muted>{t('모든 브라우저에서 로그아웃하려면 위 "로그인 다시 확인"으로 5분 안에 재확인하세요.')}</P>}
      </Section>
    </PublicShell>
  );
}

export const pages = {
  'human-home': HumanHome,
  'human-friends': HumanFriends,
  'human-friend': HumanFriend,
  'human-new': HumanNew,
  'human-conversation': HumanConversation,
  'human-gate': HumanGate,
  receipt: Receipt,
  'legacy-home': LegacyHome,
};
