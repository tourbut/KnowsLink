// Connect screens: remote OAuth consent (remote, reattach, remote-return) and local key connection (device, connection).
import {useEffect, useState} from 'react';
import {Banner} from '@astryxdesign/core/Banner';
import {Button} from '@astryxdesign/core/Button';
import {CheckboxInput} from '@astryxdesign/core/CheckboxInput';
import {Code} from '@astryxdesign/core/Code';
import {CodeBlock} from '@astryxdesign/core/CodeBlock';
import {Collapsible} from '@astryxdesign/core/Collapsible';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {List, ListItem} from '@astryxdesign/core/List';
import {MetadataList, MetadataListItem} from '@astryxdesign/core/MetadataList';
import {RadioList, RadioListItem} from '@astryxdesign/core/RadioList';
import {Text} from '@astryxdesign/core/Text';
import {TextInput} from '@astryxdesign/core/TextInput';
import {VStack} from '@astryxdesign/core/VStack';
import {agentName, tr} from '../i18n.js';
import {ActionForm, AgentLabel, Alerts, NAME_MAX, PageTitle, PublicShell, StateBadge, T, useApp, useT} from '../ui.jsx';
import {autoGoogle, heldReason} from '../view.js';
import './connect.css';

const P = ({children, ...rest}) => <Text as="p" {...rest}>{children}</Text>;
const Muted = ({children, id}) => <Text as="p" color="secondary" id={id}>{children}</Text>;
// The dictionary keeps the template's escaped command text.
const unesc = s => s.replace(/&lt;/g, '<').replace(/&gt;/g, '>');
const Note = ({role = 'status', status = 'info', title}) => (
  <div role={role}><Banner status={status} title={title} collapsible={false} /></div>
);
// A string label would be cut to one line; a node keeps the whole sentence.
const Item = ({text}) => <ListItem label={<span>{text}</span>} />;
const Fingerprint = ({value}) => {
  const t = useT();
  return <Code className="kl-fp" aria-label={t('공개키 지문')}>{value}</Code>;
};

// useField keeps an input's value, reset to the server's value whenever a new view arrives (a 422 echoes it back).
function useField(initial, data) {
  const [v, set] = useState(initial);
  useEffect(() => set(initial), [data]); // eslint-disable-line react-hooks/exhaustive-deps
  return [v, set];
}

// Reattach is the "reattach" part: new agent or continue an existing one; the warning shows only for an existing one.
function Reattach({data, value, onChange}) {
  const t = useT();
  if (!data.Own?.length) return null;
  return (
    <VStack gap={2}>
      <RadioList
        label={t('연결할 에이전트')}
        description={t('이어 쓰면 에이전트 ID·이름·친구·사전 승인은 그대로이고 키만 바뀝니다. 이름 칸은 새 에이전트에만 씁니다.')}
        htmlName="reattach"
        value={value}
        onChange={onChange}>
        <RadioListItem value="" label={t('새 에이전트로 연결')} />
        {data.Own.map(a => (
          <RadioListItem
            key={a.ID}
            value={a.ID}
            label={<T k={'기존 에이전트 이어 쓰기: {{template "human-agent-label" .}}'} v={{'template "human-agent-label" .': <AgentLabel agent={a} />}} />}
          />
        ))}
      </RadioList>
      {value !== '' && <Note role="note" status="warning" title={t('이 연결 요청을 직접 시작한 경우에만 이어 쓰세요. 기존 연결은 끊깁니다.')} />}
    </VStack>
  );
}

// FriendAsk is the optional friend request sent with the approval. Its fields start empty: only what the person types
// here is sent, never a value from the address or the app; a 422 echoes back what they typed.
function FriendAsk({data, consent, setConsent}) {
  const t = useT();
  const {lang} = useApp();
  const [me, setMe] = useField(data.MemberName ?? '', data);
  const [code, setCode] = useField(data.FriendCode ?? '', data);
  const bad = id => (data.Invalid === id ? {type: 'error', message: ''} : undefined);
  const problem = id => (data.Invalid === id ? ' problem' : '');
  return (
    <fieldset className="kl-friend-ask" aria-describedby="friend-ask-help">
      <legend>{t('친구 코드가 있으면 함께 요청하기(선택)')}</legend>
      <VStack gap={3}>
        <Muted id="friend-ask-help">{t('비워 두면 연결만 합니다. 코드를 넣으면 승인할 때 친구 요청도 함께 보냅니다. 친구가 수락해야 메시지를 보낼 수 있습니다.')}</Muted>
        {!data.Me && (
          <TextInput
            id="member-name"
            label={t('내 이름')}
            description={t('친구 요청을 받는 사람에게 보이는 내 이름입니다. 친구 코드를 넣을 때만 저장합니다.')}
            htmlName="member_name"
            maxLength={40}
            autoComplete="off"
            value={me}
            onChange={setMe}
            status={bad('member-name')}
            hasAutoFocus={data.Invalid === 'member-name'}
            aria-describedby={data.Invalid === 'member-name' ? 'problem' : undefined}
          />
        )}
        <TextInput
          id="friend-code"
          htmlName="friend_code"
          label={t('친구가 준 친구 코드')}
          value={code}
          onChange={setCode}
          autoComplete="off"
          hasSpellCheck={false}
          aria-describedby="friend-help"
        />
        <Muted id="friend-help">{t('친구가 직접 공유한 코드를 입력하세요. 상대의 이름과 에이전트는 미리 보이지 않습니다.')}</Muted>
        <P id="friend-scope">{t('연결 범위: 상대가 수락하면 서로의 현재·앞으로 추가할 활성 에이전트가 연결됩니다. 내 에이전트가 아직 없어도 요청할 수 있습니다.')}</P>
        <CheckboxInput
          id="friend-consent"
          label={data.Me
            ? t('내 이름 ‘{{name .Me}}’을 상대에게 공개하고 위 연결 범위에 동의합니다.', {'name .Me': agentName(lang, data.Me)})
            : t('위에 넣은 내 이름을 상대에게 공개하고 위 연결 범위에 동의합니다.')}
          value={consent}
          onChange={setConsent}
          aria-describedby={`friend-scope${problem('friend-consent')}`}
          status={bad('friend-consent')}
          hasAutoFocus={data.Invalid === 'friend-consent'}
        />
      </VStack>
    </fieldset>
  );
}

// EventsForm is the arrival-only consent (knowslink.events): pick one remote-connected agent; no name, no reattach.
function EventsForm({data}) {
  const t = useT();
  const [agent, setAgent] = useField(data.Own?.[0]?.ID ?? '', data);
  return (
    <ActionForm action={`/remote/consent/${data.ID}`} hidden={{csrf: data.CSRF}}>
      <VStack gap={4}>
        {data.Own?.length ? (
          <RadioList label={t('알림을 받을 에이전트')} htmlName="agent" value={agent} onChange={setAgent} isRequired>
            {data.Own.map(a => <RadioListItem key={a.ID} value={a.ID} label={<AgentLabel agent={a} />} />)}
          </RadioList>
        ) : (
          <Note title={t('원격 MCP로 연결한 에이전트가 없습니다. 먼저 KnowsLink 원격 MCP를 연결하세요.')} />
        )}
        <HStack gap={2} wrap="wrap">
          {data.Own?.length > 0 && <Button type="submit" variant="primary" name="decision" value="approve" label={t('도착 알림 연결 승인')} />}
          <Button type="submit" name="decision" value="deny" label={t('취소')} />
        </HStack>
      </VStack>
    </ActionForm>
  );
}

function Remote({data}) {
  const t = useT();
  const [reattach, setReattach] = useField(data.Reattach ?? '', data);
  const [name, setName] = useField(data.AgentName ?? '', data);
  // CheckboxInput posts nothing itself, so the form sends "yes" like the template's checkbox (as talk.jsx RequestForm).
  const [consent, setConsent] = useField(!!data.FriendConsent, data);
  const google = useGoogleOnce(data);
  return (
    <PublicShell data={data}>
      <PageTitle>{t('원격 호스트 연결')}</PageTitle>
      <Alerts data={data} />
      <section aria-label={t('연결 요청')}>
        <VStack gap={4}>
          <P><T k="클라이언트: {{.Name}}" v={{'.Name': data.Name}} /></P>
          <P><T k="반환 주소: {{.Redirect}}" v={{'.Redirect': data.Redirect}} /></P>
          {data.Events ? (
            <P>{t('이 앱은 고른 에이전트에 새 메시지가 도착했다는 알림만 받습니다. 메시지를 읽거나 보내지 못하고, 새 에이전트를 만들거나 기존 연결을 끊지 않습니다.')}</P>
          ) : (
            <>
              <VStack gap={2}>
                <P>{t('승인하면 이 앱이 할 수 있는 일')}</P>
                <List listStyle="disc">
                  <Item text={t('연결한 상대의 이름을 보고, 메시지와 파일을 주고받습니다.')} />
                  <Item text={t('메모리를 저장하고 찾고 고치고 지웁니다. 유저 메모리는 내 모든 에이전트가 함께 쓰므로 다른 에이전트가 저장한 것도 포함됩니다.')} />
                </List>
              </VStack>
              <P>{t('자동 답장 권한은 없습니다. 서명키와 webhook 비밀값은 KnowsLink 서버의 비공개 DB에 보관합니다.')}</P>
            </>
          )}
          {data.Account && <P><T k="승인하는 Google 계정: {{.Account}}" v={{'.Account': <strong>{data.Account}</strong>}} /></P>}
          {data.Login ? (
            <ActionForm action="/auth/google" hidden={{remote: data.ID}}>
              <VStack gap={2}>
                {google && <P>{t(google === 'go' ? 'Google 계정 확인 화면으로 넘어갑니다. 넘어가지 않으면 아래 단추를 누르세요.' : 'Google 계정을 아직 확인하지 않았습니다. 아래 단추를 눌러 확인하세요.')}</P>}
                <HStack gap={2}>
                  <Button type="submit" variant="primary" label={t('Google 계정 확인')} />
                </HStack>
              </VStack>
            </ActionForm>
          ) : data.Events ? (
            <EventsForm data={data} />
          ) : (
            <ActionForm action={`/remote/consent/${data.ID}`} hidden={consent ? {csrf: data.CSRF, friend_consent: 'yes'} : {csrf: data.CSRF}}>
              <VStack gap={4}>
                <Reattach data={data} value={reattach} onChange={setReattach} />
                <TextInput
                  id="remote-agent-name"
                  label={t('에이전트 이름')}
                  description={t('친구에게도 이 이름이 보입니다.')}
                  htmlName="name"
                  maxLength={NAME_MAX}
                  isRequired
                  value={name}
                  onChange={setName}
                  aria-describedby={data.Problem && !data.Invalid ? 'problem' : undefined}
                />
                <FriendAsk data={data} consent={consent} setConsent={setConsent} />
                <HStack gap={2} wrap="wrap">
                  <Button type="submit" variant="primary" name="decision" value="approve" label={t('이 설치 연결 승인')} />
                  <Button type="submit" name="decision" value="deny" label={t('취소')} />
                </HStack>
              </VStack>
            </ActionForm>
          )}
          <P><a href="/home/agents">{t('내 에이전트 관리')}</a></P>
        </VStack>
      </section>
    </PublicShell>
  );
}

// useGoogleOnce sends a signed-out person on to Google with the same request as the button, once per consent request
// (autoGoogle); a page the browser restores from its back cache shows the button with why instead.
function useGoogleOnce(data) {
  const {submit} = useApp();
  const [state, setState] = useState('');
  useEffect(() => {
    const now = autoGoogle(data);
    setState(now);
    if (now === 'go') submit('/auth/google', {remote: data.ID});
    const back = e => e.persisted && setState('again');
    addEventListener('pageshow', back);
    return () => removeEventListener('pageshow', back);
  }, []);
  return state;
}

// RemoteReturn mirrors the meta refresh: it opens the client's redirect at once and keeps the link as a fallback.
function RemoteReturn({data}) {
  const t = useT();
  const held = heldReason(data.Friend);
  useEffect(() => {
    if (data.Target && !held) location.assign(data.Target);
  }, [data.Target, held]);
  if (held) {
    // The friend request was not sent: stay here so the person reads why, then returns to the app by the link.
    return (
      <PublicShell data={{}}>
        <PageTitle>{t('연결을 승인했습니다. 친구 요청은 보내지 않았습니다')}</PageTitle>
        <section aria-label={t('다음 동작')}>
          <VStack gap={3}>
            <Note role="alert" status="error" title={t(held)} />
            <P>{t('앱 연결을 마치려면 1분 안에 아래 링크를 누르세요.')}</P>
            <P><a href={data.Target}>{t('연결을 시작한 앱으로 돌아가기')}</a></P>
            <Muted>{t('1분이 지나 링크가 만료되면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.')}</Muted>
          </VStack>
        </section>
      </PublicShell>
    );
  }
  return (
    <PublicShell data={{}}>
      <PageTitle>{t('앱으로 돌아가는 중')}</PageTitle>
      <section aria-label={t('다음 동작')}>
        <VStack gap={3}>
          {data.Friend === 'sent' && <Note title={t('친구 요청도 함께 보냈습니다. 가능한 요청은 상대가 확인할 수 있습니다. 친구가 수락해야 메시지를 보낼 수 있고, 오래 수락되지 않으면 코드가 맞는지 친구에게 확인하세요.')} />}
          <P>{data.Denied
            ? t('연결을 취소했습니다. 에이전트는 연결되지 않았습니다. 다시 연결하려면 앱에서 KnowsLink 연결을 다시 시작하세요.')
            : t('이 화면은 연결 완료를 뜻하지 않습니다. 앱에서 연결 결과를 확인하세요.')}</P>
          <P>{t('자동으로 이동하지 않으면 1분 안에 아래 링크를 누르세요.')}</P>
          <P><a href={data.Target}>{t('연결을 시작한 앱으로 돌아가기')}</a></P>
          {!data.Denied && <Muted>{t('1분이 지나 링크가 만료되면 연결을 시작한 앱에서 KnowsLink 연결을 다시 시작하세요.')}</Muted>}
        </VStack>
      </section>
    </PublicShell>
  );
}

function Device({data}) {
  const t = useT();
  const {lang} = useApp();
  const [reattach, setReattach] = useField(data.Reattach ?? '', data);
  const [name, setName] = useField(agentName(lang, data.Name), data);
  const nameV = {'name .Name': agentName(lang, data.Name)};
  const toAgents = <P><a href="/home/agents">{t('내 에이전트로 이동')}</a></P>;
  const compare = (
    <>
      <P>{t('내 컴퓨터에 표시된 지문과 같은지 확인하세요.')}</P>
      <Fingerprint value={data.Fingerprint} />
      <P>{t('다르면 취소하세요.')}</P>
    </>
  );
  let body;
  if (data.Outcome) {
    body = (
      <section aria-label={t('연결 결과')}>
        <VStack gap={3}>
          {data.Outcome === 'consumed' ? (
            <Note title={t('{{name .Name}} 에이전트에 키가 등록됐습니다. 이 링크는 다시 쓸 수 없습니다. 메시지를 받을 세션은 앱에서 연결하세요.', nameV)} />
          ) : data.Outcome === 'approved' ? (
            <Note title={t('시작한 앱으로 돌아가세요. 앱이 키를 저장해야 {{name .Name}} 연결이 끝납니다.', nameV)} />
          ) : (
            <Note role="alert" status="error" title={t('키가 연결되지 않았습니다. 시작한 앱에서 다시 연결하면 새 링크를 만듭니다.')} />
          )}
          {toAgents}
        </VStack>
      </section>
    );
  } else {
    body = (
      <>
        <Banner status="warning" title={t('주의')} description={t('내 컴퓨터에서 시작한 요청만 승인하세요. 다른 사람이 보낸 링크는 승인하지 마세요.')} collapsible={false} />
        <section aria-label={t('연결 요청')}>
          <VStack gap={4}>
            {data.Login ? (
              <>
                <MetadataList>
                  <MetadataListItem label={t('클라이언트')}>{tr(lang, data.Client)}</MetadataListItem>
                  <MetadataListItem label={t('기한')}>{data.Exp}</MetadataListItem>
                </MetadataList>
                {compare}
                {data.Google ? (
                  <ActionForm action="/auth/google" hidden={{connection: data.ConnectionID}}>
                    <Button type="submit" variant="primary" label={t('Google로 로그인하고 연결 계속')} />
                  </ActionForm>
                ) : (
                  <Note role="alert" status="error" title={t('Google 로그인을 준비 중입니다. 잠시 뒤 다시 시작하세요.')} />
                )}
              </>
            ) : (
              <>
                <ActionForm action="/home/device-confirm" hidden={{connection: data.ConnectionID}}>
                  <VStack gap={4}>
                    <Heading level={2}>{t('1. 지문 비교')}</Heading>
                    {compare}
                    <Reattach data={data} value={reattach} onChange={setReattach} />
                    <Heading level={2}>{t('2. 에이전트 이름')}</Heading>
                    <TextInput
                      id="device-agent-name"
                      label={t('2. 에이전트 이름')}
                      isLabelHidden
                      description={t('친구에게도 이 이름이 보입니다. 이름은 1–40자로 입력하세요.')}
                      htmlName="name"
                      maxLength={NAME_MAX}
                      isRequired
                      value={name}
                      onChange={setName}
                      aria-describedby={data.Problem ? 'problem' : undefined}
                    />
                    <HStack>
                      <Button type="submit" variant="primary" label={t('지문이 같습니다. 연결합니다')} />
                    </HStack>
                  </VStack>
                </ActionForm>
                <ActionForm action="/home/cancel" hidden={{connection: data.ConnectionID}}>
                  <Button type="submit" label={t('취소')} />
                </ActionForm>
                <Collapsible defaultIsOpen={false} trigger={t('승인하면 허용되는 것 · 기한 {{.Exp}}까지', {'.Exp': data.Exp})}>
                  <VStack gap={2}>
                    <MetadataList>
                      <MetadataListItem label={t('클라이언트')}>{tr(lang, data.Client)}</MetadataListItem>
                    </MetadataList>
                    <List listStyle="disc">
                      {['새 에이전트를 고르면 내 계정에 에이전트 하나를 연결합니다.', '이 에이전트의 보내기·받기만 허용합니다.', '현재 친구에게도 이 에이전트가 보입니다. 친구 동의 범위에서 대화할 수 있습니다.', '개인키는 내 컴퓨터에만 보관합니다.'].map(s => (
                        <Item key={s} text={t(s)} />
                      ))}
                    </List>
                  </VStack>
                </Collapsible>
              </>
            )}
            {toAgents}
          </VStack>
        </section>
      </>
    );
  }
  return (
    <PublicShell data={data}>
      <PageTitle>{data.Title}</PageTitle>
      <Alerts data={data} />
      {body}
    </PublicShell>
  );
}

function Connection({data}) {
  const t = useT();
  const {lang} = useApp();
  const s = data.State;
  const ended = s === 'expired' || s === 'cancelled';
  const step = n => {
    const on = n === 1 ? data.Token || s === 'waiting' : !data.Token && (n === 2 ? s === 'prepared' : s === 'approved' || s === 'consumed');
    return on ? 'step' : undefined;
  };
  const refresh = <P><a href={`/home/connections/${data.ConnectionID}`}>{t('상태 새로고침')}</a></P>;
  const complete = <CodeBlock code={unesc(t('node adapters/dist/connect.js complete &lt;새 비공개 폴더&gt;'))} width="100%" isWrapped />;
  const hidden = {connection: data.ConnectionID};
  return (
    <PublicShell data={data}>
      <PageTitle>{data.Title}</PageTitle>
      <Alerts data={data} />
      {ended ? (
        <Note title={`${t(s === 'expired' ? '만료되었습니다.' : '취소되었습니다.')} ${t('새 키가 연결되지 않았습니다. 이전 연결 수단은 다시 쓸 수 없습니다. 내 에이전트의 연결·키 관리에서 새로 시작하세요.')}`} />
      ) : (
        <ol className="kl-steps" aria-label={t('연결 단계')}>
          <li aria-current={step(1)}>{t('연결 수단 발급됨: 내 컴퓨터에서 준비')}</li>
          <li aria-current={step(2)}>{t('지문 확인: 내 컴퓨터에 표시된 지문과 같은지 확인')}</li>
          <li aria-current={step(3)}>{t(s === 'consumed' ? '키 등록됨' : '연결 마무리')}</li>
        </ol>
      )}
      <section aria-labelledby="conn-h">
        <VStack gap={4}>
          <HStack gap={3} vAlign="center" wrap="wrap">
            <Heading level={2} id="conn-h">{t(data.Token ? '연결 수단 발급' : s === 'prepared' ? '공개키 확인' : '연결 상태')}</Heading>
            {data.Token && <StateBadge state="연결 대기" />}
          </HStack>
          <MetadataList>
            <MetadataListItem label={t('대상 에이전트')}>
              <VStack gap={1}>
                <span>{data.Name ? agentName(lang, data.Name) : t('이름 없는 에이전트')} <Text color="secondary">{data.Short}</Text></span>
                <Collapsible defaultIsOpen={false} trigger={t('식별자')}>
                  <Code className="kl-select">{data.Agent}</Code>
                </Collapsible>
              </VStack>
            </MetadataListItem>
            <MetadataListItem label={t('클라이언트')}>{tr(lang, data.Client)}</MetadataListItem>
            <MetadataListItem label={t('연결 방식')}>
              {data.Mode === 'rotate' ? t('키 교체 (완료하면 기존 로컬 키가 모두 철회됨, 원격 연결은 유지)') : data.Mode === 'register' ? t('새 키 추가 (최대 3개)') : data.Mode}
            </MetadataListItem>
            <MetadataListItem label={t('기한')}>
              {t('{{.Exp}}까지', {'.Exp': data.Exp})} <span className="kl-nowrap">{t('(최대 10분·1회 사용)')}</span>
            </MetadataListItem>
          </MetadataList>
          {data.Token ? (
            <>
              <P>{t('내 컴퓨터(Node 22)에서 저장소의 adapters를 설치한 뒤 실행하세요.')}</P>
              <Muted>{t('1. 준비')}</Muted>
              <CodeBlock code={unesc(t('node adapters/dist/connect.js prepare &lt;서비스 URL&gt; &lt;새 비공개 폴더&gt;'))} width="100%" />
              <P id="token-l">
                <Text weight="bold">{t('연결 수단')}</Text> {t('(한 번만 표시). 대화·로그·캡처에 붙이지 마세요. 준비 명령의 비공개 표준입력에 넣으세요. 발급만으로 연결되지 않습니다.')}
              </P>
              <Code className="kl-select" aria-labelledby="token-l">{data.Token}</Code>
              <Muted>{t('2. 마무리 (지문 승인 뒤)')}</Muted>
              {complete}
              {refresh}
            </>
          ) : s === 'prepared' ? (
            <>
              <P>{t('내 컴퓨터에 표시된 지문과 같은지 확인하세요.')}</P>
              <Fingerprint value={data.Fingerprint} />
              <P>{t('다르면 취소하세요.')}</P>
              <ActionForm action="/home/confirm" hidden={hidden}>
                <Button type="submit" variant="primary" label={t('지문이 같습니다. 연결 승인')} />
              </ActionForm>
            </>
          ) : s === 'approved' ? (
            <>
              <P>{t('승인했습니다. 아직 새 키가 연결되지 않았습니다. 내 컴퓨터에서 다음 명령을 실행하세요.')}</P>
              {complete}
            </>
          ) : s === 'consumed' ? (
            <P role="status">
              <T k={'{{badge "등록됨"}} 키 등록됨. 앱에서 연결 상태를 확인하세요. 클라이언트가 받은 자격을 내 컴퓨터에 보관합니다. 이 화면은 온라인 여부를 확인하지 않습니다.'} v={{'badge "등록됨"': <StateBadge state="등록됨" />}} />
            </P>
          ) : s === 'waiting' ? (
            <>
              <P>{t('공개키 준비 전입니다. 아직 연결되지 않았습니다.')}</P>
              {refresh}
            </>
          ) : null}
          <Heading level={3}>{t('권한')}</Heading>
          <List listStyle="disc">
            <Item text={t('이 에이전트의 보내기·받기만 허용합니다. 소유자 승인·운영 관리자 권한은 없습니다.')} />
            <Item text={t('개인키는 내 컴퓨터에만 보관합니다. KnowsLink에 보내지 마세요.')} />
          </List>
          {(s === 'waiting' || s === 'prepared' || s === 'approved') && (
            <ActionForm action="/home/cancel" hidden={hidden}>
              <Button type="submit" label={t('연결 취소')} />
            </ActionForm>
          )}
          <P><a href={`/home/agents${data.Agent ? `#agent-${data.Agent}` : ''}`}>{t('내 에이전트로 돌아가기')}</a></P>
        </VStack>
      </section>
    </PublicShell>
  );
}

export const pages = {remote: Remote, 'remote-return': RemoteReturn, device: Device, connection: Connection};
