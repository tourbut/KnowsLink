---
id: D07
title: 데이터베이스설계서
status: review
updated: 2026-12-27
owner: dev
tasks: [SAR-MVP-001-DEV, SAR-PUBLIC-IDENTITY-001-DEV, SAR-PUBLIC-AGENTS-001-DEV, SAR-PUBLIC-AGENTS-001-DEV-FIX, SAR-PUBLIC-MESSAGES-001-DEV, SAR-PUBLIC-MESSAGES-001-DEV-FIX-2, SAR-PUBLIC-MESSAGES-001-DEV-FIX-3, SAR-SSE-INSTALL-001-DEV, SAR-HUMAN-PEER-001-DEV, SAR-REFACTOR-002-DEV, SAR-DB-WAIT-001, SAR-MSG-EPHEMERAL-001, SAR-REDIS-CAP-001-DEV, SAR-EVENTS-SECRET-001-DEV, SAR-GROK-WAKE-002-DEV, SAR-AGENT-REATTACH-001-DEV, SAR-MEMORY-001-DEV, SAR-FILES-001-DEV, SAR-REMOTE-KEY-SEAL-001-DEV, SAR-REMOTE-KEY-ROTATE-001-DEV, CLAUDE-ROUTINE-WAKE-001]
upstream: [D02]
summary: singleton Postgres 상태와 epoch CAS 및 처리량 한계를 정의한다
---

# KnowsLink DB 설계

## SAR-FILES-001-DEV 파일 저장과 봉인

새 테이블과 migration은 없다. 파일 하나는 두 곳에 나뉜다.

| 곳 | 내용 | 수명 |
|---|---|---|
| Redis(`ephemeral.Files`) | 정보: 이름·형식·크기·sha256·보낸/받는 에이전트·관계·기한·현재 주소의 해시 | 메시지 기록과 같은 키. 최대 1시간 |
| 디스크(`KNOWSLINK_FILE_DIR/<파일 ID>`, 0600) | 봉인한 내용. 이름에 UUID만 쓴다 | 정보가 사라지면 지운다 |

- **봉인:** 보낸 유저의 데이터 열쇠(`owner_keys`)로 256 KB 조각마다 `sealed:v2:` 한 줄을 쓴다. AAD는 `recordAAD("file", owner, 보낸 agent, "<id>/<크기>/<조각 번호>")`라 다른 파일·다른 자리에서는 열리지 않는다. 디스크 크기는 원본의 약 4/3배다.
- **순서:** 정보를 먼저 commit하고 디스크에 쓴 뒤, 크기·sha256이 맞을 때만 "받을 수 있음"으로 commit한다. 실패하면 둘 다 지운다. 주기 정리는 정보가 없는 파일을 지운다(Redis와 relay가 함께 재시작한 뒤도 같다).
- **잠금:** 내용을 읽고 쓰는 동안 relay 상태 행과 `owner_keys` 행을 잡지 않는다.
- **상한:** 기다리는 파일은 보낸 유저당 20개, 전체 100개다. 기본 10 MB면 디스크를 최대 약 1.4 GB 쓴다.
- **계정 삭제:** 유저의 열쇠 행을 지우면 남은 파일도 열 수 없다.

## SAR-MEMORY-001-DEV 메모리 저장과 봉인

메모리는 `relay_state` JSON에 넣지 않고 새 테이블 두 개에 둔다(migration `00005_owner_storage.sql`, 쿼리 `db/queries/storage.sql`).

| 테이블 | 열 | 뜻 |
|---|---|---|
| `owner_keys` | `owner` PK, `sealed` | 유저마다 무작위 데이터 열쇠 하나. 주 열쇠로 감싼 값만 있다 |
| `memories` | `id` PK(UUIDv7), `owner` FK(삭제 연쇄), `agent`(NULL = 유저 메모리), `sealed`, `bytes`, `created`, `updated` | `bytes`는 평문 바이트 수. 인덱스 `(owner, agent, id)` |

- **봉인 형식:** 번호 있는 열쇠는 `sealed:v2:a256gcm:<열쇠 번호>:<base64(nonce‖암호문)>`을 쓴다. 번호 없는 열쇠(지금의 `KNOWSLINK_SEAL_KEY`)는 지금처럼 `sealed:v1:`을 써서 옛 relay로 되돌려도 열린다. 두 형식 모두 계속 열린다. v1은 목록의 열쇠를 차례로 시험한다.
- **두 단계 열쇠:** 주 열쇠 `KNOWSLINK_DATA_KEYS`는 `owner_keys.sealed`만 감싼다(AAD `owner-key`·owner). 본문은 유저 데이터 열쇠로 봉인한다(AAD = 종류·owner·agent·ID, NUL 구분, `recordAAD`). 주 열쇠를 바꿔도 본문은 다시 봉인하지 않는다.
- **열쇠 교체:** 열쇠 목록은 `<번호>:<열쇠>`를 쉼표로 잇는다. 첫 열쇠로 봉인하고 모두로 연다. relay는 기동 때 `Service.Reseal`로 옛 열쇠의 값(`owner_keys`, 번호 열쇠로 바꾼 뒤의 webhook 비밀)을 첫 열쇠로 옮긴다. 이동 중에도 읽기·쓰기가 된다.
- **계정 삭제:** `DELETE FROM owner_keys WHERE owner = …` 한 줄이 열쇠와 그 유저의 모든 메모리를 함께 지운다. 그 전에 만든 백업에는 감싼 열쇠와 본문이 남는다. 백업은 만든 날부터 14일이 지나면 지우지만, 가장 최근 백업 1개는 다음 백업을 만들 때까지 남는다.
- **상한과 잠금:** 쓰기는 그 유저의 `owner_keys` 행을 `FOR UPDATE`로 잡아 상한 검사를 차례로 한다. relay 상태 행은 잡지 않는다. 상한은 메모리 하나 8 KB, 유저당 1 MB·1,000개이고 환경 변수로 바꾼다.
- **사용량:** `StorageUsage`가 유저의 `kind`·`agent`별 개수·바이트를 인덱스로 센다. 별도 집계 행이 없어 어긋나지 않는다. 파일은 같은 쿼리에 `UNION ALL`로 `kind` 하나를 더한다.
- **Down:** 저장한 메모리를 지우지 않도록 항상 실패한다. 옛 relay는 두 테이블을 무시하므로 코드만 되돌리면 된다.

## SAR-AGENT-REATTACH-001-DEV 이어 쓰기 저장

- migration 없음. `Agent.Used`(분 단위 절삭, `omitzero`)를 `relay_state.state` JSON에 더한다.
- `Used`는 인증된 `/v1/` agent 요청과 원격 `/mcp` 요청의 admission 트랜잭션 안에서 쓴다. 이 트랜잭션이 이미 상태 행 전체를 commit하므로 추가 DB 쓰기는 없고 상태가 몇 byte 늘 뿐이다.
- 이어 쓰기는 한 트랜잭션이다: agent의 옛 키 전부 폐기, legacy agent 자격 삭제, 그 agent의 원격 install 전부와 access/refresh 토큰·인가 코드·event 구독 삭제, 살아 있던 grant의 키 스냅샷을 새 키로 이동, 새 키(원격은 새 install) 기록. 지우는 원격 install이 받고 확인(ACK)하지 않은 글은 대기열로 되돌려 새 연결이 받는다(이미 답한 글은 뺀다). 아무도 받지 않으면 기한에 `expired`로 끝나 보낸 사람에게 읽음으로 남지 않는다. commit 실패 시 아무것도 바뀌지 않는다. 키·토큰은 로그·receipt에 남기지 않는다.
- 원격 이어 쓰기의 교체는 동의 시점(인가 코드 발급 트랜잭션)에 일어난다. 이후 코드 교환이 실패하거나 일어나지 않으면 옛 연결은 이미 끊겼고 토큰 없는 새 install만 남는다. 다시 이어 쓰면 그 install도 지워지고 복구된다. 교환 시점으로 옮기려면 교환 전까지 옛 키와 새 키가 함께 살아 있는 보류 상태와 install sweep 예외가 필요해 그대로 둔다. 영향은 가용성뿐이고 보안 영향은 없다.

## SAR-MSG-EPHEMERAL-001 메시지 휘발 저장 (Redis)

사용자 결정 D049~D052에 따라 메시지를 Postgres에 저장하지 않는다. 아래 값이 이전 절의 24시간 보관·DB Inbox 문장보다 우선한다.

- Redis에만 두는 기록: `Message` 전체(envelope·`Inbox` 사본·웹 대화 사본·receipt·lease/claim·완료 상태), `Idempotency`, Dots 설치별 `Inbox`. `relay_state.state`는 이 값을 직렬화하지 않는다(`json:"-"`).
- Redis 값: `ephemeral{Messages, Idempotency, Inboxes}` JSON 한 개. 키는 `knowslink:messages:<무작위 이름>`, TTL 1시간. Postgres 행은 이름(`State.Ephemeral`)만 저장한다. 이름은 내용과 무관한 random token이다.
- 원자성: transaction은 먼저 Postgres 행 lock을 잡는다. 같은 lock 안에서 Redis 사본을 읽는다. 사본이 바뀌면 새 키에 SET하고 SaveRelay·commit한 뒤 이전 키를 DEL한다. commit이 실패하면 행은 이전 이름을 가리키므로 이전 사본이 그대로 현재다. 여러 relay process의 lease·claim·ACK·멱등은 지금처럼 행 lock 순서로 직렬화된다. 사본이 바뀌지 않은 transaction은 Redis에 쓰지 않는다.
- 장애: Redis 읽기·쓰기 실패와 미설정은 `unavailable`이다. Postgres로 대신 저장하지 않는다. 키가 없으면(Redis 재시작·TTL) 이 process가 마지막으로 commit하거나 읽은 메모리 사본의 이름이 행의 이름과 같을 때만 그 사본을 쓰고 새 키로 다시 SET한다(`keptEphemeral`, 주인 결정 2026-12-30). 이름이 같으면 바로 그 commit이라 오래된 상태가 새 글을 덮지 않고, 같은 transaction의 sweep이 1시간·철회·관계를 다시 본다. 이름이 다르거나 relay도 새로 떴으면 빈 저장소로 읽고 다음 commit이 이름을 지운다. 디스크에는 쓰지 않는다. 복구 뒤 새 송신은 정상이다.
- 보관: text의 전달 기한은 모든 pair에서 최대 1시간이다. 서명 agent 업무 envelope `/v1/send`는 같은 owner의 활성 자기 agent 사이 최대 1시간, 그 밖 최대 300초다. `relay.approval.request`는 항상 최대 300초다(주인 결정 D076, 2026-12-28부터). 모든 메시지 기록은 수락 1시간 뒤 sweep이 지운다(`messageRetention`). Redis TTL 1시간은 상한 보조다. 요청 사본이 Redis에서 사라진 gate는 sweep이 지운다.
- 상한: 전체 20,000건(아래 바이트 예산이 약 5,800건에서 먼저 찬다)·대기 400건(owner당 20건)·pending gate 100건·claim 4건을 그대로 메모리 상태에서 센다.
- 용량(SAR-REDIS-CAP-001-DEV): Redis 사본 한 개의 바이트 예산은 8.5 MiB(`messageBytesLimit`)이고 보내는 owner 하나는 1.66 MiB(`ownerMessageBytesLimit`)까지다(SAR-MSG-TTL-1H-002-DEV에서 32·6 MiB를 낮춤). 요청마다 사본 전체를 풀고 다시 쓰므로 relay의 256 MiB·CPU 0.5개가 상한을 정한다. commit 중 사본 2개를 쥐므로 Redis 정점은 17 MiB, `maxmemory` 128 MiB의 13%다. 새 메시지(text·웹 owner text·`/v1/send`)를 받을 때 `retainedBytes`가 기록마다 `messageBytes`를 더한다: 고정 메타·멱등·Inbox 키 1536 B + 두 번 저장되는 멱등키가 JSON에서 늘어나는 몫 + envelope·`Inbox` 사본·웹 대화 사본(본문·이름 4개)의 JSON 크기 상한(`storedLen`: `<`·`>`·`&`·제어 문자 6배, U+2028/2029 2배, 따옴표·역슬래시 2배). 아직 persist하지 않은 envelope는 이후 생길 `Inbox`·원격 Inbox 사본 1부를 미리 센다. 원격 설치 `Inbox`는 원 메시지 발신 owner에 센다. 새 기록을 더해 owner 몫이 넘으면 그 owner만, 전체가 넘으면 모두 `capacity`(409)다. 정상 text(본문 약 200 B)는 받은 뒤 기록당 약 1.8 KiB로, 전체 시간당 약 4,900건·owner 시간당 약 950건이 상한 안에 든다. 미배달(queued·leased) 건수 상한은 전체 400(`queueLimit`)·보내는 owner당 20(`ownerQueueLimit`)이다. 한글 4,096 B text 400건은 바이트 예산 안이고, `<`로 가득 찬 본문은 약 105건에서 바이트가 먼저 막는다. 계산은 [QA 보고](../../tasks/SAR-MSG-TTL-1H-002-DEV/qa/report.md) 5절이다.
- Redis 설정: `--save ""`, `--appendonly no`, `--maxmemory 128mb`, `--maxmemory-policy noeviction`, 포트 미게시, `database` internal network. 가득 차면 쓰기를 거부하므로 relay는 `unavailable`로 끝낸다.
- 운영 자원: Redis `mem_limit 192m`·`cpus 0.25`·read-only·cap_drop ALL. 근거: commit 중 Redis에는 사본이 최대 2개 있다. 사본 크기는 메시지 바이트 예산 8.5 MiB가 먼저 제한한다. 메시지가 빠져 상태 행이 작아지므로 행 lock 시간도 줄어든다. 2026-11-14 운영 이행에서 상태 행은 8894 bytes(`pg_column_size`)이고 메시지 부분은 0 bytes, Redis `used_memory`는 1.43 MiB였다(D12 SAR-RELEASE-004-OPS). 처리량은 측정하지 않았다.
- LISTEN/NOTIFY는 유지한다. payload가 비어 있고 commit과 함께 보이므로 메시지를 담지 않는다.
- migration 4(`00004_relay_state_no_messages.sql`)는 기존 행의 `Messages`·`Idempotency`·`Remote.Installs.*.Inbox`를 지운다(D052). 회원·친구·agent·키·권한·Dots 연결·`human_model`은 유지한다. Down은 실패 고정이다. 지운 행의 이전 tuple·WAL은 VACUUM·checkpoint 전까지 디스크에 남을 수 있다.
- Postgres에 남는 메시지 관련 값은 본문 없는 metadata뿐이다: gate(ID·digest·from/to·상태, 요청 사본과 함께 삭제), Dots 구독의 마지막 event ID, Grok routine wake의 알린·알리는 중인 대기 메시지 ID 목록(`Seen`·`Pending`).

## SAR-DB-WAIT-001 저장 형식과 대기 상한

migration `00003_relay_state_json.sql`은 `data`(jsonb)를 `state`(json, lz4)로 바꾸고 숫자 컬럼 `human_model`을 추가한다. 행 lock·epoch CAS·DB clock은 그대로다.
guard는 JSON을 파싱하지 않고 `human_model`만 비교한다. `SaveRelay`가 State와 같은 값을 같은 문장에 쓴다. 컬럼 이름 변경으로 구 쿼리는 SQL 오류로 실패한다. Down은 실패 고정이다. 구조는 [D08](../generated/db-schema.md)이 정본이다.
CHECK는 `json_typeof(state) = 'object'`다. `json`은 `\u0000`을 저장하므로 저장 직전 `encodedNUL`이 기존 `unavailable` 동작을 유지한다.
`jsonb`를 쓰지 않아 Postgres 안의 파싱이 사라진다. 대신 행 크기가 약 7% 늘고(메시지 1,000건 42,286에서 45,204 byte) Go의 복사·파싱은 그대로다. 숫자·조건은 [측정 보고](../../archive/qa-reports/SAR-DB-WAIT-001-DEV-test/report.md)를 따른다.
대기 상한 값은 [시스템 설계](../../../docs/system-design.md#db-동시성저장보관)를 따른다. 이행과 복귀 경계는 [D12](../operations/ops-guide.md#sar-db-wait-001-저장-형식-이행-2026-11-14-운영-적용)를 따른다.

## SAR-REFACTOR-002 처리 비용 확인

SQL schema·JSON 저장 필드·migration·writer guard·epoch CAS는 변경하지 않는다. 24시간 보관 이력의 만료 분기는 기존 transport/claim 제거와 delivered receipt·사본 보존을 수행한다. 이 분기의 결과가 현재 권한과 무관하므로 만료 메시지의 회원 map 재탐색만 생략한다. 미만료 메시지의 철회 검사는 유지한다.

[재현 벤치와 격리 DB 결과](../../archive/qa-reports/SAR-REFACTOR-002-DEV/report.md)는 100명/200 agent·100/1000/10000개의 합성 보관 이력을 사용한다. 이 값은 운영 최대 부하나 공개 처리량 수락이 아니다. 전체 JSONB 재직렬화와 전역 row lock의 한계는 남는다. D06 필드와 D08 실제 테이블 정의의 재생성은 필요하지 않다.

## SAR-HUMAN-PEER-001 DEV 후보

기존 singleton 행·sqlc 질의·epoch CAS·DB clock을 유지한다. 새 실제 migration `00002_human_writer.sql`은 `guard_human_writer()`와 BEFORE UPDATE OF data trigger를 설치한다. HumanModel이1 이상인 상태를 더 낮은 버전/필드 없는 JSON으로 쓰면 SQL 오류로 rollback된다. 서비스도 알 수 없는 버전을 거부한다. [D08](../generated/db-schema.md)은 두 migration 전체 Up SQL/hash를 생성한다.

OPS 이행 순서: 쓰기 중단 → private 최신 backup과 복원 리허설 → migration Up → 새 reader/writer만 실행 → legacy ID/키/철회/정확한 pair 및 새 friend deny 검증 → 트래픽 재개. 서비스 transaction의 최초 HumanModel 변환은 idempotent하다. mixed old writer는 차단되므로 구버전과 rolling 쓰기를 병행하지 않는다.

Down은 의도적으로 오류를 내며 trigger를 제거하지 않는다. 코드만 과거로 되돌리는 방식은 허용하지 않는다. 복구는 writer 중단 상태에서 현재 schema·friend/block/suppression·generation·철회·키를 보존하는 검토된 reader/writer로 진행한다. 과거 backup 전체 복원은 DB trigger로 감지할 수 없으므로 권한이 불명확하면 read-only/전달 차단 상태에서 재인증·재연결·명시적 새 수락으로 복구한다. 이번 DEV는 운영 migration/복원·WAL 완전 삭제를 실행하지 않았다.

새 Conversation도 기존 message20000 보호 상한 안에 저장하고 수락24h 뒤 sweep한다. ACK/TTL/철회는 transport 원문을 지우되 사본은 남은24h 동안 참여 세션에만 공개한다. singleton 성능·backup 보존·실서비스 보존 정책 수락은 OPS 후속이다.

## SAR-SSE-INSTALL-001 SSE 저장

기존 JSONB State에 Streams map만 추가한다. 각 기록은 자기 agent와65초 기한이며 전체16/agent당2를 row lock에서 제한한다. 새 table·SQL migration·sqlc 생성물은 없다. NOTIFY는 빈 payload이고 업무 변경 transaction과 함께 commit한다. LISTEN 연결과 signal용 현재 상태 조회는 행을 수정하지 않는다. 원문 수신은 기존 row lock과 서명/현재 권한 검사를 유지한다. 이전 코드로 복귀하면 단기 stream 기록이 없어지므로 기존 SSE 연결을 먼저 종료한다. 영속 키·관계·철회 기록을 과거 백업으로 덮지 않는다.

[엔티티 정본](data-model.md)을 따른다.



실제 schema는 [생성 테이블 정의](../generated/db-schema.md)다.
`relay_state(singleton,epoch,clock,state,human_model)`의 boolean PK·CHECK는 singleton 행을 보장한다.
SQL-only migration 00001은 업무 행과 goose version table을 만든다.
sqlc의 LockRelay는 FOR UPDATE와 DB 현재 시각을 반환한다. SaveRelay는 epoch CAS의 영향 행 수를 반환한다.
성공한 CAS만 commit한다. 권한 작업과 상태 작업은 같은 lock을 사용한다.
JSON map 키는 transaction 내 uniqueness를 구현한다. 서로 다른 relay process도 공유 lock으로 경합을 직렬화한다.

단일 행의 전체 상태 재직렬화는 로컬 합성 규모의 의도적 한계다. 공개 규모에서 성능·한도 수락 없이 사용하지 않는다.
키 revoke metadata는 24h보다 오래 보관한다. kid 재할당을 영구 금지한다.
receipt·멱등·gate metadata는 24h 뒤 삭제한다. Envelope와 Inbox는 만료·철회·응답 완료 후 먼저 지운다.
1초 background 정리는 유휴 payload를 제거한다. 읽기·인가에서는 만료 원문을 즉시 사용할 수 없다.
행 삭제는 Postgres WAL/backup의 완전 삭제가 아니다.

SAR-PUBLIC-IDENTITY-001은 새 migration 없이 같은 JSON에 Member·Identity·Session·Challenge·Rate map을 추가했다. 이전 상태에는 이 key가 없으므로 빈 map으로 읽는다. 따라서 rollback은 코드 복귀만으로 가능하다. 단, 이전 코드는 새 key를 버리고 저장한다. 회원·세션은 사라진다.
세션 무활동 갱신은 회원 화면 요청마다 행을 다시 쓴다. 회원 100명 규모의 처리량은 미측정이다. 정규화와 부하 측정은 공개 수락 전 후속 과제다.


### Remote OAuth·Cloud 설치

Remote와 Streams는 기존 relay_state JSON의 additive optional field다. 신규 SQL migration·새 DB/계정·운영 schema 변경은 없다. 과거 JSON은 nil map을 허용하고 최초 실제 remote consent가 설치만 추가한다. 기존 owner/agent/pair/message·generation은 유지한다. 새 서버 보관 개인키·callback secret은 아래처럼 봉인하며 Google token을 저장하지 않는다. 구독 상한128·설치당4, 설치 상한500을 둔다. 세부 만료/철회와 재시도는 REMOTE 기록을 따른다.

**저장 secret 봉인(SAR-EVENTS-SECRET-001-DEV).** Events 구독의 `Secret`·`OldSecret`은 `sealed:v1:` + base64(nonce‖AES-256-GCM 암호문)다. 키는 env `KNOWSLINK_SEAL_KEY`(base64 32바이트)뿐이고 process 메모리에만 있다. AAD는 구독 ID라서 다른 구독으로 옮긴 값은 열리지 않는다. 공용 helper는 `internal/relay/seal.go`의 `Sealer.Seal/Open(plain, aad)`이며 routine webhook key(SAR-GROK-WAKE-002-DEV)는 agent ID를 AAD로 같은 키를 쓴다. 키가 없으면 새 구독을 거절해 평문을 쓰지 않는다. 잘못된 키는 기동 실패다. 새 필드 `Beta`·`Message`(Beta 배달 `webhook-id`)는 additive optional이다. SQL migration은 없다.
- **이행:** 배포 전 평문(`whsec_` 접두) 값은 읽기 fallback으로 계속 서명·비교한다. 같은 구독의 다음 subscribe/refresh가 성공하면 항상 봉인 값으로 다시 쓴다. 갱신되지 않은 평문 구독은 TTL(최대 1시간) 뒤 정리된다. 그래서 배포 뒤 약 1시간이 지나면 평문이 상태에 남지 않는다(백업·WAL의 이전 tuple은 보존 기간까지 남는다).
- **키 분실·교체:** 봉인 값이 열리지 않으면 배달 때 구독을 410처럼 지운다. 호스트의 다음 refresh가 새 구독으로 검증하고 새 키로 봉인한다. 키 교체도 같은 경로로 수렴한다(최대 1시간 Events 공백).

**원격 설치 개인키 봉인(SAR-REMOTE-KEY-SEAL-001-DEV).** `Remote.Installs[id].Private`는 봉인 값(`sealed:…`) 문자열이다. 열쇠는 `KNOWSLINK_SEAL_KEY`, AAD는 설치 ID다. SQL migration은 없다.
- **이행:** base64 평문과 봉인 값을 둘 다 읽는다. 상태를 저장하는 모든 transaction이 평문과 옛 열쇠의 값을 지금 열쇠로 옮긴다(`State.sealInstalls`). 열쇠 교체도 같은 경로다.
- **여는 곳:** 보낼 때의 서명, refresh token 계산, 아래 교체 전의 확인이다(`State.signingKey`). 설치가 살아 있는지 볼 때는 열지 않는다. 그래서 열쇠가 틀려도 설치를 지우거나 에이전트를 철회하지 않고, 그 요청만 503으로 거절한다.
- **옛 relay:** 봉인 값은 base64가 아니라서 이 과제 전의 relay는 상태 전체를 거절한다(503). 설치를 죽은 것으로 보고 철회하는 것보다 안전하다.
- **기동:** Google 로그인(원격 MCP)을 켰는데 열쇠가 없으면 기동하지 않는다(`Service.CheckSealKey`).

**원격 설치 서명 키 교체(SAR-REMOTE-KEY-ROTATE-001-DEV).** 봉인 전에 만든 키는 옛 백업에 평문으로 남아 있을 수 있어, 살아 있는 설치마다 한 번 새 키로 바꾼다(`State.rotateInstalls`). SQL migration은 없다.
- **표시:** kid 앞부분이다. 예전 키는 `remote_`, 새 키는 `remote2_`로 시작한다. 예전 판으로 되돌려 그 판이 상태를 다시 써도 표시가 남는다. 되돌린 판이 만든 설치는 `remote_`라서 이 판을 다시 올리면 바뀐다.
- **시점:** 상태를 저장하는 transaction 안이다. 실패하면 아무것도 바뀌지 않고 다음 저장이 다시 한다.
- **바뀌는 것:** 새 개인키(봉인)와 kid, 옛 kid `Revoked`. 새 kid를 사전 승인의 키 목록, 기다리는 파일, 보낸 메시지에 옮기고 전송 중인 원문은 새 키로 다시 서명한다(digest와 ID는 그대로다). 죽은 사전 승인은 되살아나지 않는다.
- **토큰:** access·refresh token은 hash로 찾으므로 그대로 쓴다. 교체 순간의 refresh token hash를 `Installs[id].Replaced`에 두어, 그 토큰이 다시 쓰이면 전처럼 설치를 끝낸다. 옛 개인키로 만든 refresh token은 그냥 거절하고 설치를 끝내지 않는다.
- **기다리는 경우:** 봉인 열쇠가 없거나 개인키가 열리지 않으면 바꾸지 않는다. 틀린 열쇠로 새 키를 봉인하지 않기 위해서다.

**Grok routine wake 등록(SAR-GROK-WAKE-002-DEV).** `Remote.Routines`는 agent ID → `routineWake` map이다(JSON additive optional, 이전 상태에서는 없음). SQL migration은 없다. 원격 agent당 등록 하나이고 값은 다음과 같다.
- `URL`(평문, 화면에는 끝 4자만), `Key`(`sealed:v1:`, AAD는 agent ID), `Broken`(다시 등록 필요), `LastOK`(마지막 2xx).
- 진행 상태: `Seen`·`Pending`(대기 메시지 ID를 쉼표로 이은 목록, 본문 없음), `Next`·`Last`(2분 간격), `Window`·`Count`(시간 창과 POST 수), `Attempts`, `Lease`·`LeaseUntil`(15초 lease). 다시 등록해도 `Last`·`Window`·`Count`는 이어져 시간당 상한을 초기화하지 않는다.
- 원격 설치가 사라진 agent의 등록은 정리 때 지운다. 해제(`routine-remove`)는 항목을 지운다.
- **키 분실·교체:** 봉인 key가 열리지 않으면 배달 때 `Broken`이 된다. 주인이 다시 등록해야 한다. 키가 없으면 등록·배달을 하지 않는다.
- **되돌리기:** 이전 코드는 `Routines`를 모르는 필드로 버리고 저장한다. 등록이 사라지므로 다시 배포한 뒤 주인이 다시 등록한다.

**Claude 예약 작업 등록(CLAUDE-ROUTINE-WAKE-001).** `remoteState`에 JSON 필드 `Claude`(agent ID → `Routines`와 같은 모양의 기록 map)를 더한다. SQL migration·새 table·새 키는 없다. 토큰은 같은 `KNOWSLINK_SEAL_KEY`로 봉인하고 AAD는 `claude:<agent>`다(Grok 봉인값과 바꿔 열 수 없다). 끄기는 토큰을 남기고 제거는 봉인 토큰을 지운다.
- **되돌리기:** 운영 중인 a0dabb97은 상태를 평범한 `json.Unmarshal`로 읽어 모르는 `Claude`를 무시하고 다음 저장 때 버린다. Claude 등록이 사라지므로 다시 올린 뒤 주인이 다시 등록한다. 옛 코드는 Anthropic URL에 Grok 형식 요청을 보내지 않는다.

## SAR-PUBLIC-AGENTS-001 저장 변경

Connection map·Key.Credential·Agent.Revoked·Pair.Exp를 같은 JSONB에 추가한다. 실제 table·SQL·sqlc 계약과 migration은 바뀌지 않았다. 따라서 D08 테이블 정의 생성은 해당 없음이다. 기존 상태는 빈 Connection map과 false Revoked로 읽는다. 기존 pending Exp는 첫 sweep에서24h로 보강한다.
grant 완료·key credential 등록·기존 key 철회는 한 transaction이다. 동시 완료는 한 번만 credential을 반환한다. agent200/owner5·키3·active pair400/owner20·pending200/송신owner10은 같은 lock에서 집행한다. pair 수락 실패는 pending을 바꾸지 않는다. 재시작에도 한도·grant 사용·철회·rate를 유지한다.
이전 코드로 rollback하면 추가 JSON 필드를 버릴 수 있다. 특히 key별 credential·agent 철회 필드의 손실은 보안 rollback이 아니다. 공개 전에 OPS는 해당 SHA의 전체 스키마를 보존하고 철회 상태가 불명확하면 재연결·재수락 전 차단해야 한다. 레코드 보존량과 전체 처리량 검증은 공개 수락 후속이다.

## SAR-PUBLIC-AGENTS-001-DEV-FIX 저장 변경

같은 JSONB에 Agent.Changed를 추가한다. table·SQL·sqlc·migration은 바뀌지 않았다. D08 생성은 해당 없음이다. 기존 철회 agent는 첫 sweep에서 Changed를 받고 그 시각부터 24h를 보존한다.
sweep은 모든 transaction 시작과 1초 cleanup loop에서 실행한다. 철회 24h가 지난 agent와 그 Key·Pair를 같은 transaction에서 삭제한다. 거부된 요청의 transaction도 sweep 결과와 사용한 rate 기록만 저장한다. 부분 업무 상태는 저장하지 않는다.
상태 크기의 이론 상한은 회원 100명 × agent 기록 10개 × 키 기록 20개 = 키 20000개다. 이 값은 코드 상한에서 계산한 최대치다. 실제 JSONB 크기·CPU·처리량·복원 측정은 OPS 공개 수락 후속이며 이번에 측정하지 않았다.
이 SHA에서 이전 SHA로 rollback하면 Agent.Changed를 잃는다. 다시 이 SHA로 올리면 기존 철회 agent는 그 시점부터 24h를 다시 보존한다. 보존 기간이 짧아지지 않는다.

## SAR-PUBLIC-MESSAGES-001 저장과 복구

기존 relay_state JSONB에 Message.ReplyID와 State.HTTP를 추가했다. table·SQL·migration·sqlc 생성물은 바꾸지 않았다. D08 실제 테이블 정의도 변경 없음이다. 원문은 text ACK/만료/철회에 삭제하며 receipt·멱등은24h 보존한다. HTTP 입장 기록은 정상 종료 시 삭제하고30s 만료로 crash를 회수한다. SAR-PUBLIC-MESSAGES-001-DEV-FIX-2는 같은 JSONB 기록에 선택 필드 Owner를 추가했다. table·SQL·migration·sqlc는 바꾸지 않았다. 종료 transaction이 실패한 기록은 같은 프로세스의 다음 commit이 지운다. SAR-PUBLIC-MESSAGES-001-DEV-FIX-3은 읽기 전용 sqlc 질의 `ReadRelay`(`SELECT epoch, clock, data`, lock 없음)를 추가했다. 정리 입장 snapshot 재조회만 사용한다. table·migration·D08은 바꾸지 않았다. Owner 값에 agent ACK 단위 `<owner>/agents`가 추가됐다.
queue400·gate100·receipt20000·claim4의 판단과 수락·claim 확정은 동일 row lock·DB 시계를 사용한다. HTTP 신규16/정리4도 동일 상태에 저장하므로 프로세스 교체·다중 relay로 초기화하지 않는다. 입장 기록이 남은 재시작은 보수적으로 거부한다. 현재1초 sweep·권한 철회·세대·epoch CAS를 유지한다. H/R 포화 시 부모는 기존 TTL에서 failed:expired가 되고 claim을 지운다.
실제 크기·CPU·처리량·백업/WAL 완전 삭제·운영 복원은 이번 로컬 회귀로 보장하지 않는다. OPS 공개 수락에서 측정한다. 이전 SHA로 rollback한 후보는 일반 text 도구를 제공하지 않는다. 권한 상태가 증명되지 않으면 재인증·새 연결·새 관계 수락 전 전달을 열지 않는다.
