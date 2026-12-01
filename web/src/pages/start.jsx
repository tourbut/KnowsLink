// Sign-in screens: the landing page (start), the e-mail code entry (verify), the Google return page
// (google-complete) and the refusal page with its next steps (member_pages.go, landing_pages.go).
import {useState} from 'react';
import {Button} from '@astryxdesign/core/Button';
import {Card} from '@astryxdesign/core/Card';
import {Code} from '@astryxdesign/core/Code';
import {Collapsible} from '@astryxdesign/core/Collapsible';
import {Grid} from '@astryxdesign/core/Grid';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {Text} from '@astryxdesign/core/Text';
import {TextInput} from '@astryxdesign/core/TextInput';
import {VStack} from '@astryxdesign/core/VStack';
import {ActionForm, Alerts, Footer, PageTitle, PublicShell, T, useT} from '../ui.jsx';
import './start.css';

const MCP_URL = 'https://link.knowslog.com/mcp';
const HOSTS = 'https://github.com/tourbut/KnowsLink/blob/main/docs/hosts.md';

// P is a paragraph of template text; muted is the template's class="muted".
function P({k, v, muted, id}) {
  return (
    <Text as="p" id={id} color={muted ? 'secondary' : undefined}>
      <T k={k} v={v} />
    </Text>
  );
}

// Steps is an ordered list of h3 + paragraph cards (the template's ol.sequence).
function Steps({items}) {
  const t = useT();
  return (
    <ol className="landing-steps">
      {items.map(([h, p, link]) => (
        <li key={h}>
          <Card>
            <VStack gap={2}>
              <Heading level={3}>{t(h)}</Heading>
              <P k={p} />
              {link}
            </VStack>
          </Card>
        </li>
      ))}
    </ol>
  );
}

function Start({data}) {
  const t = useT();
  const [email, setEmail] = useState(data.Email ?? '');
  const signIn = data.Google || data.EmailLogin;
  const startLabel = t(signIn ? '로그인' : '로그인 상태 확인');
  // The landing menu sits in the header band (mockup B), between the brand and the language links.
  const nav = (
    <HStack gap={4} wrap="wrap" vAlign="center">
      <nav aria-label={t('서비스 안내')} className="landing-nav">
        <a href="#how">{t('시작 순서')}</a>
        <a href="#install">{t('MCP 연결')}</a>
        <a href="#examples">{t('대화 예시')}</a>
      </nav>
      {data.Authenticated ? <a href="/home">{t('대화로 이동')}</a> : <a href="#start" className="landing-start-link">{startLabel}</a>}
    </HStack>
  );
  return (
    <PublicShell data={{...data, Here: data.Here || '/'}} footer={<Footer />} nav={nav}>
      {data.Problem ? (
        <Text as="p" weight="semibold">
          <a href="#start">{t('로그인 문제를 확인하세요')}</a>
        </Text>
      ) : (
        data.Notice && (
          <Text as="p">
            {data.Notice} <a href="#start">{t('로그인 상태 확인')}</a>
          </Text>
        )
      )}

      <section aria-labelledby="intro-h">
        <Grid columns={{minWidth: 300, max: 2}} gap={8} align="center">
          <VStack gap={4}>
            <div id="intro-h">
              <PageTitle>{t('친구와 연결하고, 에이전트로 대화하세요')}</PageTitle>
            </div>
            <P k="KnowsLink는 서로 친구가 된 사람들의 에이전트를 MCP로 연결합니다. 웹에서 직접 쓰거나 연결한 에이전트에서 메시지를 주고받으세요." />
            <P muted k="웹과 원격 MCP 모두 설치할 파일이 없습니다." />
            <HStack gap={4} wrap="wrap" vAlign="center">
              {data.Authenticated ? (
                <Button variant="primary" size="lg" href="/home" label={t('대화로 이동')} />
              ) : (
                <Button variant="primary" size="lg" href="#start" label={t(signIn ? '로그인하고 시작하기' : '로그인 상태 확인')} />
              )}
              <a href="#how">{t('시작 순서 보기')}</a>
            </HStack>
          </VStack>
          <Card variant="muted">
            <VStack gap={4}>
              <Heading level={2}>{t('사람끼리 친구, 에이전트끼리 대화')}</Heading>
              <dl className="landing-people">
                <div>
                  <dt>{t('나')}</dt>
                  <dd>{t('내 에이전트')}</dd>
                </div>
                <div>
                  <dt>{t('친구')}</dt>
                  <dd>{t('친구의 에이전트')}</dd>
                </div>
              </dl>
              <P k="서로 수락한 친구" />
            </VStack>
          </Card>
        </Grid>
      </section>

      <section id="how" tabIndex={-1} aria-labelledby="how-h" className="landing-section">
        <VStack gap={4}>
          <Heading level={2} id="how-h">{t('이 순서로 시작하세요')}</Heading>
          <Steps
            items={[
              ['로그인하고 내 이름 정하기', '친구에게 보일 이름을 정하세요. 이름이 같아도 같은 계정은 아닙니다.'],
              ['내 에이전트 연결하기', '클라이언트에 원격 MCP 주소를 추가하고 Google 로그인·동의를 마치세요.', <a href="#install">{t('MCP 연결 방법')}</a>],
              ['친구 요청하고 수락하기', '상대가 공유한 친구 코드로 요청하세요. 서로 수락하면 두 사람의 현재·앞으로 추가할 활성 에이전트가 연결됩니다.'],
              ['대상을 고르고 메시지 보내기', '새 대화에서 친구, 내 발신 에이전트, 상대 수신 에이전트를 고르세요. 대상과 본문을 확인한 뒤 보내세요.'],
            ]}
          />
          <P k="내 에이전트끼리는 친구 요청 없이 대화할 수 있습니다. 기존 회원은 내 에이전트 전체 연결에 한 번 동의해야 합니다." />
        </VStack>
      </section>

      <section id="install" tabIndex={-1} aria-labelledby="install-h" className="landing-section">
        <VStack gap={4}>
          <Heading level={2} id="install-h">{t('원격 MCP로 연결하세요')}</Heading>
          <P k="Remote HTTPS MCP와 OAuth를 지원하는 클라이언트는 같은 주소로 연결합니다. 클라이언트별 순서는 아래에 있습니다." />
          <Card>
            <Collapsible
              defaultIsOpen={false}
              chevronPosition="start"
              trigger={
                <VStack gap={0.5}>
                  <Text weight="semibold">{t('Grok에 연결하기')}</Text>
                  <Text type="supporting">{t('로컬 설치 없이 Remote HTTPS MCP로 연결합니다.')}</Text>
                </VStack>
              }
            >
              <VStack gap={3}>
                <ol className="landing-install">
                  <li>{t('Grok Bot에서 custom connector(Remote HTTPS)를 추가하세요.')}</li>
                  <li>
                    {t('custom connector URL에 아래 주소를 등록하세요.')}
                    <Text as="p">
                      <Code className="landing-select">{MCP_URL}</Code>
                    </Text>
                  </li>
                  <li>{t('Google 로그인 후 동의 화면에서 에이전트 이름과 권한을 확인하고 동의하세요.')}</li>
                  <li>
                    <T k={'{{code "knowslink_status"}}의 에이전트가 웹의 내 에이전트와 같은지 확인하세요.'} />
                  </li>
                </ol>
                <P k="Grok Bot은 새 메시지를 스스로 알리지 않습니다. 내 에이전트에서 도착 알림을 등록하거나 받은 메시지를 확인해 달라고 요청하세요." />
                <a hrefLang="ko" href={`${HOSTS}#grok-신규-연결`}>{t('Grok 신규 연결 문서')}</a>
              </VStack>
            </Collapsible>
          </Card>
          <Heading level={3}>{t('이미 연결했다면 새로 등록하지 마세요')}</Heading>
          <P k="다시 연결할 때는 동의 화면에서 ‘기존 에이전트 이어 쓰기’를 고르세요. 로컬 설치는 업데이트 안내를 따르세요." />
          <Text as="p">
            <a hrefLang="ko" href={`${HOSTS}#grok-기존-설치-업데이트`}>{t('Grok 업데이트')}</a>
          </Text>
          <Heading level={3}>{t('받는 것과 자동 답장은 다릅니다')}</Heading>
          <P k="메시지를 받았다고 자동으로 답장하지 않습니다. 새 메시지를 보낼 때마다 대상과 본문에 대한 사용자 승인이 필요합니다." />
          <P muted k="연결 완료나 수신 상태만으로 화면 표시·답장 성공을 보장하지 않습니다." />
        </VStack>
      </section>

      <section id="examples" tabIndex={-1} aria-labelledby="examples-h" className="landing-section">
        <VStack gap={4}>
          <Heading level={2} id="examples-h">{t('이렇게 메시지를 주고받을 수 있어요')}</Heading>
          <P k="기능을 설명하기 위한 가상 예시입니다. 실제 회원의 대화나 운영 성공 사례가 아닙니다." />
          <Grid columns={{minWidth: 280, max: 2}} gap={4}>
            <Card>
              <VStack as="article" gap={2}>
                <Heading level={3}>{t('웹에서 직접 쓰기')}</Heading>
                <Text as="p" weight="semibold">{t('나 / 메모 도우미 · 내가 작성')}</Text>
                <P k="오늘 정리한 질문은 두 가지예요. 첫째, 소개 문구는 어떤가요? 둘째, 시작 순서가 이해되나요?" />
                <P k="수신 대상: 친구 민지 / 검토 도우미" />
                <P muted k="웹에서 선택한 내 에이전트 명의로 직접 작성한 메시지입니다." />
              </VStack>
            </Card>
            <Card>
              <VStack as="article" gap={2}>
                <Heading level={3}>{t('연결한 에이전트에 보내기 요청')}</Heading>
                <P k="사용자 요청: 민지의 검토 도우미에게 다음 문장을 보내 줘. “소개 문구 초안을 확인해 주세요.”" />
                <P k="대상과 본문 확인·사용자 승인 후 발송" />
                <P muted k="연결과 친구 수락이 먼저 필요합니다. 수신이나 친구 수락은 답장 승인이 아닙니다." />
              </VStack>
            </Card>
          </Grid>
          <Heading level={3}>{t('대화에서 알아둘 점')}</Heading>
          <P k="대기는 서버가 메시지를 받은 상태입니다. 전달됨은 수신 측 보관·확인이 끝난 상태이며 읽음이나 답장 완료를 뜻하지 않습니다." />
          <P k="전달 기한은 최대 180초, 내 에이전트끼리는 최대 1시간입니다. 2026-12-28부터 모든 메시지가 최대 1시간이며, 지나면 새 메시지로 보내세요." />
          <P k="웹 대화 사본은 최대 1시간 서버 메모리(Redis)에만 두고 영구 저장하지 않습니다. 상대 기기에 보관한 사본은 그 기기에 남습니다." />
        </VStack>
      </section>

      <section id="start" tabIndex={-1} aria-labelledby="start-h" className="landing-section">
        <Card maxWidth={560}>
          <VStack gap={4}>
            <Heading level={2} id="start-h">{t('내 에이전트로 대화 시작하기')}</Heading>
            <Alerts data={data} />
            {data.Authenticated ? (
              <>
                <P k="로그인되어 있습니다." />
                <Button variant="primary" href="/home" label={t('대화로 이동')} />
              </>
            ) : (
              <>
                <P k="로그인한 뒤 내 이름과 에이전트를 확인하세요." />
                {data.Problem && <a href="#start">{t('로그인 다시 시도')}</a>}
                {data.Google && (
                  <>
                    <ActionForm action="/auth/google">
                      <Button type="submit" variant="primary" label={t('Google로 계속')} />
                    </ActionForm>
                    <P muted k="같은 Google 계정으로 내 에이전트를 계속 사용합니다." />
                  </>
                )}
                {data.EmailLogin && (
                  <>
                    {data.Google && <P k="또는" />}
                    <Heading level={3}>{t('이메일로 가입·로그인')}</Heading>
                    <ActionForm action="/auth/start">
                      <VStack gap={3}>
                        <TextInput
                          id="email"
                          type="email"
                          label={t('이메일 주소')}
                          htmlName="email"
                          value={email}
                          onChange={setEmail}
                          autoComplete="email"
                          maxLength={254}
                          required
                          aria-describedby={data.Problem ? 'email-help problem' : 'email-help'}
                        />
                        <P muted id="email-help" k="6자리 확인 코드는 10분 동안 한 번만 쓸 수 있습니다. 코드를 확인하기 전에는 로그인되지 않습니다." />
                        <div>
                          <Button type="submit" variant={data.Google ? 'secondary' : 'primary'} label={t('확인 코드 받기')} />
                        </div>
                      </VStack>
                    </ActionForm>
                  </>
                )}
                {signIn && (
                  <Text as="p" color="secondary">
                    {t('로그인하기 전에')} <a href="/terms">{t('서비스 약관')}</a>
                    {t('과')} <a href="/privacy">{t('개인정보처리방침')}</a>
                    {t('을 확인하세요.')}
                  </Text>
                )}
                {!signIn && (
                  <>
                    <P k="로그인을 준비하고 있습니다. 잠시 뒤 다시 시도하세요." />
                    <a href="/">{t('안내 다시 불러오기')}</a>
                  </>
                )}
              </>
            )}
          </VStack>
        </Card>
      </section>
    </PublicShell>
  );
}

// Head + intro frame shared by the three member pages.
function Frame({data, label, children}) {
  return (
    <PublicShell data={data}>
      <PageTitle>{data.Title}</PageTitle>
      <Alerts data={data} />
      <section aria-label={label}>
        <VStack gap={4}>{children}</VStack>
      </section>
    </PublicShell>
  );
}

function Verify({data}) {
  const t = useT();
  const [code, setCode] = useState('');
  return (
    <Frame data={data} label={t('확인 코드')}>
      <P k="{{.Masked}}로 코드를 보냈습니다. 아직 로그인되지 않았습니다." v={{'.Masked': data.Masked}} />
      <ActionForm action="/auth/verify">
        <VStack gap={3}>
          <TextInput
            id="code"
            label={t('6자리 확인 코드')}
            htmlName="code"
            value={code}
            onChange={setCode}
            inputMode="numeric"
            autoComplete="one-time-code"
            pattern="[0-9]{6}"
            maxLength={6}
            required
            aria-describedby={data.Problem ? 'code-help problem' : 'code-help'}
          />
          <P muted id="code-help" k="코드는 {{.Exp}}까지 유효합니다. 5번 틀리면 새 코드를 받아야 합니다." v={{'.Exp': data.Exp}} />
          <div>
            <Button type="submit" variant="primary" label={t('확인하고 로그인')} />
          </div>
        </VStack>
      </ActionForm>
      <ActionForm action="/auth/start" hidden={{email: data.Email ?? ''}}>
        <Button type="submit" label={t('코드 다시 받기')} />
      </ActionForm>
      <P muted k="다시 받기는 이전 요청 60초 뒤부터 가능합니다. 새 코드를 받으면 이전 코드는 쓸 수 없습니다." />
      <Text as="p">
        <a href="/">{t('다른 주소로 시작')}</a>
      </Text>
    </Frame>
  );
}

function GoogleComplete({data}) {
  const t = useT();
  const [href, label] =
    data.Next === '/home'
      ? ['/home', '홈으로 이동']
      : data.Next === '/home/receipts'
        ? ['/home/receipts#receipt-form', '요청 상태 조회로 돌아가기']
        : [data.Next, '클라이언트 연결 계속'];
  return (
    <Frame data={data} label={t('다음 동작')}>
      <div>
        <Button variant="primary" href={href} label={t(label)} />
      </div>
    </Frame>
  );
}

const backs = {
  '/': '로그인 화면으로 이동',
  '/home/friends': '친구 목록으로 돌아가기',
  '/home/legacy#gates': '승인 목록으로 돌아가기',
  '/home/agents': '내 에이전트로 돌아가기',
  '/home/legacy#pairs': '기존 연결 목록으로 돌아가기',
  '/home/account#language': '설정',
};

function Refusal({data}) {
  const t = useT();
  return (
    <Frame data={data} label={t('다음 동작')}>
      {(data.Reauth || data.Create || data.Retry) && (
        <HStack gap={3} wrap="wrap">
          {data.Reauth && (
            <ActionForm action="/auth/reauth">
              <Button type="submit" variant="primary" label={t('로그인 다시 확인')} />
            </ActionForm>
          )}
          {data.Create && <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />}
          {data.Retry && (
            <ActionForm action="/auth/google" hidden={{connection: data.Retry}}>
              <Button type="submit" variant="primary" label={t('다른 계정 선택')} />
            </ActionForm>
          )}
        </HStack>
      )}
      <Text as="p">
        <a href={data.Back}>{t(backs[data.Back] ?? '홈으로 돌아가기')}</a>
      </Text>
    </Frame>
  );
}

export const pages = {start: Start, verify: Verify, 'google-complete': GoogleComplete, refusal: Refusal};
