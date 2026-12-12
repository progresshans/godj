# 현재 구현 범위

코드가 존재하는 범위와 검증 환경을 구분한다. 아래 기능은 모두 bounded subset이며 Django 전체 구현률을 뜻하지 않는다.
현재 작업 상태는 [CURRENT](CURRENT.md), 실제 명령·source·환경별 결과는 [TEST_EVIDENCE](TEST_EVIDENCE.md)가 소유한다.
아래 제한·후속 범위의 우선순위와 완료 책임은 [전체 범위 실행 계획](../EXECUTION_PLAN.md)에 연결한다.
계획의 수립이나 다른 영역으로의 전환은 이 표의 미지원 기능을 지원으로 바꾸지 않는다.

Q2의 `Length`, `Lower`, `Upper`, `Trim`, `LTrim`, `RTrim`, `Reverse`가 typed/dynamic 조회와 양 DB compiler를 사용한다.
Article과 별도 생성 모듈에서 원본·계산 열·HTTP 결과를 대조한다. [함수별 범위와 남은 작업](../../work/0144-query-functions.md) · [검증 환경](TEST_EVIDENCE.md#q2-문자열-함수)

같은 AST의 `Concat`, `StrIndex`, `Replace`, `Substr`, `Left`, `Right`는 각 인자의 모델·관계·명명 열·선택 열 소유권을 보존한다. 양 DB의 검색·그룹·쓰기·NULL·위치 범위·실행 오류를 생성 앱으로 검증한다. [Article 검색과 독립 관측](TEST_EVIDENCE.md#q2-문자열-결합과-부분-추출)

GDJ-0134는 query가 소유하는 명명 scalar·aggregate와 alias, 정의 순서·재정의·collection JOIN 시점 및
명시적 결과 stage를 공통 AST·양 compiler에 연결했다. Typed/dynamic ORM과 생성 facade는 원 모델/projection과
별도 명명 셀을 반환한다. 구조가 다른 두 생성 소비자, 고정 Django 77개 관측의 native 비교와 Helpdesk 기한
미리보기의 HTML/API/client 경로를 연결했다. Source `82142bbf`의 양 DB·세 mode·독립 비교·생성 소비자와
전체 CI 90개 작업의 필수 실행·원본 대조를 완료해 Q1/G-ORM을 충족했다. 후속 A1·F1·C1과 [I1의 선택 계정 수명](../../work/0138-custom-account-lifecycle.md#요구와-실제-소비자)도 수용했다.
Named eager/prefetch 조합은 Q2, named 표현식 쓰기는 Q3의 미완료 요구로 유지한다.
이름·도메인의 명시적 차이는 [DEV-0026](../DEVIATIONS.md#dev-0026--명명-조회의-예약-이름과-식별자-경계)과
[DEV-0021](../DEVIATIONS.md#dev-0021--query-update의-정확한-정수와-명시적-변환), 실행 상태는 TEST_EVIDENCE를 따른다.

GDJ-0135는 source가 결합된 `ModelInput`, IR default·fresh current 기반의 모델 준비와 명시적 allowlist의
`crud.Resource`, 확정 transaction 뒤의 결과 반환을 Article·Helpdesk의 Form/Admin/API에 연결했다.
외부 Directory–Inventory 생성 프로젝트의 동일 필드·권한·응답 변경과 기존 수동 변환 방식의 비교 사례를 추가했다.
Source `ffc8b5ad`의 native DB·race·browser·process·generated drift와 전체 CI 90개 작업의 원본 대조를 완료했다.
외부 기본/변경 모델의 실제 HTTP/Admin·독립 SDK·전후 조립 책임 및 source/권한 부정 대조를 세 mode에서 확인했다.
공통 CRUD는 일반 router/viewset, 파일 게시·formset/inline 전체의 일반화나 새 인증 정책을 대신하지 않는다.
[GDJ-0135](../../work/0135-model-centered-form-admin-api.md)와 [ADR-0092](../adr/0092-model-input-and-crud-assembly.md)를 따른다.

GDJ-0136은 같은 typed inline/collection 선언의 현재 재바인딩, bounded 관계 검색·선택 key 검증,
여러 행의 파일·revision·audit 저장과 등록 widget/validation 확장을 연결했다.
Source `680b6cd2`의 두 DB·세 mode·독립 Django Admin 비교·외부 cross-app 기본/변경 모델·실제 브라우저와
전체 CI 90개 작업의 필수 실행·원본 대조를 완료했다. 현재 권한·부모/PK/cohort·rollback·파일 게시 결과를 유지한다.
F1 이후 사용자 정의 계정의 프로필 입력과 노출 정책은 I1에서 대조했다. 새 field/key·GIS·지역화 연결은 S1/S2/G1/L1에서 확장한다.
[GDJ-0136](../../work/0136-form-admin-generalization.md)과 TEST_EVIDENCE를 따른다.

GDJ-0137은 project/app scaffold·불변 설정과 앱 수명·사용자 command·설치 호환성·동기 event·기본 logging을
공개 CLI와 새 앱의 generate/migration/초기 사용자/HTTP에 연결했다. 같은 listener의 reload는 실패 후보를 게시하지
않고 기존 요청의 저장·drain·자손 정리를 보존한다. Source `b19aeedd`의 전체 원격 실행과 12개 native 좌표,
SQLite/PostgreSQL·고정 module 설치·cold/race·독립 Django 관측·브라우저 원본을 대조해 C1-01~08을 완료했다.
운영 topology·향후 릴리스 upgrade 정책은 O1, Web/static/media 확장은 C2, durable event 전달은 R2에 남는다.
I1-01~08은 초기 통합 후보의 제품 소스 `a665d0a3`에서 수용했다. [플랫폼별 검사와 직접 관측](TEST_EVIDENCE.md#a665d0a3-초기-통합-후보와-i1-수용) · [통합 PR #1](https://github.com/progresshans/godj/pull/1)
선택 계정 역할·domain·typed 관리,
Admin/JSON·비밀번호 변경, 첫 계정 명령을 Article과 기본 starter에 연결했다. 선택 runtime은 명시적으로 구성한
비밀번호 재설정을 지원한다. 새 프로젝트의 기본 User와 별도 Member는 SQLite·PostgreSQL에서 첫 계정 생성, 권한·프로필 변경, 재시작 후 reset과 삭제까지 통과했다. 권한·관리·로그인·비밀번호의 Django 공유 동작은 두 DB에서 직접 관측해 대조했다. [공개 명령·HTTP·Chromium 소비자](../../conformance/runserverproduct/starter_browser_linux_test.go) · [검증 원본](TEST_EVIDENCE.md#512c17f1-새-프로젝트의-필수-계정-파일)
필수 파일을 선언한 새 Member 프로젝트는 공개 명령의 업로드 한도와 Admin 생성·수정의 파일 게시 보고를 호스트 정책에서 지정한다. 양 DB에서 재시작 뒤 동명 파일 교체와 보고 실패 후 확정된 계정·파일의 재조회까지 확인했다. [필수 계정 파일 검증](TEST_EVIDENCE.md#512c17f1-새-프로젝트의-필수-계정-파일)
Helpdesk 조립, 명시적 FK/OneToOne 정책과 프로필 파일 편집/Form 생성·초기 CLI 파일 입력을 작성했다.
계정 생성의 관계 수명과 typed 계정-as-through 생성을 추가했다.
추가 M2M의 명시적 선택 정책·생성/편집/조회·Form/Admin/JSON과 전체 수명 projection을 연결했다.
공개 첫 계정 명령의 collection 입력/전송도 같은 typed Form·선택 owner에 연결했다.
준비된 두 typed 모델의 명시적 mapping·source 퇴역·session 폐기·새 domain/receipt와 재시작 대조를 작성했다.
대응표의 native 저장·receipt count/digest·새 migration·전체 이력/재시작 검사를 연결했다.
빈 대상 모델에 typed 로그인/프로필·FK/M2M·기존 파일 참조를 받아 계정을 생성하고 실제 key 대응표를 같은 transaction에 저장하는 경로를 작성했다.
명시적 일반 host FK/OneToOne·업무 M2M through의 target 참조·revision·인가·감사를 같은 전환에 연결했다.
실제 schema expansion/contraction과 재조립 소비자를 위해 non-PK RemoveField의 정의·계획·실행도 추가했다.
준비된 서로 다른 catalog의 전체 group/permission 대응표·권한 코드/소속 보존과 미사용 행/관계의 관측·재검사를 연결했다.
계정 생성도 재매핑한 catalog key를 사용하며 manifest·native payload·전체 이력/재시작 대조에 같은 대응표를 보관한다.
일반 host의 계정·그룹·권한 FK/OneToOne과 업무 through를 종류별 대응표로 함께 재매핑하며 한 행의 revision·감사는 한 번 적용한다.
전체/부분 공유 catalog·새 실제 계정 key·manifest v6와 실제 host schema 확장/정리·재접속 소비자를 작성했다.
Typed catalog target 생성과 실제 Group/Permission key를 계정·소속·host 참조에 연결하는 경로를 작성했다.
부분 공유 모델의 identity/revision·인가·감사, manifest v7·payload v2·unknown/재시작 대조와 마지막 정책 뒤 전체 readback을 포함한다.
공통 collection의 실제 삽입 key·전체 typed row readback과 source에 묶인 결과를 작성했으며 native 충돌/no-op과 key 0을 구분한다.
이 결과를 공유 물리 through의 복합 endpoint 전환과 마지막 정책 이후 전체 삽입 행 재검사에 연결했다.
일반 계정/catalog 생성·편집도 같은 최종 삽입 행 검사를 사용하고 기존 대상 mapping의 물리 소속·프로필 행을 고정한다.
공통 collection의 읽기 snapshot 관측과 최종 transaction 재검사를 작성했다. Scalar 준비 사이의 물리 링크 key·삭제 FK 경로·
삽입 후보의 nullable endpoint 변경을 거부한다. 선택 계정의 그룹·직접 권한·추가 프로필 through에는 명시적 typed 생성 정책과
해싱 전후의 독립 권한·복수 생성/삭제·공유 owner revision/감사/세션 및 최종 전체 행 검사를 연결했다.
선택 Group/Permission through도 일반 catalog의 scalar 정책과 실제 key 검증을 재사용한다. 새 catalog의 빈 자체 collection을
nullable 물리 행까지 검사하며 생성/편집의 독립 권한·삭제/교체·종속 계정/session과 뒤 정책의 행 변조 소비자를 작성했다.
일반·첫 계정 생성도 명시적 through 정책과 한도를 갖는다. 부모 key를 보류한 typed 입력·snapshot 밖 해싱과 실제 FK 결합,
실제 첫 actor의 인가/감사·부모/자식/domain rollback과 선언 fingerprint v4의 소비자를 작성했다.
일반/UNIQUE·부분 공유·계정 생성/기존 계정과 native 대응표·rollback/unknown/재접속 소비자를 작성했다.
역사 systemstate의 최초 선택 domain 이행·원문 보존·퇴역 runtime 거부와 별도 operator process의 custom 모델 전환 소비자를 작성했다.
고정 JSON application은 제거하고 기본/custom 관리 모두 선택 owner를 사용한다. 기존 native JSON의 입력/권한·revision·실패·
credential 상태 검사는 생성 HTTP 소비자와 독립 SDK로 이관했다. 선택 Admin의 읽기 전용 비밀번호 상태 표시와 실제 profile
이름 충돌을 분리하고, 고정 Admin의 저장 실패·결과 불명 검사를 기본/custom의 같은 native HTTP 소비자로 옮겼다.
선택된 LastLogin의 명시적 읽기·Admin 표시와 Article/scaffold 기본 host 정책을 연결했고, 실제 로그인·세션 교체·재접속 및
기본/renamed/역할 부재 소비자를 작성했다. 고정 Admin의 해당 표시/입력 검사는 이 선택 소비자로 이관했다.
공개 고정 `identity.Directory`·`identity.Account`·`identity.Profile`·`identity.Manager`는 제거했다.
기본·custom 모델의 공개 인증·관리는 선택 모델의 runtime이 담당하고, 역사 저장소의 고정 User 조회와 로그인 기록은
`systemstate.OpenIdentity` 내부에 있다. 기본/custom 일곱 변형의 독립 HTTP 소비자와 OpenAPI 클라이언트도 선택 runtime에 연결했다.
`512c17f1`에서 채운 DB의 선택 모델 전환·기록 재조회·공유 중간 테이블과 신규 카탈로그 생성을 양 DB의 세 모드에서 검증했다. 일반 Catalog의 그룹 권한 쓰기도 같은 소스에서 선택 계정·그룹·권한을 중간 행으로 생성하고 권한·revision·세션·감사와 재접속을 검증했다. [생성 앱 전환과 그룹 권한](TEST_EVIDENCE.md#512c17f1-계정-수명-회귀) · [요구별 소비자](../../work/0138-custom-account-lifecycle.md#요구와-실제-소비자)

GDJ-0133은 IANA 2025c의 불변 시간대 값과 typed/dynamic 공통 AST에 지역 Date/Time·구성요소 추출과 절삭을 연결했다.
양 backend가 같은 고정 전환표를 사용하고, 원본·지역 값·최종 UTC 결과의 전체 모델 범위를 검사한다.
Helpdesk 기한 달력의 지역별 DB grouping·입출력·HTML/API·독립 client와 브라우저 경로도 구현했다.
Source `55928651`의 공식 IANA 독립 빌드·Django 양 DB 관측과 Go 생성 소비자·Helpdesk를 세 mode에서 대조했고,
HTML/API·독립 client·실제 브라우저의 저장/인가 보존과 현재 capture의 후속 소비를 확인했다.
같은 source의 전체 플랫폼 CI 종료·필수 실행·원본 대조를 완료했다. 범위와 근거는
[GDJ-0133](../../work/0133-named-timezones-and-local-deadline-calendar.md), TEST_EVIDENCE를 따른다.

GDJ-0132는 Date/Time 이동·Date/DateTime과 Time의 차이·분수 결과 경계·원본 domain 검사를 같은 AST에 연결했다.
두 생성 앱·독립 비교 기준과 Helpdesk 서비스 일정의 HTML/API·OpenAPI/독립 client·브라우저를 연결했다.
Source `c12b5c0f`의 양 DB·세 mode 생성 소비자·독립 Django 비교와 Helpdesk 서비스 일정을
필수 실행 목록과 원본으로 대조했다. HTML/API·독립 client·실제 브라우저 기능·두 화면 크기별 숫자 배치·
저장 보존·정리, 전체 플랫폼·process·cold-build를 포함한 전체 CI 통합 검증을 완료했다.
고정 Django와의 명시적 결과 차이는 [DEV-0025](../DEVIATIONS.md#dev-0025--date와-time-산술의-일관된-결과-도메인),
현재 제출·환경별 결과와 실패 수정 근거는 TEST_EVIDENCE를 따른다.

GDJ-0131의 구현은 현재 `c12b5c0f`에 포함되며 Duration과 Integer/Float/Decimal의 배율·나눗셈과 Duration 사이의 Float 비율을
양 backend의 같은 AST에 연결했다. 선택 결과·비교·정렬·CASE·집계·쓰기까지 분수를 유지하며 최종 Duration 경계에서
half-even 반올림한다. Helpdesk 라벨별 시간 조정의 HTML/API·양수 Decimal 입력·OpenAPI/독립 client·브라우저 검사를
연결했다. 같은 source의 양 DB·세 mode 생성 소비자·독립 Django 비교·라벨 시간 조정과
HTML/API/client·실제 브라우저·전체 플랫폼의 통합 검증을 완료했다.
고정 Django와의 차이는 [DEV-0024](../DEVIATIONS.md#dev-0024--기간-배율의-정확한-중간값과-최종-반올림),
이전 source의 일부 성공과 현재 실행 범위는 TEST_EVIDENCE에서 구분한다.

GDJ-0130 source `0ce12980`는 타입을 유지하는 여덟 Trunc 함수와 Helpdesk 일·주·월·분기·연 조회를 연결했다.
구간 시작일 범위, 전체 최초/최종 기한, enum 출력과 OpenAPI/client·브라우저를 구현했다. 양 DB의 독립 Django 관측·
생성 소비자와 Helpdesk·독립 client를 세 mode에서 확인하고 실제 Chromium·전체 플랫폼·필수 실행·원본 증거를 대조했다.
이 source의 전체 통합은 완료했으며 GDJ-0131의 후속 변경과 구분한다.

GDJ-0129는 UTC Date/Time·달력/시계 part 함수, canonical 입력/typed 출력과 Helpdesk 날짜별 기한 집계를 구현했다.
Source `153cf765`의 두 앱 생성 소비자·양 DB의 독립 Django 관측·Helpdesk 날짜별 조회·독립 client를 세 mode에서
확인하고 HTML/API·브라우저의 권한·저장 보존 결과도 대조했다. 같은 source의 전체 필수 실행·플랫폼 통합과
두 실행 회차의 원본 대조를 완료했으며 환경별 범위와 증거는 TEST_EVIDENCE를 따른다.

GDJ-0128은 typed/dynamic 공통 AST의 DateTime/Duration 산술과 양 DB 조회·UPDATE·집계, 두 앱 생성 소비자를 연결했다.
명시적 기준 시각과 canonical 기간의 공통 parameter/output, Helpdesk 기한 미리보기 HTML/API·독립 client·브라우저를
구현했다. NULL·큰 날짜 차이·평균 정밀도·손상/범위 오류·rollback과 저장/인가 경계, PostgreSQL 접속 설정의 안전한 진단을
포함해 source `012191bf`의 양 DB·세 mode·전체 플랫폼 통합과 원본 증거 대조를 완료했다.
고정 Django 관측의 오류/타입 차이와 이전 source의 실패·부분 성공은 [TEST_EVIDENCE](TEST_EVIDENCE.md)에 구분했다.

GDJ-0127은 collection 숫자·Decimal 계산식과 CASE/FILTER를 완료된 집계 문맥에 연결했다.
값·조건은 같은 원본 collection JOIN occurrence를 사용하며 행 projection·WHERE·UPDATE 경계를 유지한다.
Helpdesk 라벨별 조정 비용의 입력·HTML/API·고정 SDK·브라우저를 통합했다.
조건부 COUNT 소비자와 runserver 준비·진단, macOS ARM normal/CGO0 분할을 보완했으며,
GDJ-0128을 포함한 source `012191bf`에서 양 DB·세 mode·전체 플랫폼과 필수 실행·원본 증거 대조를 완료했다.

GDJ-0126은 Decimal 산술과 computed SUM/AVG, source/result/target precision, 정확한 query parameter 및
Helpdesk 비용 미리보기를 연결하고 원격 실패를 수정했다. Source `b66a5aad`의 Decimal 양 DB·세 mode,
client·브라우저·전체 플랫폼 통합과 원본 증거 대조를 완료했다. 이후 GDJ-0127의 실행 결과와 구분한다.

GDJ-0125는 reverse/M2M collection field의 COUNT/MIN/MAX/SUM/AVG·조건부 집계와 공통 JOIN 해석을
양 DB·typed/dynamic·생성 facade에 연결했다. Helpdesk 라벨 사용 현황은 빈 라벨을 보존하고 현재 Category의
티켓 지표만 읽으며 ViewLabel·ViewTicket과 읽기 snapshot을 요구한다. Decimal MIN/MAX의 각 기여 입력 검사도
보완했다. Source `fceff454`의 양 DB·세 mode·브라우저·전체 플랫폼 통합과 원본 증거 대조를 완료했다.
현재 source의 전체 실행 결과와 이전 실패·부분 성공은 [TEST_EVIDENCE](TEST_EVIDENCE.md)에서 구분한다.

GDJ-0123은 결과 scope·열 참조·입력 snapshot과 양 compiler, typed/dynamic lazy ORM·composable DTO·생성 facade/
소비자, Helpdesk 닫힌 건수·열린 비율·필터/페이지를 연결했다. 결과 kind·NULL과 원 모델 metadata·쓰기 권한을
구분하며 HTML/API·독립 generated client도 같은 값을 사용한다. Source `97b441c6`의 실제 양 DB·세 모드 생성 소비자·
Helpdesk PostgreSQL race·브라우저·독립 client와 worker 빌드 준비 수정, 전체 platform 통합을 완료했다.
[현재 실행 범위](TEST_EVIDENCE.md)의 원본 실행·필수 목록·같은 source 결합을 확인했다.

GDJ-0104의 URLField·Helpdesk 외부 참조는 제품/생성/소비자와 native·양 DB·독립 client·Admin 브라우저 및
영향 세 mode·실패 대조/fuzz와 source `e79d7795`의 Hosted full 통합을 완료했다. [URL 의미](../adr/0083-url-fields-and-input-normalization.md)를 따른다.

GDJ-0105의 SlugField·일반 DBIndex·Article 주소는 영향 검증과 source `99ac532a`의 Hosted full 통합을 완료했다.
[Slug/인덱스 의미](../adr/0084-slug-fields-and-column-index-ownership.md)를 따른다.

GDJ-0106의 BinaryField·공통 Editable 입력 정책·Helpdesk payload 지문은 영향 검증·브라우저·실패 대조·생성 drift와
source `8e5c2b3e`의 Hosted full 통합을 완료했다. 필수 실행·새 capture/source 결합·S3 service 수명을 함께 확인했다.
[Binary 의미](../adr/0085-binary-fields-and-model-input-policy.md)와 환경별 [실행 기록](TEST_EVIDENCE.md)을 따른다.

GDJ-0107의 fresh 단건 Get·지연 GetOrCreate, 원 metadata snapshot과 native savepoint를 구현하고
일반/eager/prefetch 생성 소비자를 연결했다. [단건 생성 의미](../adr/0086-single-object-creation-and-savepoint-ownership.md)를 따른다.
최종 Django 기준 fixture와 별도 Go 소비자의 양 DB 대조를 완료했다.
Helpdesk의 Form/Admin/API·독립 client·원자 audit와 영향 세 mode·양 DB·실제 브라우저 확인을 완료했다.
Source `8f8831ac`의 [Hosted full 36866445270](https://github.com/progresshans/godj/actions/runs/36866445270)은
65개 job / 8개 필수 owner·최종 집계·새 capture의 Git source 결합과 소비, PostgreSQL core 세 mode와 S3 수명까지 완료했다.

GDJ-0108의 행 잠금 AST·native backend·typed/dynamic 및 생성 facade와 UpdateOrCreate를 구현했다.
고정 Django observer와 생성 소비자의 SQLite/PostgreSQL 직접 대조·기존 행/생성/FK 경쟁 및 API 영향 세 mode를
확인했다. Helpdesk ServiceReport의 티켓별 저장·현재 관계 범위·원자 audit·Admin 선택 입력·독립 API/client 연결도
구현했으며 해당 업무 묶음의 영향 세 mode·양 DB·브라우저와 훼손 대조를 완료했다. Source `f6e95bb8`의
[Hosted 전체 통합](https://github.com/progresshans/godj/actions/runs/36900514942)은 65개 job·필수 owner와 새 capture의
Git source 결합·소비·최종 집계까지 완료했다.
[행 잠금과 upsert 의미](../adr/0087-row-locking-and-update-or-create.md)를 따른다.

GDJ-0109의 native 다중 행 AST/backend, 원자 batch·입력 소유권·충돌 정책과 generic ORM/typed root facade를 구현했다.
영향 세 mode와 고정 Django 23개 사례의 실제 양 DB 직접 대조를 확인했다. Helpdesk bulk Form/Admin/API/client,
현재 scope·전체 rollback/audit와 기존 편집기의 새 행 저장을 연결하고 영향 세 mode·양 DB·실제 브라우저를 확인했다.
PostgreSQL system-state product 회귀의 실행 담당을 보완하고 source `720c9be`의 Hosted full에서
필수 실행·capture/source 결합·실제 소비와 최종 집계까지 통합을 완료했다.
[Bulk 의미](../adr/0088-bulk-creation-and-native-batch-ownership.md)와 [실행 기록](TEST_EVIDENCE.md)을 따른다.

GDJ-0110의 selected-field bulk update AST/native backend·generic ORM·typed root/eager/prefetch facade를 구현했다.
고정 Django 40개 사례와 PostgreSQL 잠금 대기 7개를 보존하며 실제 양 DB 영향 세 mode에서 직접 대조했다.
Helpdesk의 여러 행 편집·Admin close/reopen·partial 배열 API와 독립 client도 연결했고 업무 묶음의 양 DB 영향 세 mode와
실제 브라우저를 확인했다. Hosted에서 발견한 Article 알림 회귀를 수정해 영향 세 mode·브라우저를 통과했고,
누적 race 시간 한도와 생성 소비자 분할도 보완했다.
Source `720c9be`의 Hosted full 통합을 완료했다. [선택 필드와 bulk update 의미](../adr/0089-bulk-update-and-selected-field-ownership.md)를 따른다.

GDJ-0111의 QuerySet native 갱신·same-row scalar AST·typed/dynamic 및 생성 facade, FK key typed field와
cache generation 경계를 구현했다. 실제 양 DB·영향 세 mode·고정 native 기준 대조와 생성 drift/전체 compile을
확인했다. Helpdesk 우선순위 명령·Admin/API/독립 client도 연결했고 업무 양 DB·세 mode·실제 브라우저를 확인했다.
Source `720c9be`의 [Hosted full 통합](https://github.com/progresshans/godj/actions/runs/37365281161)을 완료했다.
[표현식과 갱신 의미](../adr/0090-query-update-and-scalar-expressions.md)를 따른다.

GDJ-0112의 scalar/forward 그룹 키·조건부 Count/Min/Max·HAVING·그룹 Count/Page, typed/dynamic 공통 AST와
생성 facade를 구현했다. 고정 Django의 실제 양 DB 기준과 독립 생성 소비자·cache/session/단일 statement 페이지를
normal/race/CGO=0에서 확인했다. 해당 묶음의 발행·생성 drift와 전체 compile도 확인했다. Helpdesk 업무 요약의
HTML/API·독립 client, 현재 ViewTicket/Category 범위, NULL·기존 int64 값·필터/페이지와 읽기 snapshot을 연결하고
업무 영향 세 mode·브라우저·필수 실행·DB 정리를 확인했다. Source `def77d5e`의 Hosted full `37569379536`에서
GDJ-0112~0115의 전체 통합을 완료했다. 재시도·필수 owner·capture/source 감사는 [실행 기록](TEST_EVIDENCE.md)을 따른다.
[그룹 의미](../adr/0091-grouped-results-and-having.md)를 따른다.

GDJ-0113은 `api/output`의 명시적 typed property·중첩/배열/nullable·같은 ModelEncoder와 named schema를
연결하고 Helpdesk의 요약·상세에서 JSON/schema 중복을 제거했다. 요청별 lazy projection과 전체 응답 예산·취소·실패를
같은 writer에서 처리한다. 관련 전체 package의 세 mode·외부 compile·양 DB/독립 client·drift와 정리를 확인했다.
Source `def77d5e`의 Hosted full 통합을 완료했다. 이후 typed endpoint·경로·배열 source의 검증과 구분한다.
[출력 API](../../api/output/README.md)와 [출력 의미](../adr/0058-model-derived-openapi-and-operation-ownership.md)를 따른다.

GDJ-0114는 `api/parameters`의 typed query codec·required/default/optional·선할당 없는 검증과 같은 OpenAPI parameter를
구현하고 Helpdesk 요약과 Label/티켓–Label 목록에 연결했다. Canonical/digits 정수 표기·UTF-8 byte/empty 정책을 구분한다.
실제 OpenAPI에서 고정 client를 재생성하고 영향 세 mode·양 DB·독립 HTTP/compile·drift와 정리를 완료했다.
Source `def77d5e`의 Hosted full 통합을 완료했다.
[입력 API](../../api/parameters/README.md)의 구현과 환경별 검증 완료를 구분한다.

GDJ-0115는 같은 Spec/IR의 full/partial 검증을 `api/input.Body[T]`와 typed presence·nullable·현재 scalar/collection으로
연결하고 공통 parser의 context/reader 수명을 보완했다. Label/ServiceReport create/PUT/PATCH·ensure/save가 소비한다.
완성한 source의 영향 세 mode·양 DB·독립 HTTP/client·외부 compile·drift와 정리를 완료했다.
Source `def77d5e`의 Hosted full 통합을 완료했다.
[입력 의미](../../api/input/README.md)와 구현/환경별 검증을 구분한다.

GDJ-0116은 typed 입력·준비 응답·권한·상태에서 실제 HTTP handler와 OpenAPI operation을 함께 준비한다.
정확한 Output/예산에 결합된 `Prepared[T]`와 오류 우선 처리를 구현하고 Helpdesk 요약·Label ensure에 연결했다.
Source `18fc0451`의 영향 세 mode·실제 Session/Bearer admission·양 DB/독립 client·외부 compile·drift와 정리를 완료했다.
확인된 commit 뒤 취소로 성공을 번복하던 초기 결함을 수정했고 native 기대값/DB/audit 검사를 유지했다.
후속 입력·삭제 endpoint와 결합한 `b14d0eaf`의 전체 platform/Hosted 통합을 완료했다.
[Endpoint API](../../api/endpoint/README.md)와 환경별 실행 기록을 구분한다.

GDJ-0117은 같은 router의 typed 경로와 Sequence/Resolve의 입력 순서를 구현하고 Article/Label 수정에 연결했다.
입력 source 충돌·shared schema identity·깊이/실행/graph 한도를 검사하며 쓰기의 응답 준비를 commit 전에 끝낸다.
Source `55e0453d`의 영향 세 mode·양 DB·독립 client·외부 compile·drift·고정 Article API 대조와 정리를 완료했다.
후속 `b14d0eaf`에서 GDJ-0116과 함께 전체 platform/Hosted 통합을 완료했다.

GDJ-0118은 같은 Body의 typed 배열·항목/전체 예산·개수 범위·named item 공유와 bounded indexed 진단을 구현했다.
Helpdesk 단건/여러 티켓 생성과 Article의 1..40건 native 원자 생성이 사용한다. 전체 후보·최종 저장 row·출력/hook/audit와
commit 경계를 유지했다. Source `6e6e4042`의 영향 세 mode·양 DB·독립 client·외부 compile·drift와 정리를 완료했다.
이 변경을 포함한 `b14d0eaf`의 전체 platform/Hosted 통합을 완료했다.

GDJ-0119는 같은 scalar/presence·byte 정책과 OpenAPI parameter를 갖는 typed header를 구현했다.
Endpoint의 Header/Sequence/NoQuery와 연결하고 Identity의 If-Revision을 같은 선언에서 읽고 문서화한다.
필수 부재 428·형식 오류 400·업무 revision 불일치 412와 인증/CSRF·경로/query·header·body·manager 순서를 유지한다.
실제 문서 여섯 개를 export해 Identity 두 profile의 20개 parameter만 lexical/byte metadata가 추가됐음을 확인했다.
Namespace 보정 source `cc2c2f25`의 원격 API/SDK·재생성 drift·실제 HTTP와 SQLite/PostgreSQL 필수 실행을 세 mode에서
확인했다. Reference/capture owner와 Intel 관계 normal의 생성 소비자 세 분할·runtime도 완료했다.
해당 선행 CI의 실패·분할 보완을 거쳐 `b14d0eaf`의 전체 platform/Hosted 통합을 완료했다.

GDJ-0120은 본문 없는 204의 Output/Prepared·같은 endpoint/OpenAPI 선언을 Article/Label 삭제에 연결했다.
Article의 callback 완료·mutation hook과 Label의 category/관계 삭제 경계를 유지하며 기존 validation 400도 문서에 기술한다.
Source `b14d0eaf`의 공개 compile·HTTP·양 DB·독립 client/drift·세 모드와 전체 platform/Hosted 통합을 완료했다.
GDJ-0116부터 GDJ-0120까지의 같은 source·필수 실행·capture와 최종 집계는 [실행 기록](TEST_EVIDENCE.md)을 따른다.

GDJ-0121은 정수·Float·Decimal·Duration의 root/finite forward SUM/AVG와 typed/dynamic 결과를 구현했다.
원본 필드 metadata와 결과 종류·정밀도를 분리하고 exact Decimal·Duration 반올림/범위·backend 오류를 명시한다.
Helpdesk의 비용 합계·노력 평균·시간 합계를 같은 읽기 snapshot·HTML/API·독립 SDK에 연결했다.
Source `02f350d3`의 로컬 normal 영향·양 DB·생성 client/drift·브라우저를 확인했다.
같은 source의 [Hosted full 37706678533](https://github.com/progresshans/godj/actions/runs/37706678533)에서
원격 세 모드·전체 platform, 83개 job·필수 실행·capture/source와 최종 집계를 확인했다.

GDJ-0122는 같은 행의 scalar/CASE를 조회·조건·정렬·그룹 키·집계 operand와 typed/dynamic/생성 facade에 연결했다.
Helpdesk 요약에 한 번 상승 뒤의 priority·표시명·변경 여부를 같은 읽기 snapshot으로 제공한다.
제품·생성물과 실패 경로 테스트를 작성했다. Source `0ea21fa4`에서 Helpdesk의 양 DB race·브라우저와 독립 SDK 세 모드,
CI 도구·참조 시계의 원격 검증을 확인했다. NULL 대입 수정의 Linux AMD64/ARM64 relation runtime을 세 모드에서 확인했다.
일반 계산식 소비자도 양 DB·세 모드에서 내부 88개 검사와 일곱 compile-negative를 통과했다.
같은 source의 [Hosted full 38110947560](https://github.com/progresshans/godj/actions/runs/38110947560)에서
전체 플랫폼·필수 실행·capture/source와 최종 집계까지 통합을 완료했다.
[설계 경계](../adr/0090-query-update-and-scalar-expressions.md)와 [실행 기록](TEST_EVIDENCE.md)을 구분한다.

GDJ-0124는 single-valued 관계 operand·양쪽 scalar 비교·공통 JOIN/compiler와 typed/dynamic·생성 facade,
Helpdesk 보고서 상태 HTML/API·독립 SDK·브라우저를 연결했다. Source `7afe56f7`의
[전체 CI 38346173948](https://github.com/progresshans/godj/actions/runs/38346173948)에서 양 DB·세 모드·전체 플랫폼과
필수 실행·원본 증거 대조를 완료했다. [작업 범위](../../work/0124-related-expressions-and-report-status.md)와
[실행 기록](TEST_EVIDENCE.md)을 따르며 collection 집계와 나머지 카탈로그의 완료를 뜻하지 않는다.

## 기능


| 영역 | 구현된 범위 | 주요 제한·다음 경계 | 코드 |
|---|---|---|---|
| Schema/IR | Auto·signed int64 Integer(nullable/default)·Char·Email(254자 기본·별도 입력 의미)·URL(200자 기본·Form 스킴 보완/JSON 완전한 URL)·Slug(50자 기본·ASCII/Unicode 입력·기본 DBIndex)·File(100자 기본 저장 이름·별도 업로드 의미)·Image(내용 검증·일반 정수 폭/높이 참조 소유권)·Text·Date·DateTime·Time·Duration·Float(binary64/nullable/default)·Decimal(exact coefficient/exponent·precision/scale)·Binary(불변 bytes/nullable/default·기본 비편집 입력)·UUID(128-bit/nullable/default)·JSON(exact token·SQL/JSON null·nullable/default)·Boolean(nullable/default)·FK/OneToOne, File/Image의 저장 이름을 포함한 string/int64 choices, 일반 column DBIndex·column Unique와 named model unique 선언·정규화·생성 metadata, normalized immutable snapshot; Nullable과 독립적인 scalar/FK/ManyToMany Blank 입력 정책과 scalar NonEditable 입력 정책; columnless ManyToMany 선언·자동 storage projection·generated binding | 양 DB column UNIQUE·ORM 사전 검증·Helpdesk Form/Admin/API/client 연결 지원; named model constraint는 선언·CreateModel/Add/Remove 이력·자동 계획과 양 DB native 적용·모든 key catalog·전체 candidate의 ORM 사전 검증까지 반영, Category Label의 Form/Admin/API/client 연결 구현, GDJ-0097의 소비자·전체 통합 검증 완료; conditional/expression constraint·relation-as-PK·custom field 미지원 | [schema](../../schema/), [정수 의미](../adr/0059-signed-integer-field-and-model-growth.md), [Text 의미](../adr/0060-text-field-and-form-widget-semantics.md), [DateTime 의미](../adr/0061-datetime-field-and-canonical-instant-values.md), [Date 의미](../adr/0065-calendar-date-field-and-input-boundaries.md), [Time 의미](../adr/0066-clock-time-field-and-precision-boundaries.md), [Duration 의미](../adr/0067-duration-model-range-and-number-input.md), [Float 의미](../adr/0068-binary64-field-and-finite-json-boundaries.md), [Decimal 의미](../adr/0069-exact-decimal-values-and-storage.md), [UUID 의미](../adr/0070-uuid-model-values-and-storage.md), [JSON 의미](../adr/0071-json-values-and-native-storage-boundaries.md) |
| 생성 | ProjectSpec, typed model/FieldSet/descriptor와 project relation binding, 후보 compile/publication/recovery; External app의 schema/ABI 확인·read-only 파일과 호스트 관계 소유권 구현·영향 검증 완료 | Linux/macOS local filesystem 중심 | [codegen](../../codegen/) |
| Query | typed/dynamic 공통 AST, Boolean composition, Char/Text literal IExact(root·관계)·scalar comparison·IN, 검증 뒤 빈 조회 SQL 생략, same-model F와 single-valued related operand·양쪽 scalar 비교·불변 AST의 정수/Float 산술·CASE와 GDJ-0126 Decimal 산술, 계산 결과의 projection·조건·정렬, GDJ-0127 collection 계산식의 집계 전용 실행, GDJ-0128 DateTime/Duration 산술·computed Duration SUM/AVG, GDJ-0129 UTC 달력/시계 추출·GDJ-0130 타입별 구간 계산·GDJ-0131 기간 배율/비율·GDJ-0132 Date/Time 산술·GDJ-0133 명시적 IANA 시간대의 추출/절삭, 명시적 결과 stage·재집계·page, projection·Count/Min/Max/Sum/Avg·관계 filter Count와 root DTO, forward 대상의 scalar·JSON 문서/경로 DTO 선택·정렬 | JSON은 exact/IN/F exact·isnull·projection과 명시적 key/index 경로의 exact/IN/isnull, PostgreSQL contains/contained_by와 양 DB has_key/has_keys/has_any_keys(root/path·forward); root/forward JSON path projection; literal JSON gt/gte/lt/lte·ASC/DESC와 literal 문자열 IContains(root/path·forward); SQLite containment·path compound RHS 대소 비교·JSON Min/Max·ordered F·collection value/path projection·정렬은 미지원; 넓은 reverse relation·tuple/subquery IN·나머지 function/subquery/window는 별도; GDJ-0134 named annotation/alias의 현재 공개 경계는 `82142bbf`의 전체 통합 검증 완료; 행 잠금은 ADR-0087의 backend/target 제한을 따름 | [orm](../../orm/), [query](../../query/), [IN 의미](../adr/0062-scalar-membership-and-empty-query-execution.md) |
| 그룹 집계 | scalar/finite single-valued 키·COUNT(*)와 field의 COUNT/MIN/MAX/SUM/AVG·DISTINCT/FILTER, collection field 집계와 마지막 원본 collection JOIN 재사용, GDJ-0127 collection 계산식·CASE·computed FILTER, 같은 source/single-valued scalar tree의 계산 key·COUNT/MIN/MAX와 int64/float64 SUM/AVG와 GDJ-0126 computed Decimal SUM/AVG, GDJ-0128 computed Duration SUM/AVG와 native 평균 정밀도 전파, 선택 결과 HAVING/정렬·그룹 수·단일 statement Page·결과 stage 재집계, typed/dynamic·생성 facade와 cell cache/session 수명 | JSON/collection 키는 별도; GDJ-0134 named aggregate·의존/재정의의 현재 공개 경계는 `82142bbf`의 전체 통합 검증 완료; source slice/eager/lock·비키 ordering과 filtered/related 전역 aggregate의 distinct source는 거부; grouped source Distinct는 집계 전 JOIN 행을 줄이지 않음; GDJ-0125 collection field·직접 related MIN/MAX·Decimal 입력 보완은 source `fceff454`의 양 DB·세 mode·전체 플랫폼 통합 검증 완료 | [그룹 의미](../adr/0091-grouped-results-and-having.md) |
| 평가 | lazy query, full-result cache, cloning, iterator와 cancellation; 원 cache와 metadata snapshot을 보존하는 fresh Get과 0/여러 행 오류; 지연 생성 입력과 확인된 unique rollback 뒤 한 번의 재조회인 GetOrCreate; native 행 잠금/읽기·쓰기 충돌 정책 아래 원자 UpdateOrCreate·분기별 지연 입력·빈 patch와 반환 graph 수명 | 임의 model/callback의 goroutine 안전성을 포함하지 않음 | [ORM cache](../CONCURRENCY.md#queryset-평가) |
| 대량 생성 | 불변 multi-row AST, 전체 입력 준비와 원자 batch, 명시/자동 key·입력 순서·독립 결과, normal/unique-ignore/선택 필드 upsert, Manager·root QuerySet·typed root facade; Helpdesk의 여러 건 Form/Admin/API 생성·독립 client와 전체 scope/라벨/출력/audit 원자성 | ignore는 저장된 개별 입력/key를 추측하지 않음; update 결과는 update mask 밖의 DB 값을 자동 새로고침하지 않음; source `720c9be`의 Hosted 통합 완료 | [Bulk 의미](../adr/0088-bulk-creation-and-native-batch-ownership.md) |
| 대량 수정 | 명시 key와 selected mask의 불변 AST·전체 입력 선검증·native batch UPDATE, 실제 count·중복/없는 key·원 cache 보존, Manager·QuerySet·typed root/eager/prefetch facade; Helpdesk 여러 행 편집·Admin close/reopen·partial 배열 API와 독립 client, 전체 scope/라벨/출력/audit 원자성 | nonempty sliced query는 거부; 업무 영향 세 mode·브라우저·source `720c9be`의 Hosted 통합 완료 | [Bulk update 의미](../adr/0089-bulk-update-and-selected-field-ownership.md) |
| 조건 기반 갱신 | QuerySet.Update·상수/same-row field 복사·int64/float64 산술과 GDJ-0126 exact Decimal 산술/target 정밀도 검사, GDJ-0128 DateTime/Duration 같은 행 산술, GDJ-0129 calendar 함수 assignment·GDJ-0130 Trunc assignment·GDJ-0131 Duration scaling assignment·GDJ-0132 calendar arithmetic assignment·GDJ-0133 zoned calendar assignment, typed/dynamic 공통 AST와 FK typed key, native 조건 재평가·원자 statement/savepoint와 호출 query cache 무효화; Helpdesk 우선순위 명령의 Admin/API/client·현재 범위·무변경/극값 보존·실제 변경 audit | 나머지 function/subquery·Save/BulkUpdate expression은 미지원; 현재 구현 범위는 source `55928651`의 양 DB·세 mode·전체 플랫폼 통합 검증 완료 | [갱신 의미](../adr/0090-query-update-and-scalar-expressions.md) |
| 관계 | AutoField-target FK, 자기·상호 참조 선언/생성, lazy/forward/reverse, 최대 64 hop forward의 scalar lookup·FK isnull과 AND/OR/NOT, prefetch/eager All·First·Count·Get·GetOrCreate·UpdateOrCreate와 여러 direct·nested forward selected 관계·하위 cache·다른 filter JOIN 조합, assignment/cache, CASCADE/PROTECT/SET_NULL과 recursive delete·transitive fingerprint; OneToOne의 명시적 cardinality·단일 reverse 객체/prefetch·직접 scalar 조건과 isnull/AND/OR/NOT·typed/dynamic facade의 forward/reverse 혼합 eager tree, 명시적 reverse Set·required/nullable Clear·unsaved 저장과 outgoing FK를 가진 target의 incoming 정책 삭제; ManyToMany root manager의 add/remove/clear/set·nullable/nonunique through·self symmetry; 같은 typed/dynamic AST의 mixed 관계 조건·scalar lookup·AND/OR/NOT·isnull·IN·filter별 multiplicity·Distinct·Count; ManyToMany 양방향 direct/nested/filtered prefetch·typed/path selection·독립 model cache; 단일 FK/역방향 OneToOne prefetch·target Filter/OrderBy/Distinct/eager·root eager 조합과 부모 cache 재사용·조회 부재와 해제 할당 구분; reverse FK collection·ManyToMany target eager·파생 query 설정 보존·named collection snapshot과 owner별 slice | eager First는 명시적 정렬 필요; relation F·collection value projection/ordering·무제한 깊이·일반 순환 관계 동작·materialized streaming은 명시한 양수 배치 크기·BatchQueryer·callback context 필요; raw Iterate는 prefetch 설정 거부; OneToOne의 ServiceReport migration·Form/Admin/API/client 구현, GDJ-0096의 소비자 통합 milestone 완료 | [관계 소유권](../CONCURRENCY.md#관계-객체), [일대일 의미](../adr/0073-one-to-one-cardinality-and-reverse-objects.md) |
| Migration | strict current definition, historical replay, immutable planner, revision fence, durable prefix, 다른 속성이 같은 scalar/ManyToMany Blank와 scalar Editable/Binary 입력 길이의 metadata-only 변경·reverse·자동 계획,  Char/Email/URL/Slug 입력 의미·일반 column index·choices·Decimal precision·Unique·관계 cardinality/reverse namespace/delete policy AlterField와 bounded reverse; historical self/cyclic graph·여러 FK Add/Remove·transitive target; self/later/cyclic 자동 계획·선언 순서와 prefix 재개; 명시적 through의 ManyToMany metadata migration과 자동 intermediary의 Create/Add/Remove/Rename·reverse·자동 계획·SQL projection, retained link PK/sequence 보존 | Unique의 historical wire/digest·자동 변경 계획과 양 DB DDL/catalog·실패/재시도·SQLite remake의 index 보존은 지원; named constraint의 CreateModel/AddConstraint/RemoveConstraint·역방향·자동 계획·순환 member 지연과 양 DB native ownership·원자적 실패/재시도·SQLite remake 보존을 지원; 명시적 scalar default AddField의 기존 행 backfill·최종 DB default 제거·SQL projection을 지원; required FK/default 없는 required 추가는 빈 table에서만 적용; 채운 열의 NULL 허용·고유성 동시 변경과 행 갱신에 쓰인 필드 정의의 저장·재개 시 대조를 구현했다. 양 DB 원격 검증은 [필드 변경](TEST_EVIDENCE.md#m1-채운-열의-필수고유-전환)과 [정의 대조](TEST_EVIDENCE.md#m1-적용한-migration의-정의-대조)에서 추적한다. 버전을 등록한 Go 데이터 함수의 역사 행 조회·갱신, 역함수·무동작·비가역 처리를 구현했다. [원격 검증 범위](TEST_EVIDENCE.md#m1-역사-모델의-go-데이터-작업). [명시적 필드 이름 변경](../BACKEND_MATRIX.md#기존-열의-필드-이름-변경)은 기존 행·제약·관계와 고정 물리 열을 보존하도록 구현했다. 모델 삭제 후 빈 구조 복원, 모델 이름 변경 후 기존 행·참조·중간 테이블 보존을 양 DB와 프로젝트 명령에서 확인했다. 명시적 RunSQL의 매개변수·역방향·트랜잭션 실행과 SQL 표시를 [PR #20](https://github.com/progresshans/godj/pull/20)에서 통합했다. 데이터베이스 연산과 역사 상태 연산의 분리는 [PR #21](https://github.com/progresshans/godj/pull/21)에서 통합했다. 같은 migration에서 수동 DDL 직후의 열과 이름 변경 전후의 역사 모델을 사용하는 경로를 양 DB와 외부 CLI에서 검증했다. [M1 통합 검증](TEST_EVIDENCE.md#m1의-main-통합-검증). [모델 이름 변경 검증](TEST_EVIDENCE.md#m1-모델-이름-변경과-관계-보존). [모델 삭제 검증](TEST_EVIDENCE.md#m1-모델-삭제와-빈-테이블-복원) | [migrations](../../migrations/) |
| Migration CLI | project check, migrate/plan/target, showmigrations, bounded makemigrations, 정확한 이름의 정방향·역방향 sqlmigrate | 데이터 함수 주석과 비가역 진단을 구현했다. [환경별 검증](TEST_EVIDENCE.md#m1-역방향-sql-표시). writer는 지원하는 difference만 작성 | [project](../../project/), [CLI](../../cmd/godj/) |
| SQLite/PostgreSQL | current AST/CRUD/migration/system-state paths; borrowed savepoint의 중첩 session/cursor 수명·child 실행 중 parent 차단·정리 실패 시 parent commit 거부; SQLite 새 physical connection의 FK 활성화/readback | 각 backend capability와 물리 schema precondition 적용; JSON TEXT/CHECK·native JSONB의 모델·query/관계·historical add/reverse와 Form/Admin/API·독립 client 연결; UUID 모델·query/집계·historical add/reverse와 Form/Admin/API·독립 client 연결; Decimal은 SQLite BLOB과 PostgreSQL NUMERIC의 exact 저장·Form/API 비용 소비자까지 연결; Float의 SQLite NaN 거부와 signed-zero 정규화, PostgreSQL native 특수값 의미 구분 | [Backend Matrix](../BACKEND_MATRIX.md) |
| SQLite quarantine | retained handle 최대 1, 이후 새 I/O 거부, explicit Close | GDJ-0057 통합 source의 backend/platform/mode 검증 완료 | [lifecycle](../../db/sqlite/relation_transaction.go) |
| Web | request context, closed int64·bounded str routing/reverse·typed accessor·OpenAPI kind/limit, middleware, bounded HTTP errors, server lifecycle; 불변 유한 streaming·lazily opened reader·크기/EOF 검사·HEAD·한 번의 close·전송 실패 abort와 인가된 FileResponse; 같은 열린 파일의 conditional 조회·bounded 단일/여러 byte Range; 원본 path 대신 route name의 오류 진단 | 문자열 경로의 영향 normal/race/CGO=0·고정 Django·실제 HTTP/독립 ogen probe 확인; 파일 조건/범위는 별도 영향 normal/race·양 DB 소비자와 native/표준 비교로 검증; arbitrary converters/realtime/production deployment toolkit 미지원 | [web](../../web/), [경로 결정](../adr/0045-closed-parameterized-routing-and-reverse.md) |
| Template/Form | closed safe template value, escaping, validation, model field allowlist projection·공통 재사용 Definition과 비저장 입력, PasswordInput·명시적 Char 공백 정책·pure 문자열 정규화·IR보다 좁은 입력 길이·입력 진단 비공개, Select choices·NullBooleanSelect·Textarea·DateInput·TimeInput·NumberInput(Float step=any·Decimal 선언 scale)·UTC DateTimeInput과 명시적 빈 입력 정책 | Decimal 원문 precision·scale 검사와 손실 없는 초기값 표시; 제공한 initial과 제출의 길이/정밀도 제약 분리·Admin snapshot 일치/수정 저장; UUID 별칭 입력·canonical 초기값·값 기준 변경 감지; JSON 원문·빈 값·exact 숫자 기반 변경 감지; bound Form.WithErrors의 post-clean 진단·cleaned data 소유권; 원래 제출·모델 candidate·명시적 scalar clean 변경/저장 입력·typed instance 준비와 collection/command 분리·명시적 scalar/collection 저장 조정·BoundForm의 typed 준비/Helpdesk 저장 연결·typed forward 관계에서 기본 saver 유도/모델 결합 검사·pure model validator·unique→제외 재계산→constraint의 읽기 검증; Formset의 prefix/management·bounded 행 생성·빈 추가 행·삭제/정렬·전체 진단/선택과 typed InstanceSet의 서버 PK 집합·공통 모델 후보·한 번의 검증·scalar/collection 준비를 구현하고 native/소유권/race를 확인; Helpdesk HTML의 여러 행 scalar/collection·삭제 정책·감사 기록 원자 저장을 연결; unique field/복합 제약의 여러 행 cleaned tuple 검사·행/전체 진단·typed/core cleaned 제외를 연결; canonical project FK·서버 부모와 current 자식의 InlineSpec/InlineSet·hidden 부모 위조 거부·pending parent의 key 연결·nullable/cross-app/OneToOne·형제 unique를 구현하고 Helpdesk HTTP와 새 부모/자식의 양 DB 저장·지연 준비·rollback을 검증; 조회 전용 기존 행의 서버 initial·형제 unique를 보존하고 일반 clean/typed 쓰기 준비를 차단하며 새 행/명시적 삭제를 분리; Admin의 권한별 inline HTML·새 부모/자식 합성 callback과 Helpdesk 원자 저장/audit·오류 재표시를 연결; 권한별 비활성 빈 행과 외부 script의 미저장 행 추가/제거·min/max·원래 입력/오류 anchor 보존을 연결하고 실제 브라우저/SQLite 저장을 검증; FileField의 Form/Formset 바인딩·multipart 수명 기반과 ImageField의 context 기반 내용 디코딩·픽셀/프레임 한도·검증 metadata를 구현; Admin 파일 UI·모델 File/ImageField의 이름 후보/업로드 분리·크기 파생과 typed SaveFiles를 연결; File/Image choices의 Select·명시적 저장 이미지 검사·default/빈 값·형제 unique와 게시 없는 typed 준비를 연결하고 별도 영향 normal/race·양 DB/세 backend를 검증하고 `e824fdd7`의 Hosted web에 통합; 일반 ModelFormSet의 changed/new/deleted SavePlan·mutable 지연 저장·collection 사전 검사·행별 실패 결과와 여러 행 SaveFiles를 연결하고 Helpdesk Admin report가 같은 계획에서 기존 admission/audit를 유지; storage alias·인가된 파일 streaming과 S3/서명 다운로드를 연결하고 추가 provider는 미완료; 선택한 scalar와 명시적 int64 ModelChoice/ModelMultipleChoice snapshot 입력을 편집; 다중 선택은 unique key 목록·raw membership 변경 감지·빈 optional 목록을 보존; arbitrary callable/attribute 실행 없음 | [등록 필터와 Helpdesk의 로컬 검증](TEST_EVIDENCE.md#t1-등록-필터와-helpdesk-집계-표시), [Admin 필드 목록과 결합의 로컬 검증](TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록), [결측값과 집계 화면의 로컬 검증](TEST_EVIDENCE.md#t1-템플릿-대체값과-helpdesk-집계), [지역 변수와 부분 템플릿의 로컬 검증](TEST_EVIDENCE.md#t1-지역-변수와-부분-템플릿의-입력), [templates](../../templates/), [forms](../../forms/), [파일 입력](../../uploads/README.md) · [Helpdesk 화면의 엔진 수명](TEST_EVIDENCE.md#t1-helpdesk-화면의-템플릿-수명) · [등록 태그와 페이지 이동](TEST_EVIDENCE.md#t1-등록-태그와-helpdesk-페이지-이동) · [firstof와 티켓 폼 오류](TEST_EVIDENCE.md#t1-firstof의-선택과-helpdesk-폼-오류) · [소스 우선순위와 Article Admin](TEST_EVIDENCE.md#t1-순서가-있는-템플릿-소스와-article-admin) · [템플릿 반복 순서와 부모 반복문 main 검증](TEST_EVIDENCE.md#t1-반복-순번과-중첩-범위의-main-통합) · [지역 변수와 부분 템플릿의 입력 main 검증](TEST_EVIDENCE.md#t1-지역-변수와-부분-템플릿의-main-통합) · [결측값과 Helpdesk 집계의 대체 문구 main 검증](TEST_EVIDENCE.md#t1-결측값과-집계-화면의-main-통합) · [Admin 변경 이력의 필드 목록 main 검증](TEST_EVIDENCE.md#t1-admin-변경-이력의-필드-목록-main-통합) · [Go 필터 등록과 앱별 엔진 사용 검증 main 검증](TEST_EVIDENCE.md#t1-go-필터-등록과-앱별-사용의-main-통합) · [Go 확장 태그와 집계 페이지 이동 main 검증](TEST_EVIDENCE.md#t1-등록-태그와-집계-페이지-이동의-main-통합) · [폼 오류의 템플릿 대체값 main 검증](TEST_EVIDENCE.md#t1-firstof와-폼-오류의-main-통합) |
| Admin | active staff admission·선택적 추가 permission, registry, permission, CRUD/history/action/command composition, 기존 객체 없이 실행하는 collection command와 독립 Form·복수 권한·명시적 RelatedChoices와 저장 직전 재검증·생성/변경/무변경 결과, typed InstanceSet을 전달하는 생성 전용 collection formset·현재 choice/CSRF·행 진단/입력 보존·commit 뒤 결과 개수/ID 확인과 명시적 전체 HTML 출력 예산, 생성 전용 form·생성/수정의 명시적 read-only post-clean callback·현재 Snapshot의 PK/revision 후보·revision 제출 조건·현재 actor를 받는 read callback, 기존 객체 snapshot의 명시적 ReadOnlyFields·read-only 등록, choices 표시명과 기존 값 보존·nullable Boolean의 세 상태·날짜·시간·Float·exact Decimal·Binary base64·UUID·JSON·Email 입력과 Char/Email/URL/Slug/File/Image/Text/JSON 검색; 부모/inline/명령의 FileInput·ClearableFileInput과 bounded multipart 전송 | view 또는 change 조회·view-only 상세(관계 ID 표시, 선택 catalog 조회 없음); 확인된 입력 거부의 field/non-field 재표시와 일반 원문 보존·password/file value 재표시 금지·파일 재선택 안내; multipart 전 read-only admission·CSRF/현재 권한·요청 수명과 오류/임시 정리; 모델 FileField의 기존/빈 이름·새 업로드·clear와 저장 callback을 실제 HTTP로 연결; 명령/비저장 ImageField의 accept·내용 오류/재선택·I/O 실패 구분과 filesystem/memory/S3의 원문 게시를 연결; File/Image choices의 Select·현재 권한/CSRF 뒤 검사·업로드 part 거부를 연결; 모델 ImageField의 검증 크기·서버 initial/Snapshot 일치·변경 목록/저장 callback과 위조 크기 POST 거부를 연결; 선택한 model field만 편집; RelatedChoices의 action별 명시적 권한·요청 snapshot·단일/다중 집합 저장 재검증, SelectMultiple·거부된 원문 보존과 PROTECT 화면 지원; 모든 relation UI의 일반화를 뜻하지 않음 | [admin](../../admin/) |
| JSON API | 같은 scalar/presence·byte 정책과 parameter를 소유하는 typed header·Endpoint 입력 결합·Identity If-Revision; 같은 Body의 typed 배열·shared named item·전체/항목 예산·개수와 bounded indexed 진단, Helpdesk 단건/여러 건·Article native 원자 생성; typed 경로·순서 입력 결합·명시적 업무 준비와 shared schema identity; typed endpoint의 입력/출력 타입·정확한 응답 소유권·명시적 권한/상태와 HTTP/OpenAPI 공통 준비; 같은 Spec/IR의 typed body·full/partial presence·nullable·현재 scalar/collection과 context-aware parser를 Label/ServiceReport에 연결; typed query scalar·required/default/optional·DTO 선검증과 같은 parameter schema; typed 출력 property·getter·중첩/배열/nullable·범위와 같은 JSON/schema 선언, 전체 응답 budget/context와 lazy model projection; model-derived allowlist serializer·명시적 read-only computed field와 동일 output Spec·choice 입력 enum·ManyToMany integer-list 입력/출력과 명시적 pure collection reader, bounded parser·exact numeric token·Decimal fixed-scale·Binary base64·모델 NonEditable의 자동 read-only·UUID canonical 문자열·선언된 JSONField의 임의 JSON 값과 입력/응답 nullability, PUT/PATCH, pagination/filter, authentication profile, operation·모델 기반 OpenAPI 3.1·named local schema, Article 게시·Helpdesk composition, 고정 ogen Go client 회귀 | typed 출력/query/body·endpoint/경로·배열·header·204 삭제는 `b14d0eaf`와 후속 `02f350d3`에서 전체 Hosted 통합 완료; 계산식 기반 Helpdesk 미리보기의 새 required 응답·독립 SDK·브라우저와 Helpdesk 양 DB·세 모드는 source `0ea21fa4`의 전체 Hosted 통합 완료; GDJ-0123 닫힌 건수·열린 비율·필터/페이지와 독립 SDK·브라우저는 source `97b441c6`의 전체 Hosted 통합 완료; GDJ-0124 보고서 상태·query enum·SDK/브라우저는 source `7afe56f7`의 전체 Hosted 통합 완료; Helpdesk의 optional 출력 생략·null 구분은 main `5ff58325`의 [원격 검사](TEST_EVIDENCE.md#a2-선택적-응답의-main-통합)로 수용했다. Helpdesk의 설치형 브라우저 TypeScript SDK는 main `57d75ad2`에서 [원격 HTTP·DB와 패키지](TEST_EVIDENCE.md#a2-브라우저-typescript-sdk의-main-통합)를 검증했다. Article·Helpdesk의 모델 viewset [로컬 소비자](TEST_EVIDENCE.md#a2의-모델-api-경로-등록)를 확인했다. 모델 viewset·라우터, 버전·제한·브라우저 문서와 추가 언어는 [A2 요구](../../work/0140-api-clients-and-routing.md#a2-수용-범위)에서 추적한다. Article의 v1·v2 문서와 설치한 SDK를 `3b71d79f`에서 [양 DB·Chromium·외부 Go와 TypeScript](TEST_EVIDENCE.md#a2의-버전별-문서-화면과-브라우저-클라이언트)로 확인했다. Helpdesk의 객체 범위와 두 앱의 오프라인 설치를 `8c3ba023`에서 [HTTP와 재접속한 행](TEST_EVIDENCE.md#helpdesk-문서-화면과-객체-범위)으로 확인했다. Article v2의 목록·단건 HEAD와 OPTIONS는 [설치한 SDK·브라우저와 Django 세션](TEST_EVIDENCE.md#a2-브라우저-sdk의-head와-options)에서 대조했다. Helpdesk의 [세 일정 조회](TEST_EVIDENCE.md#a2-브라우저-sdk의-날짜와-일정)는 실제 브라우저와 저장된 티켓을 확인했다. [Ticket 클라이언트](TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-필드)는 SQLite의 쓰기와 PostgreSQL의 JSONB 응답·해시를 설치한 SDK로 확인했다. [조건부 그룹 수정](TEST_EVIDENCE.md#a2-브라우저의-조건부-그룹-수정)의 정수 버전·412 응답을 두 DB의 실제 브라우저에서 대조했다; schema는 runtime parser·인가 검증의 대체가 아님 | [api](../../api/), [OpenAPI](../../api/openapi/), [typed 출력](../../api/output/README.md), [typed 입력](../../api/parameters/README.md), [serializers](../../serializers/) · [모델 라우터 main 검증](TEST_EVIDENCE.md#a2-모델-라우터의-main-통합) · [Article 생성 요청 제한 main 검증](TEST_EVIDENCE.md#a2-article-생성-요청-제한의-main-통합) · [Article API 경로 버전 main 검증](TEST_EVIDENCE.md#a2-article-경로-버전의-main-통합) · [Article v2 전체 Go SDK의 양 DB 로컬 실행](TEST_EVIDENCE.md#article-v2의-전체-go-sdk와-외부-앱) · [Article·Helpdesk API 문서 화면 main 검증](TEST_EVIDENCE.md#a2-article과-helpdesk-api-문서-화면의-main-통합) · [외부 앱의 생성기와 Go SDK 설치 main 검증](TEST_EVIDENCE.md#a2-외부-생성기와-go-sdk-설치의-main-통합) · [브라우저 SDK의 HTTP 메서드 조회 main 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-메서드-조회-main-통합) · [브라우저 SDK의 Helpdesk 일정 조회 main 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-일정-조회-main-통합) · [Identity 문서 화면의 그룹 편집](TEST_EVIDENCE.md#identity-문서-화면에서-그룹-버전으로-편집) · [브라우저 SDK의 Ticket 모델 읽기·쓰기 main 검증](TEST_EVIDENCE.md#a2-브라우저-sdk의-ticket-모델-main-통합) · [Identity 그룹의 조건부 편집 main 검증](TEST_EVIDENCE.md#a2-identity-그룹-조건부-편집의-main-통합) |
| Auth/session | 선택 모델의 credential·직접/그룹 권한, Session/CSRF·injected Bearer, login/logout과 LastLogin·세션 회전/폐기, 계정·catalog의 권한/revision 검사와 감사, 비밀번호 생성·변경·사용 불가 설정·명시적 메일 reset, Admin/Form·관리 JSON/OpenAPI | 새 앱의 양 DB 브라우저 흐름, 채운 DB의 계정 전환·실패 복구, 일반 Catalog의 그룹 권한 쓰기와 중간 행 생성을 확인했다. I1의 플랫폼별 직접 실행은 요구표를 따른다. 추가 key 타입은 S1, token 발급·JWT·OAuth/OIDC는 I2에서 추적한다. [I1 요구와 검증](../../work/0138-custom-account-lifecycle.md#요구와-실제-소비자) | [auth](../../auth/) · [sessions](../../sessions/) · [선택 계정 runtime](../../identity/model/runtime.go) |
| Storage | context 기반 Save/Open/Stat/Delete·상대 이름·본문/이름/시도 한도, os.Root와 private staging·완성 후 no-overwrite 게시, 독립 Memory backend의 내용/파일/동시 저장 한도와 삭제 후 reader 수명, 요청 업로드의 명시적 소비·불변 application alias·선택적 URL capability·동일 opened-handle metadata와 SeekableReader, 저장 이미지의 독립 reader/내용 검사·canonical typed 크기 갱신, S3 conditional PUT/full checksum·version 고정 reader·명시적 서명 URL | 로컬 파일/별도 인스턴스·프로세스/HTTP 수명 검증; 게시와 cleanup/불확실을 구분; 모델 File/ImageField·크기/SaveFiles와 DB 참조 연계·부분 게시/DB rollback 보존을 양 DB 생성 소비자로 검증; filesystem/memory 양쪽의 실제 로그인·업로드·인가된 FileResponse/Range/conditional과 모델 소유권 조회를 연결; 저장 이미지 갱신은 양 DB/양 backend의 명시적 저장·rollback·재개방과 관련 race로 검증; Memory·Range/conditional·이미지 폼/모델은 `4793382d`의 Hosted full 통합 완료; 저장 이미지 검사와 BMP/DIB·전체 주 페이지 TIFF·APNG의 별도 기본 이미지·WebP의 실제 bitstream 크기/alpha와 모든 frame을 Form/Admin·양 DB 저장/재검사에 연결하고 이후 별도 normal/race/fuzz 검증; 이 이미지 변경은 `bcc7b76a`의 Hosted full에서 누적 통합 완료; S3는 고정 MinIO의 실제 조건부 게시/서명/독립 수명과 양 DB의 생성 모델·Form/Admin·관련 race로 검증하고 `ac4c40d5`의 Hosted web 필수 owner와 집계까지 통합 완료; BigTIFF의 64-bit IFD/값·양 byte order·전체 주 페이지와 동일 예산을 Form/Admin·양 DB/세 backend에 연결하고 별도 normal/race/fuzz·고정 LibTIFF·실패 대조를 검증, `8d89ec28`의 Hosted web 필수 owner·집계와 세 mode service receipt/source 결합까지 완료; AWS 운영 account·추가 provider·multipart 저장·자동 회수는 미완료 | [storage](../../storage/README.md) |
| Mail | 불변 Address/Message·MIME plain/HTML·첨부·Bcc envelope, 크기/수신자 한도, context/timeout·검증된 STARTTLS/implicit TLS·명시적 plaintext·SMTPUTF8·AUTH PLAIN·접수/거절/unknown 구분, bounded Memory backend | 영향 normal/race/CGO=0·실제 loopback SMTP·독립 Django MIME 기준과 의존성 PostgreSQL 회귀 완료; reset request service의 수신자 선택/전달 연결과 영향 검증 완료; 공개 reset Form/API·동일 응답/내부 오류 보고·독립 client까지 영향 검증 완료; 운영 provider·다른 Django mail backend는 미완료 | [mail](../../mail/), [ADR-0078](../adr/0078-mail-message-ownership-and-delivery.md) |
| Durable system state | explicit provision/open, permission CAS와 session 폐기, cooperative application/relation transaction | 비협력 writer·자동 policy/key 전파 미지원 | [systemstate](../../systemstate/) · [독립 네이티브 소스 검증 main 검증](TEST_EVIDENCE.md#긴-체크아웃의-네이티브-소스-검증-main-통합) |
| 개발 예제 | Article 및 Category–Ticket Helpdesk의 Form/Admin/API·관계·기존 DB 권한 갱신, Label의 명시적 조회 후 생성·ServiceReport의 티켓별 upsert·여러 티켓의 native bulk 생성/수정·Admin close/reopen·부모 transaction audit와 독립 client, Category eager JOIN·라벨 일괄 prefetch 상세와 Ticket.labels 전체 집합 편집, priority·resolution·due_at·reviewed·service_on·service_at·elapsed·effort·expected_cost·external_reference·external_payload·서버 소유 external_payload_digest 추가와 priority choices/표시명 변경 및 expected_cost 한도 확장 migration, nullable Boolean·Date·Time·Duration·Float·Decimal·UUID·JSON의 Form/Admin·PUT/PATCH와 external_payload 전체/source 경로 검색 | 전체 범용 Helpdesk 기능이나 별도 모듈 배포 검증 아님; 환경별 실행은 TEST_EVIDENCE 참조 | [examples](../../examples/) |

## 계약과 증거

GDJ-0102는 Blank 입력 정책·metadata-only migration, 모델 candidate·pure model validator·단계별 DB 후처리를 구현했다.
기본 User 생성/수정, Group/Permission과 Helpdesk의 Ticket/Label/ServiceReport/TicketLabel은 명시적 읽기 검증과
최종 저장 검사를 구분한다. 현재 인가·row/revision·관계 scope와 오류/cleanup 소유권을 영향 세 mode·실제 양 DB·독립 생성 소비자에서 검증했다.
고정 Django의 입력/DB 사례와 명시적 차이는 [ADR-0080](../adr/0080-model-blank-policy-and-form-post-clean.md)을 따른다.
후속 model clean의 명시적 scalar 변경과 제외 필드 저장 입력·Admin 연결을 구현하고 영향 세 mode·실제 양 DB·5개 부정 대조를 완료했다.
Generated descriptor와 ORM의 typed 값 준비·Form instance 연결을 구현하고 영향 세 mode·양 DB·생성 drift·7개 부정 대조를 완료했다. clean/typed 준비 source `1b2fc492`의 Hosted 전체 62 jobs·8 owners·새 capture 결합까지 완료했다.
선택 collection의 명시적 adapter와 scalar 저장 조정·deferred 관계 저장을 구현하고 영향 세 mode·양 DB·6개 부정 대조를 완료했다. Admin의 BoundForm 전달과 Helpdesk Ticket의 실제 저장 adapter 연결을 구현했다. Typed forward binding의 기본 collection saver와 모델/field 결합 검사를 실제 Helpdesk·교차 앱 생성 소비자에 연결하고 영향 세 mode/양 DB·4개 부정 대조를 확인했다. 전체 ModelForm 저장 자동화·나머지 제품 adapter 확대는 남아 있다. 저장 조정/제품 연결을 포함한 `f5b0020f`의 Hosted full `36397837881`은 62 jobs/8 owners·새 capture 결합까지 완료했다. 이후 기본 saver·cache·initial을 포함한 `cb76b165`의 Hosted full `36504649962`도 62 jobs/8 owners·새 capture의 Git source 결합을 완료했다. 이후 Formset 변경에는 전이하지 않는다. 기존 initial과 제출 제약 분리·Admin 스냅샷/Decimal 표시·실제 수정 저장은 native·영향 normal/관련 race·양 DB·세 부정 대조를 확인했다. [모델 Form 사용법](../../forms/model/README.md)을 따른다.

GDJ-0101은 EmailField의 별도 IR kind, 문자열 저장·typed/dynamic/관계 query, Form/serializer·EmailInput,
기본 User migration·Admin/API와 독립 client를 연결했다. 기존 이메일 데이터는 재작성하지 않으며 입력 검증과 저장을 구분한다.
Char/Email만 바꾸는 migration은 다른 저장 속성이 동일한 경우에 한해 명시적 capability와 기존 history/revision fence를 사용한다.
영향 normal/race/CGO=0·양 DB·독립 client·actual process 검증을 완료했다. 해당 구현과 선행 lifecycle을 포함한 source `ea2867f4`는 Hosted 전체 62 jobs·8 owners와 새 capture 결합을 확인했다. 이후 Blank/ModelForm 변경에 결과를 전이하지 않는다. [ADR-0079](../adr/0079-email-fields-and-input-semantics.md)를 따른다.

GDJ-0098의 CASCADE 선언·생성 metadata/project wire·historical 정책 변경·자동 계획과 durable prefix 재개를 구현했다.
양 DB의 deferred native FK·정책 변경/역방향·catalog drift와 SQLite remake의 행·sequence·다른 제약 보존도 구현했다.
공통 ORM의 recursive collector·transitive generated fingerprint도 구현했다. 중복 경로·순환은 model+PK로 한 번 처리하며,
도달한 모든 PROTECT 검사 뒤 SET_NULL·exact-key 삭제를 같은 transaction에서 실행한다. TicketLabel의 migration·scoped Form/Admin/API/OpenAPI/client와 두 endpoint의 권한·Category·pair uniqueness를 연결했다.
Label/Ticket 삭제의 링크 CASCADE·ServiceReport PROTECT를 소비자에서 검증했으며, 복수 API 권한·검색 없는 Admin도 지원한다.
Source `01b67211a083c507d5e69c6be26702439aada559`의 Hosted 전체 통합을 완료했다. GDJ-0099와 credential/session 기반을 포함하며, 이후 다중 사용자 구현의 검증으로 전이하지 않는다.
GDJ-0099는 독립 ManyToMany 기준과 명시한 non-null tuple의 native conflict insert를 연결했다.
Columnless 선언·normalized IR·자동 storage projection·generated metadata/descriptor·binding과 bounded project wire를 구현했다.
명시적 through의 historical Add/Remove/Rename·reverse·자동 계획과 양 DB의 metadata migration을 연결했다.
기존 nullable/nonunique/payload 연결의 행·sequence·catalog를 보존하며 선언 변경과 retained binding에 capability 검사를 적용한다.
자동 intermediary의 Create/Add/Remove/Rename·reverse와 raw CreateModel의 columnless 선언도 연결했다.
연결 PK·sequence·물리 identity를 유지하고 managed constraint 이름을 변경하며, storage 참조의 생성/제거 순서와 전체 transient inventory를 검증한다.
공통 root collection runtime·generated forward/reverse manager의 add/remove/clear/set와 같은 AST의 기본 컬렉션 조회·명시적 Distinct를 연결했다.
Nullable/nonunique through·retained ID/payload·self symmetry, incoming 정책·취소·unknown outcome과 cache 소유권을 처리한다.
통합 model facade의 collection 접근자·명시적 UsingSession/InSession과 native session lifetime 검사를 연결했다.
Outer transaction 소유권과 callback 종료 후 cache/model/view 사용 거부를 유지한다.
일반 mixed 관계 조건의 filter scope·부정 EXISTS·manager core filter를 연결했다.
ManyToMany direct/nested/filtered prefetch와 단일 관계 prefetch·root eager의 직접 조합을 구현했다.
Owner별 slice의 named snapshot과 runtime/generated API·전체 owner 집합 조회를 연결했다.
Custom single target query와 빌린 session/root backend의 native batch 실행·공통 graph/generated materialized streaming을 연결했다.
양 DB·race·CGO=0 영향 checkpoint와 최종 backend 행 검증 보완을 확인했다.
Ticket Form/Admin·API/OpenAPI·독립 generated client의 컬렉션 편집을 연결했다.
Scalar와 전체 원하는 집합을 같은 transaction에서 저장하며 권한·CSRF·Category·실패/취소·두 runtime 경쟁·재시작을
양 DB normal/race/CGO=0 영향 범위에서 확인했다. GDJ-0099 Hosted 전체 통합을 완료했다.
실행한 환경과 source는 [TEST_EVIDENCE](TEST_EVIDENCE.md)를 따른다.

Machine contract/provenance/status는 [conformance/contracts](../../conformance/contracts/)가 소유한다.
Reference-only MIG-075..086은 미등록 진단 reference이며 제품 passing으로 세지 않는다.
Django와 다른 결과는 [DEVIATIONS](../DEVIATIONS.md)에 제한된 차이로 기록한다.

GDJ-0057의 `0b8235c`는 전체 통합, GDJ-0058의 `aca9115`는 관련 ORM scope를 검증했다.
과거 결과와 합쳐 PASS로 표시하지 않으며 Quick feedback, 관련 backend 검증과 전체 platform 검증은 각각 자신의 범위만 증명한다.

Realtime, MySQL/MariaDB/Oracle, GIS/i18n/contrib와 넓은 ORM/Form/Admin/API는 [장기 범위](../CAPABILITY_CATALOG.md)이며
현재 지원 항목이 아니다.
