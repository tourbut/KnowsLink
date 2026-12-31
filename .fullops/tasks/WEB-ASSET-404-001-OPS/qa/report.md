---
title: WEB-ASSET-404-001-OPS 검증 보고
status: review
updated: 2026-12-31
owner: ops
tasks: [WEB-ASSET-404-001-OPS]
summary: 빌드된 웹 파일 이름이 모두 공개 통로 규칙에 맞아 운영 웹이 열린다
---

# WEB-ASSET-404-001-OPS 검증 보고

## 고침 커밋

- 전체 SHA: `5adeae53d0d6a1280a88fd889120b776c7c37898` (가지 `hotfix/web-asset-names`, 부모 `e807679f20244e3a48a118d7b324e1bc5e650c2d`)
- 바꾼 파일 셋만: `web/vite.config.js`, `scripts/check_public_ingress.py`, `Makefile`. 공개 규칙·CSP·해시 길이·기존 시험 기대 값은 그대로다.
- `fullops/ops`에는 cherry-pick이 아니라 merge(`d3025c98`)로 합쳤다. 5adeae53은 fullops/ops의 조상이다.

## 무엇을 고쳤나

- vite(rolldown) 출력 이름: entry·chunk·asset 모두 `assets/<이름>-[hash]<확장자>`로 두고, `<이름>`에서 `[A-Za-z0-9_-]` 밖 글자를 `_`로 바꾼다. `container.stylex` → `container_stylex`. 해시는 기본 8자 그대로다.
- `scripts/check_public_ingress.py --dist web/dist`: 규칙은 public-ingress.yml에서 읽은 relay 규칙을 그대로 쓴다. ① `index.html`이 없거나 자원이 0개면 실패, ② `index.html` 밖 모든 빌드 파일이 규칙에 맞지 않으면 실패(규칙에 없는 확장자 포함), ③ `index.html`의 `src/href`와 js 조각 안의 `./x.js`·`assets/x.css` 이름이 실제 파일에 없으면 실패.
- `make test-web`: `npm run build`(Dockerfile과 같은 명령) 뒤 시험과 `--dist` 검사를 돈다. CI `test.yml`은 `npm ci --prefix web` 뒤 `make test`이므로 CI에서도 실제 빌드로 돈다. 인자 없는 기존 호출(lint-config)은 그대로다.

## 검사 실패와 통과 기록

| 대상 | 결과 |
|---|---|
| 고치기 전 설정 빌드 (e807679f) | 실패: `AssertionError: built files the public ingress answers 404 for: ['assets/container.stylex-nn97-ILe.js']` |
| 고친 뒤 빌드 (5adeae53) | 통과: `Web build: 36 files, all served by the public ingress; 36 loaded names all present` |
| 빌드 없음 (`--dist web/nonexistent`) | 실패: `no web build at web\nonexistent: run npm run build in web/ first` |
| 규칙 밖 확장자 (`assets/font-ABCDEFGH.woff2`를 임시로 둠) | 실패: `built files the public ingress answers 404 for: ['assets/font-ABCDEFGH.woff2']` |
| 합친 뒤 fullops/ops(main 변경 포함) 빌드 | 통과: `Web build: 44 files, all served by the public ingress; 44 loaded names all present` |

## lint와 test (hotfix 가지)

- `python3 scripts/make.py lint`: 통과(rc 0).
- `python3 scripts/make.py test`: 통과(rc 0). test-web 안에서 빌드 후 `Web build: 36 files … 36 loaded names all present`. orca-plugin은 orca CLI가 없으면 건너뛰는 기존 동작.

## Docker 이미지 (운영 Dockerfile)

- `git archive <SHA> | docker build -`로 고침판(5adeae53)과 고치기 전(e807679f) 이미지를 만들고, relay 실행 파일에 묻힌 `assets/…` 이름을 뽑았다.
- 고침판 이미지 36개 이름은 로컬 빌드 `web/dist/assets` 36개와 똑같다(diff 없음). 점이 더 있는 이름 0개.
- 고치기 전 이미지에만 `assets/container.stylex-nn97-ILe.js`가 있다. 조각 이름이 바뀌면 그것을 부르는 js의 해시도 바뀐다(css 해시는 그대로).

| 고치기 전 (e807679f 이미지) | 고친 뒤 (5adeae53 이미지) |
|---|---|
| `assets/agents-BBvW_emF.css` | `assets/agents-BBvW_emF.css` |
| `assets/agents-QYUQIePW.js` | `assets/agents-BGKcc0PI.js` |
| `assets/BottomSheet-BM4_GlgH.js` | `assets/BottomSheet-Chpeeh2f.js` |
| `assets/Card-BDBm41tb.js` | `assets/Card-C9STCJnW.js` |
| `assets/connect-Bj5bn5LY.css` | `assets/connect-Bj5bn5LY.css` |
| `assets/connect-CaeJbBfX.js` | `assets/connect-WQmlmFOu.js` |
| `assets/container.stylex-nn97-ILe.js` | `assets/container_stylex-Du7wJsg8.js` |
| `assets/defineSyntaxTheme-KOL69NPW.js` | `assets/defineSyntaxTheme-CpQ4wnUa.js` |
| `assets/dict-B6OvccJd.js` | `assets/dict-B6OvccJd.js` |
| `assets/EmptyState-C2ilAsfX.js` | `assets/EmptyState-B2nMk2bh.js` |
| `assets/index-D5lJM7UE.css` | `assets/index-D5lJM7UE.css` |
| `assets/index-DJgaFi6s.js` | `assets/index-N9vrd9Uk.js` |
| `assets/Item-BEUOMwFK.js` | `assets/Item-Dusitx44.js` |
| `assets/LayoutContainerContext-Dd2iEag6.js` | `assets/LayoutContainerContext-BZZMR83A.js` |
| `assets/ListItem-CuwgmwRJ.js` | `assets/ListItem-BncGafYS.js` |
| `assets/mcp-guide-CSCKjyAE.js` | `assets/mcp-guide-CnBxIg7o.js` |
| `assets/memory-CK4gwHux.css` | `assets/memory-CK4gwHux.css` |
| `assets/memory-D_LrxQgx.js` | `assets/memory-NEz4IntZ.js` |
| `assets/mode-select-BhrmfGJT.js` | `assets/mode-select-BLhnYgv1.js` |
| `assets/mount-CXDh72hV.js` | `assets/mount-B8GECj17.js` |
| `assets/ProgressBarMarkTooltip-BW_knLWq.js` | `assets/ProgressBarMarkTooltip-Bg516ls9.js` |
| `assets/RadioListItem-xBGgNqTg.js` | `assets/RadioListItem-DkXtRYV2.js` |
| `assets/reducedMotion-DRFpuz6w.js` | `assets/reducedMotion-DBYjYYy6.js` |
| `assets/resolveSnapPoint-D_y5kmCX.js` | `assets/resolveSnapPoint-D-yradqO.js` |
| `assets/rolldown-runtime-Dl_DZoUm.js` | `assets/rolldown-runtime-Dl_DZoUm.js` |
| `assets/Selector-DXNHuNsg.js` | `assets/Selector-C4YxaeFF.js` |
| `assets/start-1oooEpAr.js` | `assets/start-DkpMPaAl.js` |
| `assets/start-BbWSe8TO.css` | `assets/start-BbWSe8TO.css` |
| `assets/SwipeActionsLayer-VQWMUYIw.js` | `assets/SwipeActionsLayer-D8NUKiOn.js` |
| `assets/talk-CW0IGfz_.js` | `assets/talk-BFmiENH3.js` |
| `assets/talk-DKrmc08f.css` | `assets/talk-DKrmc08f.css` |
| `assets/TextInput-B3pHwRlt.js` | `assets/TextInput-CTpNyC4T.js` |
| `assets/themeAdaptations-D_j2iLwN.js` | `assets/themeAdaptations-BgQSzYcA.js` |
| `assets/Tooltip-CyCAflE2.js` | `assets/Tooltip-CW1Uvofn.js` |
| `assets/useBusyAnnouncement-Bisgl-PQ.js` | `assets/useBusyAnnouncement-Dbr7aM6d.js` |
| `assets/useMobileKeyboard-CY86VX5e.js` | `assets/useMobileKeyboard-hmqS2xqz.js` |

## 브라우저 확인 (공개 규칙 문지기 + 새 프로필 Chrome)

- postgres·redis·migrate 뒤 relay 두 개를 `KNOWSLINK_WEB_UI=1`로 띄우고(고침판 127.0.0.1:18471, 고치기 전 :18472), 앞에 public-ingress.yml의 relay 규칙을 그대로 읽어 맞지 않으면 404를 주는 문지기를 두었다(:18481, :18482).
- 문지기는 운영 증상을 재현한다: 고치기 전 `/assets/container.stylex-nn97-ILe.js`는 relay 직접 200, 문지기 거쳐 404.
- Chrome 헤드리스(`--headless=new`, 매번 새 `--user-data-dir`, ko-KR)로 연 결과:

| 판 | 첫 화면 | 문지기 404 |
|---|---|---|
| 고침판 `/` | 랜딩 "내 AI 에이전트를 친구의 에이전트와 연결하세요"와 작동 방식 도식이 그려짐 | 0 (자원 요청 85회, 25개 이름 모두 200) |
| 고침판 `/home` | 로그인 전이라 랜딩으로 감(`/web/api/home` 401, 기대 동작) | 0 |
| 고침판 `/privacy` | "개인정보처리방침" | 0 |
| 고치기 전 `/` | "화면을 열지 못했습니다." | `container.stylex-nn97-ILe.js` 13회 |

- 판정 근거 캡처(고침판 첫 화면): [shot-fix.png](shot-fix.png)
- 고침판 콘솔: 오류 없음. CSP `style-src 'self'`가 `TextInput-*.js`의 인라인 style 적용을 막았다는 보고 1줄이 있다. 파일 이름과 무관한 Astryx 동작이며 화면은 그려졌다. 운영에서도 나는지는 운영이 지금 열리지 않아 비교하지 못했다.
- `/auth/start`를 GET으로 열면 relay가 405(`method_not_allowed`)라 오류 화면이 뜬다. POST 전용 경로라 기대 동작이며 파일 404는 없다.

## 치운 것

- 컨테이너 `kl-asset404-relay-fix`, `kl-asset404-relay-before`, `kl-asset404-pg`, `kl-asset404-redis`, 네트워크 `kl-asset404-net`, 이미지 `kl-asset404-relay:fix`·`:before`, postgres 익명 볼륨 1개를 이름으로 지웠다. prune은 쓰지 않았다. `mabu-` 자원은 건드리지 않았다.
- 로그·문지기 스크립트·캡처는 `D:/workspace/KnowsLink/.devtools/web-asset-404/`에 있다. 그 안의 Chrome 임시 프로필(`profile-*`)은 shell guard가 삭제를 막아 남겨 두었다.

## 확인하지 못한 것

- 운영(link.knowslog.com) 접속과 배포, 실제 Cloudflare 터널 통과는 승인 범위 밖이라 하지 않았다. 배포 뒤 바깥에서 `container_stylex-*.js` 200과 첫 화면 확인은 lead가 한다.
- 로그인 뒤 화면(친구·대화·메모리 등 지연 조각)은 계정이 없어 브라우저로 열지 않았다. 대신 `--dist` 검사가 모든 빌드 파일과 불러오는 이름을 대조한다.
- 리눅스 CI 실제 실행은 push 뒤라 보지 못했다(로컬 Windows `make test`로 같은 target 통과).
