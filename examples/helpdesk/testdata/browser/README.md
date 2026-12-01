# Helpdesk 여러 티켓의 실제 브라우저 검증

저장소 root에서 `go run ./examples/helpdesk/testdata/browser`를 실행한다. 출력한 loopback URL은 새 임시 SQLite의
실제 Helpdesk Admin/API·티켓 편집기, identity·session·audit 저장소를 사용한다. Fixture 로그인은
`operator` / `demo-password`다. 배포용 서비스나 운영 자격 증명의 예제가 아니다.

선택 계정의 첫 계정 명령 owner로 domain을 초기화한 뒤, 명시적인 Helpdesk 권한을 가진 일반 staff 계정을 만든다.
브라우저의 operator는 superuser가 아니며 실제 DB session과 동일 runtime의 LoginPersistence로 로그인한다.
종료 JSON의 `selected_account`는 실제 model/domain/role fingerprint·actor·현재 역할·정확한 권한 집합과 DB session 수를
확인한다. 읽기 CI는 누락된 계정 근거, 기존 고정 actor, unbound domain, superuser와 불완전한 권한 목록을 거부한다.

Node.js와 Playwright 브라우저가 준비된 환경에서 새 세션을 열고 네 probe를 순서대로 실행한다.

```sh
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk open '출력한 URL' --headed
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk run-code --filename examples/helpdesk/testdata/browser/bulk_probe.js
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk run-code --filename examples/helpdesk/testdata/browser/editor_probe.js
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk run-code --filename examples/helpdesk/testdata/browser/bulk_update_probe.js
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk run-code --filename examples/helpdesk/testdata/browser/priority_probe.js
npx --yes --package @playwright/cli@0.1.22 playwright-cli -s=godj-bulk close
```

첫 probe의 실제 Result는 `passed: 22`, 두 번째와 세 번째는 각각 `passed: 9`, 네 번째는 `passed: 36`이어야 한다. CLI exit code와 함께 `### Error`가 없는지도
확인한다. 재실행은 새 서버/DB와 새 브라우저 세션에서 한다. 첫 probe는 행 추가·제거·재번호·최소/최대·입력/선택 보존,
잘못된 뒤쪽 행의 전체 거부와 수정 후 두 티켓 저장을 확인한다. 두 번째는 기존 행 변경과 두 새 행의 bulk 생성,
UUID 별칭 중복 거부와 전체 rollback, 수정 후 함께 commit된 scalar·라벨을 실제 HTTP로 읽는다.
세 번째는 Admin의 선택 close·반복 시 0건·reopen, 선택하지 않은 행/필드/라벨 보존과 편집기의 기존 두 행 bulk 수정을 확인한다.
네 번째는 Normal/NULL의 우선순위 상승과 Urgent의 반복 무변경, 선택하지 않은 행·다른 열/라벨 보존 및 실제 변경 수 알림을 확인한다.

서버를 Ctrl-C로 종료하면 listener를 닫고 committed Ticket·TicketLabel과 티켓별 durable audit를 stdout에 출력한 뒤
자신의 DB 디렉터리를 정리한다. 네 probe 뒤 최종 티켓은 5개, 링크는 4개이며 durable audit는 13개다.
기존 티켓은 change 2개, 우선순위를 올린 두 티켓은 각각 add 1개/change 2개와 add 1개/change 3개,
나머지 두 티켓은 각각 add 1개/change 1개가 `selected_account.actor_id`와 같은 actor/domain으로 남아야 한다.
이 actor ID는 실제 계정 생성 시 발급된다. 감사에는 티켓 subject와 표시명 값을 저장하지 않는다. 우선순위는 두 번째·세 번째
티켓만 Urgent이고 나머지는 NULL이다. 최종 조회는 브라우저 결과와 독립적이다. 이 SQLite 브라우저 검사는
양 DB의 취소·rollback/commit unknown·native batch 실패·동시 요청 검사를 대신하지 않는다.

## 읽기 화면의 원격 검증

전체 CI의 `Portable Go (normal, integration)`은 `tools/package-lock.json`에 고정한 Playwright CLI와 해당
Chromium으로 별도 `GODJ_BROWSER_SUMMARY=1` fixture를 실행한다. `login_probe.js`로 실제 로그인한 뒤
`summary_probe.js`, `report_status_probe.js`, `label_usage_probe.js`에 등록한 실제 요청을 검사한다.
로그인한 문서 화면이 HTTP로 받은 OpenAPI를 입력으로 생성한 [TypeScript 패키지](../../browser-client/README.md)를 독립 앱에 설치하고 `/_browser_client/`에서 실행한다. 실제 session·익명 응답, 필터 오류, 양쪽 int64 경계와 선택적 페이지를 확인한다. CI artifact의 `typescript/`에 실제 문서·설치한 tarball·브라우저에서 실행한 JavaScript 번들을 보관한다. `receipt.json`에서 각각의 해시와 실행 결과를 확인할 수 있다.

읽기 fixture 종료와 원본 행 검증이 끝나면 같은 바이너리와 번들을 새 SQLite DB·새 브라우저 세션에서 실행한다. 별도 로그인으로 얻은 CSRF 헤더를 사용해 레이블 생성·상세·PATCH·PUT·삭제와 `ensure`의 재사용·생성을 확인한다. 잘못된 토큰과 빈 이름은 거부돼야 한다. 종료 후 연 새 DB 연결에서 원래 레이블 두 개, 새로 확보한 한 개, 해당 객체와 로그인 계정에 속한 add 감사 기록 한 개를 대조한다. [브라우저 요청](typescript_consumer.ts) · [네이티브 조회](client.go)
라벨 사용 현황은 탐색·20건 페이지·all/used/unused·빈 관계의 0/NULL·Category 범위·정확한 숫자 지표·입력 거부를 다룬다.
CLI exit code가 0이어도 tool error, 누락/중복 result와 불완전한 check 목록은 실패다.

`/docs/api/`의 레이블 양식으로 선택한 ID와 외부 Category의 ID를 직접 조회하고 수정한다. 동일한 세션의 일반 API 응답, 고정 DRF의 queryset 관측과 서버 종료 후 새 SQLite 연결에서 읽은 행을 대조한다. 쓰기 fixture에서는 문서 화면이 만든 별도 행의 이름을 바꾸고 조회한 뒤 삭제한다. `explorer.log`, `client-write-explorer.log`와 두 fixture의 stdout이 이 비교의 원본이다. [화면 실행](explorer_probe.js) · [객체 범위 검증](../../../../scripts/ci/helpdesk_explorer.py)

이 읽기 fixture에는 30개 Ticket·30개 Report·26개 Label(현재 Category 25개, 외부 1개)·27개 연결이 있다.
라벨의 지표는 보존한 초기 티켓을 사용하며 라벨 1의 3건/2 open/1 closed·0.3 비용·2 노력 평균·3 microsecond와
라벨 2의 빈 관계를 브라우저에서 확인한다. 기존 요약·상태 화면도 같은 초기 티켓/보고서로 계속 검증한다.
브라우저/서버를 닫고 DB에서 모든 Ticket·Report·Label·연결의 전체 저장값이 초기 snapshot과 같은지,
해당 모델의 감사 이력이 비어 있는지와 임시 DB 제거를 확인한다.

로그·실제 browser version·source checkout/tree·세 screenshot·receipt는 해당 run의 `helpdesk-summary-browser-*`
artifact에 남는다. 일반 네 쓰기 probe와 이 읽기 fixture의 실행/예상 DB 상태를 혼합하지 않는다.
환경별 실제 검증 상태는 [TEST_EVIDENCE](../../../../docs/status/TEST_EVIDENCE.md)를 따른다.
