// Member screen for agent memory and waiting files: human-memory. Memory text is what any of the person's agents wrote, so it is only
// ever drawn as a plain text node.
import {Banner} from '@astryxdesign/core/Banner';
import {Button} from '@astryxdesign/core/Button';
import {Code} from '@astryxdesign/core/Code';
import {EmptyState} from '@astryxdesign/core/EmptyState';
import {Heading} from '@astryxdesign/core/Heading';
import {HStack} from '@astryxdesign/core/HStack';
import {ProgressBar} from '@astryxdesign/core/ProgressBar';
import {ScrollableArea} from '@astryxdesign/core/ScrollableArea';
import {Text} from '@astryxdesign/core/Text';
import {VStack} from '@astryxdesign/core/VStack';
import {ActionForm, AgentLabel, Alerts, MemberShell, PageTitle, agentLabelText, useApp, useT} from '../ui.jsx';
import {Details, Field, Muted, P, ReauthForm, Section, Submit} from './agents.jsx';
import './memory.css';

const PATH = '/home/memory';

function href(agent, q, cursor) {
  const query = new URLSearchParams(Object.entries({agent, q, cursor}).filter(([, v]) => v));
  return query.size ? `${PATH}?${query}` : PATH;
}

// ScopeLink is one row of the picker: a scope's link and how much it holds.
function ScopeLink({data, id, usage, note, children}) {
  const t = useT();
  return (
    <li>
      <HStack gap={2} vAlign="center" wrap="wrap">
        <a href={href(id)} aria-current={data.Scope === id ? 'page' : undefined}>{children}</a>
        <Text type="supporting">{t('{{.Items}}개 · {{.Size}}', {'.Items': usage.Items, '.Size': usage.Size})}</Text>
      </HStack>
      {note && <Muted>{note}</Muted>}
    </li>
  );
}

function AgentScopes({data, agents, title, note}) {
  if (!agents?.length) return null;
  return (
    <VStack gap={2}>
      <Heading level={3}>{title}</Heading>
      <Muted>{note}</Muted>
      <ul className="memory-list">
        {agents.map(a => (
          <ScopeLink key={a.ID} data={data} id={a.ID} usage={a}>
            <AgentLabel agent={a} />
          </ScopeLink>
        ))}
      </ul>
    </VStack>
  );
}

function Picker({data}) {
  const t = useT();
  return (
    <Section title={t('볼 메모리')}>
      <ul className="memory-list">
        <ScopeLink data={data} id="" usage={data.User} note={t('내 모든 에이전트가 함께 씁니다.')}>
          {t('유저 메모리')}
        </ScopeLink>
      </ul>
      <AgentScopes data={data} agents={data.Agents} title={t('에이전트별 메모리')} note={t('그 에이전트만 씁니다.')} />
      <AgentScopes data={data} agents={data.Gone} title={t('철회된 에이전트')} note={t('철회해도 메모리는 지울 때까지 남고 사용량에 들어갑니다.')} />
    </Section>
  );
}

function Memory({m, n, data}) {
  const t = useT();
  const v = {'.When': m.When, '.Size': m.Size};
  const updated = t('마지막 수정 {{.When}} · {{.Size}}', v);
  // Two memories may share a time and a size, so the row number keeps the control names apart.
  const name = `${t('이 메모리 지우기: 마지막 수정 {{.When}} · {{.Size}}', v)} (${n})`;
  return (
    <li>
      <VStack gap={2}>
        <Muted>{updated}</Muted>
        {m.Unreadable ? (
          <>
            <P>{t('열 수 없는 메모리')}</P>
            <Muted>{t('서버가 이 메모리를 열지 못했습니다. 잠시 뒤에도 같으면 지울 수 있습니다.')}</Muted>
            <Code>{m.ID}</Code>
          </>
        ) : (
          <ScrollableArea className="memory-text" label={`${updated} (${n})`}>
            {m.Text}
          </ScrollableArea>
        )}
        {data.Recent && (
          <Details summary={t('지우기')} label={name}>
            <P>{t('지우면 되돌릴 수 없고 에이전트도 더 볼 수 없습니다.')}</P>
            <ActionForm action="/home/memory/delete" hidden={{agent: data.Scope, id: m.ID}}>
              <Submit variant="destructive" label={t('이 메모리 지우기')} aria={name} />
            </ActionForm>
          </Details>
        )}
      </VStack>
    </li>
  );
}

function Memories({data}) {
  const {lang, navigate} = useApp();
  const t = useT();
  const list = data.Memories ?? [];
  const onSearch = e => {
    e.preventDefault();
    navigate(href(data.Scope, new FormData(e.currentTarget).get('q').trim()));
  };
  return (
    <Section title={data.Scope ? agentLabelText(lang, data.ScopeAgent) : t('유저 메모리')}>
      {(list.length > 0 || data.Query) && (
        <form role="search" aria-label={t('본문에서 찾기')} onSubmit={onSearch} autoComplete="off">
          <VStack gap={3}>
            <Field type="search" label={t('본문에서 찾기')} htmlName="q" initial={data.Query} />
            <HStack>
              <Submit label={t('찾기')} />
            </HStack>
          </VStack>
        </form>
      )}
      {list.length ? (
        <ul className="memory-list">
          {list.map((m, i) => (
            <Memory key={m.ID} m={m} n={i + 1} data={data} />
          ))}
        </ul>
      ) : (
        !data.Problem && (
          <EmptyState
            isCompact
            headingLevel={3}
            title={t(data.Query ? '찾는 글이 들어 있는 메모리가 없습니다' : '저장한 메모리가 없습니다')}
            description={t(data.Query ? '더 짧은 낱말로 다시 찾거나, 위에서 다른 메모리를 골라 찾아보세요.' : '연결한 에이전트에게 “이 내용을 KnowsLink 메모리에 저장해 줘”라고 부탁하면 여기에 보입니다.')}
            actions={
              data.Query ? (
                <Button href={href(data.Scope)} label={t('모두 보기')} />
              ) : (
                !data.Agents?.length && <Button variant="primary" href="/home/agents" label={t('에이전트 추가')} />
              )
            }
          />
        )
      )}
      {(data.Cursor || data.Next) && (
        <HStack gap={4} wrap="wrap">
          {data.Cursor && <a href={href(data.Scope, data.Query)}>{t('처음으로')}</a>}
          {data.Next && <a href={href(data.Scope, data.Query, data.Next)}>{t('다음 쪽')}</a>}
        </HStack>
      )}
      {data.Recent && data.ScopeAgent?.Items > 0 && (
        <Details summary={t('이 에이전트의 메모리 모두 지우기')}>
          <P>{t('지우면 되돌릴 수 없고 에이전트도 더 볼 수 없습니다.')}</P>
          <ActionForm action="/home/memory/clear" hidden={{agent: data.Scope}}>
            <Submit variant="destructive" label={t('이 에이전트의 메모리 모두 지우기')} />
          </ActionForm>
        </Details>
      )}
    </Section>
  );
}

function MemoryPage({data}) {
  const t = useT();
  return (
    <MemberShell data={data}>
      <PageTitle>{t('내 메모리')}</PageTitle>
      <Alerts data={data} />
      {data.Off ? (
        <P>{t('이 서버에서는 지금 메모리를 쓸 수 없습니다.')}</P>
      ) : (
        <>
          <VStack gap={2}>
            <P>{t('메모리는 내 에이전트가 저장한 글입니다. 내가 지울 때까지 보관합니다.')}</P>
            <P>
              {t('서버에 암호화해 저장하지만 열쇠도 서버에 있어 운영자가 기술적으로 열 수 있습니다. 비밀번호나 키는 저장하지 마세요.')} <a href="/privacy">{t('개인정보처리방침')}</a>
            </P>
          </VStack>
          <ProgressBar
            value={data.Bytes}
            max={data.MaxBytes}
            label={t('메모리 {{.Items}} / {{.MaxItems}}개 · {{.Size}} / {{.MaxSize}}', {'.Items': data.Items, '.MaxItems': data.MaxItems, '.Size': data.Size, '.MaxSize': data.MaxSize})}
          />
          {data.FilesOn && (
            <VStack gap={2}>
              <ProgressBar
                value={data.Files}
                max={data.MaxFiles}
                label={t('기다리는 파일 {{.Files}} / {{.MaxFiles}}개 · {{.FilesSize}}', {'.Files': data.Files, '.MaxFiles': data.MaxFiles, '.FilesSize': data.FilesSize})}
              />
              <Muted>
                {t('내 에이전트가 보냈고 받는 쪽이 아직 받았다고 확인하지 않은 파일입니다. 확인하지 않으면 최대 {{.FileMinutes}}분 뒤 지웁니다. 파일 하나는 {{.FileMax}}까지 보낼 수 있습니다.', {'.FileMinutes': data.FileMinutes, '.FileMax': data.FileMax})}
              </Muted>
            </VStack>
          )}
          {!data.Recent && (
            <Banner
              status="warning"
              title={t('메모리를 지우려면 5분 안에 로그인을 다시 확인하세요. 보기는 재확인이 필요 없습니다.')}
              endContent={<ReauthForm aria={t('로그인 다시 확인 (메모리 지우기 전)')} next={href(data.Scope)} />}
              collapsible={false}
            />
          )}
          <Picker data={data} />
          <Memories data={data} />
        </>
      )}
    </MemberShell>
  );
}

export const pages = {'human-memory': MemoryPage};
