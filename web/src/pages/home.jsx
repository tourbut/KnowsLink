// The member home (human-home): its own chunk, so the first screen after sign-in does not wait for the conversation
// screens and their form controls.
import {Button} from '@astryxdesign/core/Button';
import {Card} from '@astryxdesign/core/Card';
import {EmptyState} from '@astryxdesign/core/EmptyState';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {List, ListItem} from '@astryxdesign/core/List';
import {Text} from '@astryxdesign/core/Text';
import {VStack} from '@astryxdesign/core/VStack';
import {agentName, tr} from '../i18n.js';
import {appText} from '../app-text.js';
import {Alerts, MemberShell, PageTitle, StateBadge, useApp, useT} from '../ui.jsx';
import './home.css';

export const some = v => Array.isArray(v) && v.length > 0;
export const P = ({children, id, muted}) => (
  <Text as="p" id={id} type={muted ? 'supporting' : 'body'}>
    {children}
  </Text>
);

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

export const pages = {'human-home': HumanHome};
