# SAR-FILES-001-DEV 리뷰 보고

- base: 96134ae34e5620565e6bd495e0eef03f69f9635e
- head: fb291e8f7bc3d6b5ec756d468b7f8abbd32c95d2
- snapshot: C:/Users/shin/orca/workspaces/KnowsLink/.fullops-review-94cdbb47

## 리뷰 초점(lead, D135 쿠어 지시)

- 주소 토큰: 올리기·받기 주소의 서명·기한·1회 사용·크기 고정, 위조·재사용·교체·HEAD, 공개 ingress 두 줄이 그 경로만 여는지.
- 권한: 연결·grant·차단·철회, 보낸 사람·받는 사람만, 같은 owner 다른 에이전트·다른 owner, list·receive·ack의 소유 확인.
- 봉인: `sealed:v2`·유저별 데이터 열쇠·AAD, 디스크에 평문 없음, 만료·ack·철회 뒤 삭제.
- 디스크 경로: 저장 파일 이름이 사용자 이름에서 오지 않는지, 경로 탈출, 로컬 adapter가 연결 폴더 `files/` 밖에 쓰지 않는지, 자동 열기 없음.
- 자원 상한: 크기 두 개, 유저당 20·전체 100, 동시 전송, Rust 본문 상한 예외(`knowslink_file_send`만), 디스크 고갈.

## 요약

결론은 accept다. high 0건, medium 3건, low 3건이다. 파일 내용이 새거나, 남의 파일에 닿거나, 폴더 밖에 쓰는 경로는 찾지 못했다. medium 세 건은 모두 자원 독점(가용성) 문제다.

초점별 결과:

| 초점 | 결과 |
|---|---|
| 주소 토큰 | 이상 없음. AES-GCM 봉인·별도 AAD, 10분 기한, 해시 하나만 유효(새 주소를 받으면 앞의 것은 끝남), 트랜잭션 안에서 1회 소비, PUT 크기 일치, HEAD 404. ingress는 `/v1/files/(네 동작)`과 `/files/<64–512자>`만 더 연다 |
| 권한 | 이상 없음. 메시지와 같은 `authority`·`current` 검사. 매 트랜잭션의 sweep이 동작보다 먼저 돌아 차단·철회된 파일은 바로 사라진다. list·receive·ack는 받는 에이전트만 |
| 봉인 | 이상 없음. 유저 데이터 열쇠, 조각 번호·크기가 든 AAD, 자르기·순서 바꾸기는 크기 검사로 거절. 평문은 디스크에 쓰지 않는다 |
| 디스크 경로 | 이상 없음. 서버 경로는 UUID만. adapter는 `files/<id>-<안전한 이름>`에만 쓰고 열지 않는다 |
| 자원 상한 | 크기·개수·디스크 상한은 맞다. 전송 칸과 입장 제한에 medium 3건 |

## 발견 사항

전체 설명과 수정안은 `result.json`에 있다.

| 심각도 | 위치 | 내용 |
|---|---|---|
| medium | `internal/relay/files.go:368` | 전송 잠금이 늘 보낸 유저 기준이라, 느린 받는 사람이 보낸 유저의 모든 전송을 막는다 |
| medium | `internal/relay/files.go:385` | 이미 쓴 주소로도 relay 행 잠금 트랜잭션을 횟수 제한 없이 부를 수 있다 |
| medium | `mcp/src/shell.rs:248` | 토큰 확인 전에 큰 본문 8칸을 잡아, 익명 요청이 작은 파일 인자 보내기를 막는다 |
| low | `internal/relay/files.go:126` | 올리지 않은 예약도 12분간 개수 상한을 쓴다 |
| low | `ops-guide.md` 파일 절 | 파일을 끄거나 롤백하면 봉인 파일이 볼륨에 남는다 |
| low | `internal/relay/owner_storage.go:120` | 사용량 조회가 relay 행 잠금을 잡는다 |

## 병합할 때

- origin/main(3c78d1d1)과 `deploy/knowslink/tunnel/public-ingress.yml` 한 줄이 충돌한다. 메모리 화면 경로(main)와 파일 경로(이 과제)를 둘 다 남기고 `scripts/check_public_ingress.py`를 돌린다.
- main의 메모리 화면은 kind `memory`만 세므로 새 kind `file`이 섞여도 값이 틀리지 않는다.

## 확인 방법

- 변경 파일 44개를 읽었다. 제외 2개는 하네스 기록이다.
- 실행: `go vet`, `go test -run 'File|OwnerStorage|Seal'`(relay·cmd/relay) 통과, `check_public_ingress.py` 통과, `git merge-tree`로 충돌 확인.
- 하지 않음: Docker 통합 시험, Rust·adapter 시험, medium 세 건의 실제 재현. 앞의 시험은 구현 보고와 lint 기록을 근거로 본다.

## 결론

accept (high 0, medium 3, low 3). 병합을 막지 않는다. medium 3건은 운영 배포 전에 고치기를 권한다.
