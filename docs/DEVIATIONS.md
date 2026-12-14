# 의도적 호환 차이 원장

계약과 허용한 차이의 의미를 보존한다. 아래 Verified 기록은 각 항목이 인용하는 source·환경의 증거이며 현재 개발 변경의
전체 PASS를 뜻하지 않는다. 현재 실행 결과는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)에 기록한다.

이 문서는 Django reference contract와 다른 GoDj 동작을 의도적으로 수용한 경우의 정본입니다. 단순 mismatch, 미구현, bug, 환경 drift를 deviation으로 바꾸어 테스트를 녹색으로 만들면 안 됩니다.

## 승인 절차

1. Differential mismatch를 `GoDj bug`, `scenario bug`, `Django bug`, `environment drift`, `deviation candidate`로 먼저 분류합니다.
2. 사용자에게 보이는 차이, 대안, migration 비용, backend별 영향, 보안·성능 영향과 계약 ID 또는 독립 관측 사례를 기록합니다. 새 상한은 [제한의 근거와 책임](DEVELOPMENT_CRITERIA.md#제한의-근거와-책임)을 따릅니다.
3. 공개 동작·데이터·오류·transaction 의미를 바꾸는 제안은 관련 ADR에 `Proposed`로 구분합니다. 기존 ADR을 보완할 때도 추가 제안의 상태와 날짜를 따로 표시합니다.
4. 리뷰와 필요한 사용자 결정을 거쳐 채택한 이유를 남긴 뒤 `Accepted`로 표시합니다. 기존 ADR의 채택, 구현 완료, CI 성공으로 새 정책의 채택을 갈음하지 않습니다.
5. 등록된 계약은 manifest의 상태를 `deviation`으로 바꾸고 GoDj 고유 expected test를 추가합니다. 별도 관측도 허용한 차이만 분리하며 비교 대상과 실패 검사를 보존합니다.
6. 대체되면 원래 기록을 지우지 않고 `Superseded`와 후속 ID를 연결합니다. Django 동작으로 복귀하면 새 차이를 만들지 않고 복귀 근거와 대조 검사를 연결합니다.

## 상태

설계 판단과 실행 근거를 구분합니다. 실험이나 구현이 먼저 진행돼도 설계의 채택 여부는 별도로 남깁니다.

- `Proposed`: 차이를 검토 중이며 compatibility pass로 계산하지 않음
- `Experimental`: 대안을 비교하는 임시 동작이나 수치. 적용 범위와 재평가 조건을 남기며 제품 기본값으로 간주하지 않음
- `Accepted`: 의도적인 제품 결정으로 승인됨
- `Implemented`: 현재 checkout에 다른 동작이 구현됨
- `Verified`: deviation 전용 expected test가 기록된 환경에서 통과함
- `Superseded`: 새 deviation 또는 원래 Django 동작으로 대체됨

## 기록 형식

```markdown
## DEV-NNNN — 제목

- Status: Proposed
- Date:
- Contracts:
- Reference profile/backend:
- Related ADR/work/evidence:

### Django의 관찰 가능 동작
### GoDj에서 제안/채택한 동작
### 이유와 고려한 대안
### 제한의 근거·단위·적용 범위와 결정 주체 (해당하는 경우)
### 사용자·데이터·migration 영향
### backend/concurrency/security 영향
### 구현과 검증 조건
### 복귀 또는 supersede 조건
```

## 원장

## DEV-0028 — 문자열 반복과 채움의 결과 크기

- 상태는 **Superseded**다. 2026-12-14에 공통 결과 상한을 없애고 [같은 입력을 양쪽에서 대조](../conformance/runners/django/related_expression_reference/README.md)한다.
- [2026-12-13의 구현](https://github.com/progresshans/godj/pull/75)은 독립 관측의 `expansion_control`을 동등성 집계에서 분리했다.
- [Django 6.1 기준](../conformance/runners/django/related_expression_reference/)에서 SQLite와 PostgreSQL은 `a`를 1,048,577회 반복하거나 `a`로 같은 폭까지 양쪽 중 한 방향을 채운 결과를 허용했다.
- 당시 GoDj는 `Repeat`·`LPad`·`RPad` 각각의 행별 결과를 UTF-8 1,048,576바이트로 제한했다. 초과 시 SQLite는 `CategoryField`·`CodeInvalidValue`, PostgreSQL은 SQLSTATE `22003`을 반환했다.

표시용 문자열 한 번의 확장을 제한하려고 선택한 수치였다. 정상 조회와 쓰기도 막았고 여러 행의 총비용은 제한하지 못했다.
이전 상수 `query.MaximumTextExpansionBytes`는 제거했다. 외부 입력의 허용량을 이 값에 의존한 앱은 사용 목적에 맞는 검사를 직접 지정한다.
저장 형식과 스키마는 그대로다. [현재 설계와 대안](adr/0090-query-update-and-scalar-expressions.md#문자열-반복과-채움) · [실행 근거](status/TEST_EVIDENCE.md#조회-문자열의-크기와-이름)

## DEV-0027 — 실패한 개발 서버 후보와 이전 앱의 유지

- 상태: 구현됨; 독립 Django 관측과 현재 source의 전체 비교는 미완료
- 날짜: 2026-10-23
- 범위: [개발 관측 입력](../conformance/runners/django/development_reference/input.json)의 `source_failure` 한 사례
- 기준: Django 6.1 commit `fe0a859f537d4238cf49fca39073513206f83122`의 공개 `runserver`
- 관련: [ADR-0042](adr/0042-project-linked-runserver-and-article-development-loop.md), [C1](../work/0137-project-core-startup.md), [Evidence](status/TEST_EVIDENCE.md)

GoDj는 변경된 source의 build·generated bundle·startup·시작 후 source 검사를 통과한 후보만 게시한다.
실패한 후보를 준비하는 동안 이전 정상 앱은 계속 요청을 받는다. 고정 Django의 autoreload는 새 Python child가
수정된 모듈을 import하는 경로를 독립 관측하며, 잘못된 source 뒤 이전 process의 HTTP 응답 유지 여부를 비교한다.
수용한 차이는 이 한 입력에서 GoDj의 `previous_still_serving=true`, Django의 `false`뿐이다.
다른 값·입력·DB 효과를 포괄적으로 면제하지 않으며 실제 결과가 다르면 관측과 구현을 다시 확인한다.

이 결정은 컴파일과 후보 준비가 필요한 Go에서 동작하던 앱을 build 실패 때문에 중단하지 않기 위한 것이다.
먼저 기존 앱을 종료하는 대안은 선택하지 않았다. 모델·DB·migration 저장 형식은 바꾸지 않고, 후보 실패가 생성·migration을
자동 수행하지 않게 한다. 이미 받은 요청의 저장과 resource 정리는 Go의 native process/DB 검사로 별도 확인한다.
이전 앱과 호환되지 않는 migration의 운영 안전성이나 임의의 source 오류에서 DB schema 호환성까지 보장하지 않는다.
Upstream reload 동작이나 GoDj의 게시 정책이 바뀌면 해당 입력·비교기·ADR을 함께 재검토한다.

## DEV-0026 — 명명 조회의 예약 이름과 식별자 경계

- 상태: 구현됨; 독립 비교·환경별 검증은 진행 중이며 parity나 Verified로 계산하지 않음
- 날짜: 2026-10-21
- 기준: 고정 Django 6.1의 [77개 annotation 관측](../conformance/runners/django/annotation_reference/)
- 범위: `projection_excluded_field_shadow`, `alias_name_1`, `alias_name_part__name` 세 사례만
- 관련: [ADR-0090](adr/0090-query-update-and-scalar-expressions.md#명명된-scalar-참조), [GDJ-0134](../work/0134-named-query-annotations.md), [Evidence](status/TEST_EVIDENCE.md)

Django는 projection에서 빠진 원 필드 이름을 annotation으로 다시 사용하거나 `1`, `part__name`을 선택 이름으로
사용할 수 있다. GoDj는 원 source의 field·column 이름을 projection 이후에도 예약하고
`__`를 relation 경로 구분자로 남긴다. Project binding이 있는 query의
forward/reverse/ManyToMany accessor도 예약한다. 이 세 입력은 I/O 전 `invalid_plan`이다.

2026-12-14에 이름당 128바이트와 ASCII 제약을 해제했다. [논리 이름](adr/0090-query-update-and-scalar-expressions.md#명명된-scalar-참조)은
유니코드 문자 또는 밑줄로 시작하며 이후 십진 숫자도 쓸 수 있다. 위 세 사례와 조회 간 참조 검사는 유지한다.

선택 순서에 따라 원 필드와 명명 값의 문자열 해석이 바뀌는 대안보다, 별도의 `NamedRow.Value`와 소유된 column을
일관되게 구분하는 의미를 채택했다. 이름은 SQL alias와 다른 identity이며 같은 문자열로 foreign branch를 승인하지 않는다.
기존 저장 형식이나 행을 migration하지 않는다. 결과·오류의 차이는 양 DB에서 정확한 사례별로 비교하며 모든 이름 오류를
포괄적으로 면제하지 않는다. 원 필드 이름의 가림이나 더 넓은 문자열 이름을 지원하게 되면 binding·projection·관계 해석과
이 세 selector를 함께 재검토한다.

## DEV-0025 — Date와 Time 산술의 일관된 결과 도메인

- 상태: 검증됨 — source `c12b5c0f`의 양 DB·세 mode 독립 관측·생성 소비자·제품 실행과 전체 통합 완료
- 날짜: 2026-10-18
- 기준: Django 6.1 commit `fe0a859f537d4238cf49fca39073513206f83122`, Python 3.14.3·SQLite/PostgreSQL 17.10
- 범위: [GDJ-0132](../work/0132-calendar-arithmetic-and-service-schedule-preview.md), [ADR-0090](adr/0090-query-update-and-scalar-expressions.md#date와-time-산술), [독립 observer](../conformance/runners/django/calendar_extraction_reference/)

GoDj는 Date를 UTC 자정으로 놓은 DateTime 이동, Date/DateTime 사이의 Duration 차이, 하루를 주기로 도는 Time 이동과
두 Time의 선형 Duration 차이를 명시적인 타입 계약으로 제공한다. Date 이동에서 시계 성분을 버리거나 Time 이동을
NULL로 바꾸지 않는다. PostgreSQL의 session timezone이 계산 결과나 UTC instant의 의미를 바꾸지 않는다.

고정 upstream의 독립 양 DB 관측과 제품 소비자에서 확인한 차이는 다음과 같다.
SQLite의 Date±Duration은 날짜 수준으로 계산되고, Date/DateTime의 혼합 뺄셈은 날짜 문자열의 숫자 변환 차이를
microseconds로 해석할 수 있다. Time±Duration은 NULL을 반환한다. PostgreSQL의 Date±Duration은 naive timestamp를
돌려주며, 기존 Duration 배율은 native interval 경계에서 먼저 반올림한다. GoDj의 분수 이동은 원 시각과 합한 뒤
한 번 반올림한다. `24:00 + 0`의 정규화나 범위 밖 날짜의 변환 결과와 달리 GoDj는 실제 입력의 전체 모델 범위를 먼저 검사한다.

23개 새 비교는 이러한 가족 전체를 면제하지 않는다. 각 사례의 전체 결과·정확한 native type/value/aware·SQL·parameter·
변환/실패 단계와 저장 보존을 닫힌 기대 기록에 대조하고, 변조한 기록을 거부한다. 기존 95개 비교를 그대로 유지한다.
예상과 실제가 다르면 upstream 원본과 제품 의미를 다시 분석하며 일치 판정을 넓혀 통과시키지 않는다.
기대 fixture는 Python 표준 라이브러리로 재생성 가능하고 관측의 입력으로 사용하지 않는다.

모델 저장 형식이나 기존 유효 데이터를 migration하지 않는다. 새로운 산술의 사용자 의미와 오류 시점만 추가하며
원본·중간 범위 검사, 선택되지 않은 CASE/FILTER의 지연 실행, query/UPDATE 원자성과 부분 결과 거부를 유지한다.
Backend 차이를 그대로 API에 노출하는 대안은 같은 typed 결과가 NULL·정수·naive timestamp로 바뀌므로 채택하지 않는다.
Upstream 버전이나 모델 시간 정책이 바뀌면 원 관측·명시 기대·소비자 계약을 함께 재검토한다.
같은 source의 양 DB 생성 소비자·독립 native 비교·Helpdesk·client·브라우저와 전체 플랫폼을 검증했다.
실제 결과와 원본은 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)에 기록하며 이 사례를 등록 conformance 전체의 parity로 합산하지 않는다.

## DEV-0024 — 기간 배율의 정확한 중간값과 최종 반올림

- 상태: 검증됨 — source `c12b5c0f`의 양 DB·세 mode 독립 관측·생성 소비자·제품 실행과 전체 통합 완료
- 날짜: 2026-10-18
- 기준: Django 6.1·Python 3.14.3·psycopg 3.3.6의 [독립 temporal observer](../conformance/runners/django/temporal_expression_reference/), SQLite/PostgreSQL 17.10
- 범위: [GDJ-0131](../work/0131-duration-scaling-and-label-time-preview.md), [ADR-0090](adr/0090-query-update-and-scalar-expressions.md#기간-배율과-중간-정밀도). Source·환경별 실행은 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)가 소유하며 기존 등록 conformance 완료 수를 변경하지 않는다.

GoDj는 Duration과 정수·Decimal의 정확한 값, Float의 실제 binary64 값으로 분수 microseconds를 계산한다.
선택된 결과·CASE·비교·정렬·그룹·집계와 후속 산술은 분수를 유지하고 최종 Duration 읽기/쓰기에서 half-even으로
반올림한다. DateTime 이동은 정수 epoch와 분수 기간의 합을 반올림하며, 기간 사이의 비율은 정확한 나눗셈 결과를
마지막에 finite binary64로 변환한다. 이것은 고정 Django의 backend별 산술을 그대로 재현하는 정책과 다르다.

독립 관측에서 확인한 차이와 새 비교 코드가 요구하는 결과는 아래와 같다. 값이 다른 사례는 parity로 집계하지 않는다.

| 관측 사례 | Django SQLite | Django PostgreSQL | GoDj 계약 |
|---|---|---|---|
| `scale_divide_restore`의 1µs ÷ 3 × 3 | 최종 1µs | INTERVAL 단계에서 반올림되어 최종 0µs | 중간 분수를 유지해 1µs |
| `scale_float_tie`의 5µs × Float 0.1 | native REAL 0.5, 최종 0µs | native INTERVAL 0µs | binary64 0.1의 정확한 값이 만든 0.5µs 초과 결과를 1µs로 반올림 |
| `fraction_sum`의 두 1µs ÷ 2 합계 | 최종 1µs | 각 INTERVAL이 0µs이므로 합계 0µs | 두 분수를 합친 뒤 최종 1µs |
| `fraction_shift`의 기준 시각 .000001 + 1µs ÷ 2 | NULL | .000001 | 정확한 합 .0000015를 .000002로 반올림 |
| `duration_ratio`의 1µs ÷ 2µs | INTEGER 나눗셈으로 0 | interval/interval 연산자가 없어 SQLSTATE `42883` | 무차원 Float 0.5 |

위 사례에서도 NULL·행 순서·원래 parameter 타입과 값·SQL replay·변환 단계·저장 보존을 그대로 확인한다.
`scale_decimal_tie`의 Decimal 0.1은 정확히 0.5µs이므로 양 구현의 최종 0µs를 요구한다.
`fraction_distinct_sum`은 동일한 분수 기여를 DISTINCT로 하나만 남겨 최종 0µs를 요구하며,
그 native 중간값이 SQLite REAL 0.5와 PostgreSQL INTERVAL 0이라는 사실도 보존한다.
0 divisor의 native 오류를 성공으로 바꾸거나 이 목록 밖의 값 차이를 허용하는 wildcard 비교는 추가하지 않는다.
새 비교는 [닫힌 native/변환 검사](../codegen/consumertest/testdata/temporalexpression/duration_scaling_reference_test.go)가 소유한다.

중간값마다 반올림하는 대안은 나눗셈 뒤 복원이나 작은 기여의 합을 잃고, 모든 숫자를 Float으로 바꾸는 대안은 큰 정수와
Decimal의 원래 값을 잃으므로 채택하지 않는다. 각 Duration operand와 연산 결과의 전체 모델 범위 검사는 반올림보다
먼저 수행한다. 범위 밖 값을 뒤의 0 배율·상쇄·NULL로 감추지 않으며, 조회 오류는 부분 결과를 게시하지 않고 UPDATE
오류는 statement 전체를 되돌린다. 실제 선택되지 않은 CASE와 FILTER로 제외된 기여는 기존처럼 평가하지 않는다.

기존 모델의 저장 형식과 유효한 데이터는 바꾸지 않는다. SQLite 저장의 int64 제한, PostgreSQL의 INTERVAL 표현과
query 내부의 정확한 분수 표현은 서로 다른 경계다. Native AVG만 사용하는 기존 계산의 backend 의미도 유지한다.
이 계약을 Helpdesk의 조정 시간 합계에 사용하지만 입력·조회 권한·읽기 snapshot·저장/audit 보존은 완화하지 않는다.
Upstream 산술이나 GoDj의 반올림 정책을 바꿀 때에는 양쪽의 원 관측·비교 코드·소비자 계약과 이 기록을 함께 재검토한다.

## DEV-0023 — Calendar 추출의 원본 값 검사와 불가능한 서명 거부

- 상태: source `0ce12980`에서 GDJ-0130 확장 관측·normal/race/CGO0 양 DB native 비교와 전체 플랫폼 완료
- 날짜: 2026-10-18
- 기준: Django 6.1·Python 3.14.3·psycopg 3.3.6의 [독립 calendar observer](../conformance/runners/django/calendar_extraction_reference/), SQLite/PostgreSQL 17.10
- 범위: [GDJ-0129](../work/0129-calendar-extraction-and-deadline-groups.md), [GDJ-0130](../work/0130-calendar-truncation-and-period-groups.md), [ADR-0090](adr/0090-query-update-and-scalar-expressions.md), [ADR-0091](adr/0091-grouped-results-and-having.md). Source·실행 상태는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)가 소유하며 기존 등록 conformance 완료 수를 변경하지 않는다.

Date/Time/DateTime의 모델 범위는 추출 뒤에도 유지한다. 작은 정수 결과만 검사하면 범위 밖 연도의 month나
24:00의 hour가 정상 값처럼 게시될 수 있으므로, GoDj는 실제 기여 operand 전체를 statement 안에서 검사한다.
이것은 기존 canonical 모델 도메인을 유지하는 결정이며, 불일치한 정상 값이나 아직 구현하지 않은 함수를 면제하지 않는다.

고정 Django의 독립 관측은 다음 차이를 기록한다. PostgreSQL의 연도 10000·BC·24:00은 DB가 표현할 수 있는 값이지만
현재 GoDj 모델 도메인에는 포함되지 않는다.

| 관측 사례 | Django SQLite | Django PostgreSQL | GoDj 계약 |
|---|---|---|---|
| `invalid_date_storage`, `invalid_datetime_storage` | 잘못된 날짜의 month가 NULL | 연도 10000의 month가 1 | 원본 도메인 오류로 전체 조회 거부 |
| `outside_date_storage` | 연도 0000의 year가 NULL | BC 1년의 year가 -1 | 원본 도메인 오류로 전체 조회 거부 |
| `infinite_datetime_storage` | year가 NULL | native numeric Infinity 뒤 정수 변환에서 OverflowError | 추출 전에 원본 도메인 오류로 거부 |
| `clock_24_storage` | hour가 NULL | hour가 24 | 24:00을 모델 clock으로 받아들이지 않고 거부 |

SQLite는 `query/invalid_value`와 native 원인을, PostgreSQL은 guard에서 발생한 native SQLSTATE `22007`을 보존한다.
조회에서 부분 결과를 게시하지 않고, UPDATE의 실패는 statement 전체를 되돌린다. 유효한 값이나 기존 저장 형식을
migration하지 않으며 비정규 외부 데이터를 자동 교정하지 않는다. 실제로 선택되지 않은 CASE branch와 aggregate FILTER로
제외된 operand는 평가하지 않는다. `unselected_corrupt_date`와 `filtered_corrupt_date`는 양쪽의 정상 결과를 그대로 비교한다.
반면 이미 기여한 잘못된 시각은 결과 HAVING·pagination 뒤로 숨기지 않는다.

`invalid_time_year`는 Django SQLite에서 SQL 실행 중 OperationalError, PostgreSQL에서 NotSupportedError/`0A000`이다.
GoDj의 공통 AST는 Time에 calendar part를 요구하는 불가능한 서명을 I/O 전에 `query/unsupported`로 거부하며 typed
capability는 그 조합을 제공하지 않는다. `invalid_date_hour`와 `invalid_duration_year`도 고정 Django의 expression 단계
ValueError와 GoDj의 사전 거부를 각각 검사한다. 이 항목은 Django가 지원하는 다른 Duration 추출 등을 완료로 분류하지 않는다.

Native numeric의 scale은 의미 차이가 아니다. `59.000000`과 변환된 정수 59는 정확히 대조하되 fractional 값·Infinity·
범위 초과를 반올림해 통과시키지 않는다. 원시 SQL/parameter/type·변환 단계·저장 상태를 함께 보존하며 일반 timezone/locale,
Date/Time 이동은 GDJ-0132에서 구현·별도 검증한다. GDJ-0130의 타입별 truncation은 같은 원본 도메인 검사로 구현했으며,
아래 관측기의 변환 보완을 포함한 확장 95개 사례를 source `0ce12980`에서 양 DB·세 mode로 실제 대조했다.
이전 55개 관측의 성공과 구분한 실행 근거는 TEST_EVIDENCE에 있다. 모델 도메인이나 upstream 의미를 바꾸면
독립 관측과 이 기록을 함께 재검토한다.

### Trunc를 감싼 식의 반환 타입

고정 Django의 PostgreSQL `Case`와 `Min/Max`는 안쪽 `Trunc`의 expression converter를 이어받지 않는다.
`Min(TruncWeek(Date))`와 필터가 있는 `Min(TruncMonth(Date))`는 DateField 선언에도 UTC 자정 datetime을 반환한다.
`Case`로 감싼 Date 절삭과 선택되지 않은 절삭을 포함한 Date literal도 SQL의 결과 타입에 따라 UTC 자정 datetime으로 남는다.
명시적 `tzinfo=UTC`의 `Max(TruncDay(DateTime))`와 collection `Min(TruncMonth(DateTime))`는 offset 없는 datetime을
반환한다. PostgreSQL의 `AT TIME ZONE UTC` 뒤 wall timestamp와 일치하며, SQLite는 backend의 field converter가
Date와 aware DateTime으로 변환한다. [고정 expression converter](https://github.com/django/django/blob/fe0a859f537d4238cf49fca39073513206f83122/django/db/models/expressions.py)와
[Trunc converter](https://github.com/django/django/blob/fe0a859f537d4238cf49fca39073513206f83122/django/db/models/functions/datetime.py), 실제 SQL/native 관측을 함께 확인했다.

관측기는 offset 없는 결과에 UTC를 붙이거나 이를 자체 오류로 바꾸지 않고 그대로 직렬화한다. GoDj는 모델의
Date와 UTC DateTime 결과 도메인을 유지한다. 소비자 비교는 `trunc_aggregate`, `trunc_filtered_aggregate`,
`trunc_collection`, `trunc_case_date`, `trunc_unselected_corrupt_date`, `trunc_filtered_corrupt_date`의 PostgreSQL
결과에서만 이 차이를 처리한다. SQL의 명시적 timezone과 parameter 타입/값, 원시 타입·offset 유무·정확한 값과
Date의 자정 여부, NULL·code·count·clock·전체 행 수를 먼저 대조한다. 임의 timezone, 사라진 정밀도·열·행,
다른 값이나 손상된 원본을 날짜 절삭이나 offset 보충으로 정상화하지 않는다. 이 비교 정책은 다른 사례의 불일치를 면제하지 않는다.

### 명시적 시간대의 변환 범위와 UPDATE

GDJ-0133은 이 원본 도메인 정책을 명시적인 지역 변환에도 적용한다. 원 UTC instant, 변환된 지역 civil value와
절삭 뒤 UTC instant 모두 1..9999 범위여야 한다. PostgreSQL의 범위 밖 연도에서 작은 month/year를 추출하거나
SQLite의 손상 시각에서 NULL을 얻는 동작을 유효한 모델 결과로 받아들이지 않는다. CASE/FILTER에서 실제로
선택되지 않은 operand는 기존 지연 평가를 유지한다.

지역 `TruncHour`의 SELECT는 Django의 ZoneInfo `fold=0` converter를 거치지만 SQL UPDATE 대입은 그 converter를
거치지 않는다. Django의 절삭 wall timestamp가 UTC connection에서 UTC 시각으로 저장되는 관측과 달리 GoDj는
SELECT와 UPDATE에 같은 선언된 UTC instant를 사용한다. 이를 전체 parity로 집계하지 않는다. 비교기는 원 Django
UPDATE의 native SQL·전체 저장 열·결과·원 행의 year를 먼저 확인하고, Go UPDATE의 at 값만 독립 SELECT 절삭
관측과 비교한다. 원본 UPDATE 기록을 덮어쓰거나 임의 timestamp를 정규화해 통과시키지 않는다.

모델 저장 형식과 기존 UTC 함수는 바뀌지 않는다. 조회한 절삭 값과 대입한 절삭 값이 같은 instant를 의미하도록 하는
기존 typed 계약을 유지하며, 업무 시간대의 날짜 경계에서 저장 시각이 의도와 달라지는 대안을 채택하지 않는다.
이 확장과 실패의 실제 환경별 비교는 아직 검증 중이고, 위 UTC 범위의 기존 완료 증거를 전이하지 않는다.
독립 원본과 검증 상태는 [observer](../conformance/runners/django/zoned_calendar_reference/README.md),
[GDJ-0133](../work/0133-named-timezones-and-local-deadline-calendar.md), [TEST_EVIDENCE](status/TEST_EVIDENCE.md)를 따른다.

## DEV-0022 — Temporal 계산의 정확한 범위와 평균 이동

- 상태: ADR-0090/0091의 계약 구현; source `012191bf`의 양 DB·세 mode 독립 관측/native 비교와 전체 플랫폼 통합 검증 완료
- 날짜: 2026-10-16
- 기준: Django 6.1·Python 3.14.3·psycopg 3.3.6의 [독립 temporal observer](../conformance/runners/django/temporal_expression_reference/), SQLite/PostgreSQL 17.10
- 범위: [GDJ-0128](../work/0128-temporal-expressions-and-deadline-preview.md), [ADR-0090](adr/0090-query-update-and-scalar-expressions.md), [ADR-0091](adr/0091-grouped-results-and-having.md). Source·실행 상태는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)가 소유하며 기존 등록 conformance 완료 수를 변경하지 않는다.

SQLite의 Duration 평균은 REAL이다. 고정 Django에서 nonzero 평균을 DateTime에 더하면 `mean_fractional_shift`,
`mean_integral_shift`, `mean_reverse_shift`의 시각 결과가 NULL이고 `mean_zero_shift`는 SQL 실행 중 OperationalError다.
GoDj는 평균의 fractional microseconds를 유지하며 정확한 정수 시각과 합친 뒤 DateTime 결과 경계에서 한 번 half-even으로
반올림한다. NULL 평균은 NULL을 유지한다. 평균을 먼저 모델 Duration으로 반올림하거나 시각을 float로 바꾸는 대안은
마이크로초와 큰 연도 범위의 정확성을 잃으므로 채택하지 않는다. PostgreSQL은 native INTERVAL 평균을 유지한다.

SQLite의 `duration_int64_overflow`와 `update_duration_overflow`는 native INTEGER를 REAL로 승격해 `2^63`을
조회하거나 저장한다. GoDj는 exact Duration operand의 int64 표현 한계를 statement 안에서 검사해 오류와 전체 rollback을
요구한다. 전체 normalized Duration 모델 범위를 int64로 축소하는 결정은 아니며 PostgreSQL의 넓은 INTERVAL 범위와 구분한다.

PostgreSQL은 연도 10000의 timestamp와 모델 상한 밖 interval을 계산·저장할 수 있지만 고정 Python 변환이 뒤에서 실패한다.
`update_datetime_overflow`의 원 관측은 UPDATE가 여섯 행에 도달한 뒤 조회 변환에서 실패한 사실을 보존한다.
GoDj는 원본·중간·최종 DateTime/Duration의 모델 범위를 statement 안에서 검사한다. 조회의 부분 결과와 범위 밖 UPDATE를
게시하지 않고 저장을 보존한다. SQLite 날짜 overflow의 native DataError와 PostgreSQL 변환 DataError를 같은 단계로 바꾸지 않는다.

기존 저장 형식이나 유효한 모델 값을 migration하지 않는다. 손상 값·NULL·상쇄·CASE/FILTER·transaction과 취소의 검사는
계속 요구한다. 비교 테스트는 위 사례의 양쪽 결과·native 타입·오류 단계·저장 상태를 각각 검사하며 다른 mismatch를 면제하지
않는다. Upstream의 평균 이동 또는 범위 정책이 바뀌면 고정 reference와 이 차이를 함께 재검토한다.


## DEV-0021 — Query update의 정확한 정수와 명시적 변환

- 상태: accepted design, 공통 기반 구현; 환경별 실행은 [TEST_EVIDENCE](status/TEST_EVIDENCE.md) 참조
- 날짜: 2026-10-06
- 기준: [Django 6.1 독립 관찰](../conformance/runners/django/query_update_reference.py), Python 3.14.3·실제 SQLite/PostgreSQL 17.10
- 범위: [GDJ-0111](../work/0111-query-update-and-writable-expressions.md), [ADR-0090](adr/0090-query-update-and-scalar-expressions.md). 기존 등록 conformance 완료 수를 변경하지 않는다.

GDJ-0134의 명명 조회도 같은 정수·operand kind 계약을 유지한다. 독립 annotation 관측의
`integer_constant_overflow`는 SQLite에서 9223372036854775808을 반환하지만 GoDj는 전체 조회를 `invalid_value`로
거부한다. `mixed_integer_float`는 양 DB에서 implicit promotion 대신 I/O 전 `invalid_plan`이다.
이 두 사례의 다른 동작을 값 parity로 계산하지 않으며 PostgreSQL의 native overflow SQLSTATE는 그대로 대조한다.
명명 조회의 실제 검증 완료 여부는 해당 work와 TEST_EVIDENCE를 따른다.

Django SQLite의 bigint 산술 overflow는 REAL로 승격해 갱신에 성공하며 affinity가 일부 값을 다시 INTEGER로
반올림하기도 한다. GoDj는 정규화된 int64 모델 범위를 유지하기 위해 각 integer operand/result의 storage class를
native statement 내부에서 검사한다. `overflow_add/subtract/multiply/negate/divide`는 `invalid_value`로 전체를
되돌린다. PostgreSQL의 같은 사례는 native SQLSTATE 22003과 rollback을 보존한다. 기존의 정확한 signed integer
모델을 float로 넓히거나 결과만 int64로 cast하는 대안은 중간값 손실을 숨기므로 채택하지 않는다.

Django의 float→integer/mixed numeric assignment는 backend마다 저장·반올림이 다르다. GoDj는 assignment와
operand의 kind를 같게 요구하고 암묵 변환을 `invalid_plan`으로 거부한다. 명시적 conversion AST는 후속 범위다.
확정된 NULL literal의 non-null target도 I/O 전에 거부한다. Nullable field의 실제 NULL이나 DB의 native zero-division
결과는 literal 검증과 구별하며, DB 제약/전체 rollback을 확인한다. 모델 저장 형식을 바꾸거나 기존 행을 migration하지 않는다.

Borrowed UPDATE는 기존 GoDj의 savepoint 소유권을 유지하므로 Django의 rollback-only 부모 대신 계속 사용할 수
있는 부모를 남긴다. Literal COMMIT 오류는 원 native cause와 unknown 결과를 보존한다. 이는
[기존 bulk/transaction 결정](adr/0089-bulk-update-and-selected-field-ownership.md)을 QuerySet 갱신에도 적용한 것이다.
부모 commit 이전 결과의 provisional 성격·실패 시 부분 count 부재·현재 session 소유권을 완화하지 않는다.

생성 소비자는 native fixture의 오류/count와 실제 Go 거부·DB 불변성·부모 후속 쓰기를 따로 검증한다.
Decimal arithmetic·union·distinct-fields·projection update는 이 deviation으로 승인한 완료 기능이 아니라 명시적
미지원 표면이며, 정확한 연산/precision 계약과 제품 검증이 남는다. 향후 explicit conversion이나 Decimal 연산을
추가할 때는 native 관찰·중간값/최종값 범위와 양 backend의 실패 의미를 다시 검증한다.


## DEV-0020 — Binary의 닫힌 입력과 명시적 집계

- 상태: accepted design, 구현 중; Go 제품 실행 검증 전
- 날짜: 2026-10-01
- 기준: Django 6.1/DRF 3.18.0/Python 3.14.3의 [관찰](../conformance/runners/django/binary_field_reference.py), 실제 SQLite/PostgreSQL 17.10
- 범위: [ADR-0085](adr/0085-binary-fields-and-model-input-policy.md), [GDJ-0106](../work/0106-binary-fields-and-model-input-policy.md). 등록 conformance 완료 수를 변경하지 않는다.

DRF의 BinaryField는 비문자열 Python 입력 일부를 그대로 통과시키거나 TypeError를 발생시킨다.
GoDj의 JSON 경계는 표준 padded base64 문자열과 nullable null만 받고 다른 JSON 타입에 일반 invalid 오류를 반환한다.
기존 전역 JSON NUL 거부도 유지한다. 비편집 모델 필드를 제출하면 DRF는 무시하지만 GoDj는 기존 read_only 진단을 유지한다.
외부 버퍼의 변이로 query나 생성 모델이 바뀌지 않도록 raw bytes는 immutable `binaryvalue.Value`로 소유한다.
Python mutable bytes-like 객체 구조의 재현이나 바이트와 텍스트 사이의 암묵 변환은 대안으로 채택하지 않는다.

실제 PostgreSQL에서 Django의 bytea Min/Max는 ProgrammingError다. GoDj는 바이트 순서로 정의한 공통 Query AST의
Min/Max를 hex/C collation 집계 후 bytea 복원으로 제공한다. SQLite의 관찰 결과와 NULL/빈 값·전체 octet 순서를 유지한다.
이 확장은 Django PostgreSQL 오류와 같은 결과로 계산하지 않는다. 저장 type은 BLOB/bytea 그대로이며
일반 index/unique의 backend 크기 오류나 transaction 오류를 숨기지 않는다. 기존 데이터 변환은 없다.

비교 테스트는 Python 전용 입력/예외·read-only 차이·PostgreSQL aggregate 확장을 독립 분기로 확인한다.
상한·소유권·실제 SQL·typed/dynamic/관계·rollback·소비자의 상태는 TEST_EVIDENCE가 소유하며,
미실행 상태를 parity나 전체 플랫폼 완료로 표기하지 않는다. 향후 upstream이 같은 집계를 제공하거나
닫힌 Go 입력 의미를 바꾸는 명시적 제품 결정이 있으면 고정 관찰과 실제 DB 근거로 이 항목을 재검토한다.

## DEV-0019 — 메일 소유권과 명시적 SMTP 접수 결과

- 상태: accepted design; 로컬 영향 검증 완료, 전체 환경·제품 소비자는 [Evidence](status/TEST_EVIDENCE.md) 참조
- 날짜: 2026-09-28
- 기준: 고정 Django 6.1의 [독립 mail 관찰](../conformance/runners/django/mail_reference.py)과 [fixture](../mail/testdata/django61.json)
- 범위: [ADR-0078](adr/0078-mail-message-ownership-and-delivery.md)의 Message·Memory·SMTP. 등록 conformance manifest의 완료 수를 변경하지 않는다.

Django의 decoded MIME 내용·수신자·Bcc 비공개·IDN/quoted address·header injection 거부와 locmem의 소유 복사를 비교한다.
GoDj는 immutable message, 생성 시 입력 복사, 명시적 backend와 context, 수신자/크기 상한을 사용한다.
빈 수신자는 Django의 send=0 대신 구성 오류이며 raw header의 envelope/MIME/Date/ID override는 허용하지 않는다.
Memory는 전역 outbox 대신 instance별 bounded 저장소다. Python mutable 객체나 임의 MIME object/file-system attachment API는 현재 제공하지 않는다.

고정 native SMTP prep은 비ASCII local part를 기본 거부한다. GoDj는 주소를 바꾸지 않고 서버의 SMTPUTF8 광고를 요구한다.
IDNA는 고정 Go module의 transitional lookup profile이며 Python IDNA와 모든 Unicode code point가 같다고 주장하지 않는다.
Go의 SMTP는 명시적 TLS 모드·인증서/이름 검사와 AUTH PLAIN을 사용하며 필요한 capability가 없으면 전송하지 않는다.
각 메시지는 모든 수신자가 수락된 뒤 DATA를 보낸다. 최종 접수 확인 전 단절은 단계에 따라 not_sent/unknown,
명시적 거절은 rejected, 250 뒤 정리 실패·취소는 접수 성공이다. 자동 retry를 하지 않는다.

이는 recipient 일부만 보내거나 unknown 결과를 다시 보내는 오류를 피하고 I/O 결과를 보존하기 위한 설계다.
미배포 신규 package이므로 기존 데이터 migration은 없다. Runtime/provider 확장 시 같은 의미를 제공할 수 있는지 다시 검토한다.
Reset request의 수신자 선택은 같은 snapshot의 DB `iexact`와 NFKC/full casefold를 순서대로 적용한다.
Go는 active DB 후보 256개와 내용 64 KiB 한도를 두고 모든 render가 성공한 뒤 전송한다. Native의 send 예외를
기록하고 삼키는 동작 대신 내부 호출자에게 private 오류를 반환하므로 HTTP 소비자는 같은 공개 안내와 별도 오류 보고를 소유해야 한다.
운영 SMTP provider, reset의 공개 응답·Form/API와 다른 Django mail backend의 완료를 뜻하지 않는다.

## DEV-0018 — 일대일 역방향 부재와 Go 객체 소유권

- Status: Accepted; single reverse object, prefetch and typed eager trees implemented, locally verified on SQLite/PostgreSQL in normal/race/CGO-disabled modes.
- Date: 2026-09-22
- Scope: [SQLite raw](../orm/testdata/one-to-one-django61-sqlite.json)와 [PostgreSQL raw](../orm/testdata/one-to-one-django61-postgres.json)의
  `observations` 중 `missing_reverse`, `cached_missing_reverse`, `missing_cache_after_external_insert`, `default_reverse_missing`,
  `unsaved_owner_reverse`, `reciprocal_forward_cache`, `eager`의 reciprocal 경로, `assignment`의 required clear·unsaved reverse 실패 cache. 아직 전체 OneToOne differential contract의 passing 상태가 아니다.
- Related: [ADR-0073](adr/0073-one-to-one-cardinality-and-reverse-objects.md), [GDJ-0096](../work/0096-one-to-one-service-reports.md), [증거](status/TEST_EVIDENCE.md)

Django descriptor는 없는 reverse OneToOne에 `RelatedObjectDoesNotExist`를 발생시키고 그 부재를 cache한다.
GoDj는 명시적 `Get(ctx)`의 `present=false, error=nil`로 같은 0건 결과를 나타낸다. 성공한 부재 cache와 외부 insert 뒤
Fresh가 필요하다는 의미는 유지한다. Existing forward handle과 같은 반환형으로 존재 여부를 검사할 수 있도록 선택했으며,
별도 exception 모방이나 부재를 나타내는 필수 오류 분기 대신 presence를 사용한다. 실제 query·취소·cardinality 오류는 error에 남긴다.
Unsaved owner는 부재 조회와 달리 I/O 전 `missing_primary_key` 오류이며, 명시적 PK 0은 조회 가능한 값이다.

Django는 reverse에서 읽은 객체의 reciprocal forward descriptor에도 cache를 연결한다. GoDj의 새 From/materialization은
독립 소유자이므로 다른 handle에 cache를 자동 전달하지 않는다. 동일 PK의 전역 identity나 application model pointer의
공유를 보장하지 않는다. Selected graph와 같은 명시적 eager 소유권은 기존 규칙을 따른다. 자동 상호 cache를 추가하면
두 handle의 mutation·취소·동시성 소유권을 새로 정해야 하므로 현재의 명시적 구조를 유지한다.

Raw `eager`의 `reverse_forward_reverse`·`optional_forward_reverse`·`review_forward_reverse`는 Django에서 초기 SELECT 1회 뒤
값 접근 중 추가 SELECT가 각각 1·1·3회 관찰된다. GoDj는 같은 row/presence와 JOIN 형태를 유지하면서 명시적으로 선택한
각 occurrence의 subtree를 독립 보존하여 후속 SELECT 0회를 보장한다. 다른 handle이나 reciprocal descriptor의 전역 identity를 공유하지 않는다.
Reverse eager의 Fresh는 정상 부재도 owner 기준으로 다시 읽고, 이전 child가 이동·교체돼도 그 PK에 고정하지 않는다.

14개 `assignment` 관찰에서 저장 결과와 명시적 reverse 할당의 두 객체 identity를 비교한다. Forward With/Clear는 기존
Go API처럼 원본을 보존한 새 wrapper를 반환하고, reverse Set은 caller가 지정한 두 wrapper만 메모리에서 함께 바꾼다.
Cold reverse clear는 Django처럼 I/O 없는 no-op이며 후속 getter가 기존 DB 자식을 다시 읽는다.

Required Clear의 raw FK는 Python의 None 대신 Go int64 0과 별도 부재 상태로 표현한다. Django는 NULL UPDATE 후
IntegrityError이고 GoDj는 getter/Unwrap/Save에서 required 오류를 I/O 전에 반환한다. 두 구현 모두 DB의 기존 FK를 보존한다.
이는 required Save에 의미 없는 0을 보내거나 DB 오류를 흉내 내는 것보다 상태 오류를 명확히 드러내는 기존 Go preflight 규칙이다.

Django는 unsaved owner 때문에 child Save를 거부할 때 owner의 reciprocal cache를 먼저 지운다. 이어 owner만 Save한 뒤
reverse를 읽으면 부재이고, child Save가 성공하면 다시 reciprocal cache가 연결된다. GoDj는 실패한 Save가 다른 wrapper의
명시적 cache를 바꾸지 않으므로 중간에도 할당한 child pointer를 유지한다. Owner→child 순서의 성공 저장과 durable FK는 같다.
Django의 자동 상호 invalidation을 도입하는 대신 기존 caller-owned wrapper와 실패 시 부분 게시 금지 경계를 유지한다.
이 두 차이를 runtime 비교에서 별도 분기로 검증하며 동일 관찰 PASS나 동일 I/O 횟수로 합치지 않는다.

관계 선택 Form은 Django ModelChoiceField의 216개 관찰을 별도 [SQLite](../forms/testdata/model-choice-django61-sqlite.json)·
[PostgreSQL](../forms/testdata/model-choice-django61-postgres.json) fixture로 비교한다. GoDj는 QuerySet을 내부 보관하거나 model instance를
반환하지 않고 caller가 제공한 key/label snapshot과 int64 cleaned key를 사용한다. Forms Bind의 자동 I/O를 피하고 context/error·
권한·transaction의 소유자를 명시하기 위한 API 차이다. Admin provider와 저장 transaction이 scope를 재검증하며 required/empty·
integer 별칭·NUL·invalid_choice·raw-input 변경 감지는 비교 범위에서 유지한다.

2026-09-26, 같은 snapshot 소유권 정책을 ModelMultipleChoice에 적용했다.
비교 범위는 [SQLite](../forms/testdata/model-multiple-choice-django61-sqlite.json)·
[PostgreSQL](../forms/testdata/model-multiple-choice-django61-postgres.json)의 `observations` 476행이다.
Cleaned 결과는 model QuerySet 대신 unique int64 목록이다. 두 fixture의 `out_of_range` 두 행
(`9223372036854775808`, `-9223372036854775809`)은 SQLite OverflowError·PostgreSQL invalid_choice와
구분해 GoDj에서 invalid_pk_value로 선행 거부한다. 고정 int64 모델·키 경계에 맞추며 Python의 무제한 정수나
DB 오류를 재현하려고 I/O를 추가하지 않는다. 이 네 관찰을 476행 동등 비교에 포함하지 않는다.
`direct_python`의 scalar/dict/nested-list 입력은 HTML list-of-text transport가 표현하지 않으므로 parity로 계산하지 않는다.
저장 구조는 바뀌지 않으며 Form/Admin 공통 검증과 실제 Ticket transaction 통합은 별도 상태다.
구현과 현재 source의 검증은 [ADR-0075](adr/0075-many-to-many-storage-and-mutation-ownership.md#modelmultiplechoice와-collection-snapshot)와 TEST_EVIDENCE를 따른다.

저장 값·schema migration·권한은 달라지지 않는다. 관련 cache 상태에 따라 SELECT 수는 달라질 수 있고, Django의
해당 query count를 GoDj parity로 계산하지 않는다. Runtime은 부재·동시 cold load·외부 쓰기/Fresh·copy 거부·실패 재시도와
prefetch와 assignment의 독립 소유권을 검증한다. 이 범위를 넘어 남은 관계 기능·소비자 미구현을 면제하지 않는다.
향후 상호 cache를 도입한다면 명시적 소유권 API와 취소·mutation 회귀를 먼저 정하고 이 결정을 supersede한다.

## DEV-0017 — JSON 모델의 정확한 token과 엄격한 문서 경계

- Status: Accepted; model/storage, Form/Admin/API consumers and explicit path predicates verified locally (normal/race/CGO=0)
- Date: 2026-09-20
- Scope: [JSON raw](../internal/jsontest/testdata/django61.json)의 `database.physical` object/reordered와 `database.queries.object`,
  `database.external[label=duplicate]`, `database.rejected_writes[label=surrogate]` 및 큰 decimal/exponent token의 model codec.
- Related: [ADR-0071](adr/0071-json-values-and-native-storage-boundaries.md), [GDJ-0094](../work/0094-json-models.md), [실행 증거](status/TEST_EVIDENCE.md)

Django SQLite JSONField는 객체 key 순서/공백이 담긴 TEXT를 저장하며 whole-document exact는 그 표현에 영향을 받는다.
GoDj 모델 codec은 key·공백을 결정적으로 정리한다. 따라서 GoDj write로 저장한 object/reordered는 모두 canonical object
exact에 일치한다. 외부 writer의 비정규 TEXT query를 재작성하거나 전체 scan으로 보정하지 않는다. PostgreSQL은 native JSONB
구조/numeric equality를 유지하며 SQLite의 `1`/`1.0` 구분을 PostgreSQL에 덧씌우지 않는다.

기본 Python JSON float 변환은 decimal/exponent token의 자릿수를 잃거나 overflow/underflow를 만든다. GoDj는 정확한 token을
보존하고 명시한 자원 한도를 적용한다. Native JSONB 저장의 지수 전개·숫자 표기 변화는 backend의 실제 readback으로 검증한다.
DB가 성공적으로 저장했지만 공통 scanner가 읽지 못할 크기는 PostgreSQL parameter preflight에서 오류다.

Django SQLite 외부 duplicate key는 whole decode에서 마지막 값, key lookup에서 첫 값을 관찰했다. GoDj는 어느 하나를
조용히 선택하지 않고 모델 read를 거부한다. SQLite가 받아들이는 unpaired surrogate와 JSON BLOB도 strict model input이 아니다.
SQL CHECK가 보장하는 문법과 GoDj 모델 codec의 Unicode/ownership/resource 조건을 구분한다. 잘못된 값은 기존 정상 scanner 값을 지운다.

Form은 고정 reference의 required/empty·initial·has_changed를 따르되 NaN/Infinity·duplicate key·unpaired surrogate를 invalid로
거부한다. 9007199254740993.0/9007199254740993.00, 1e-400과 object 안 1e400은 Python float의 반올림·underflow/overflow 대신
exact token을 유지한다. Floating spellings는 정확한 coefficient/exponent로 비교하며 integer/float·bool/number·floating signed zero는 구분한다.
Form의 top-level string NUL 오류는 reference와 같으며 nested NUL은 모델/Form과 API의 서로 다른 정책으로 기록한다.

EmailField의 JSON 입력도 같은 전역 NUL 거부를 유지한다. 고정 DRF의 4 profile 중 NUL을 포함한 12개 관측은
field validator 순서와의 일치로 세지 않고 기존 transport 경계의 거부로 검사한다. [ADR-0079](adr/0079-email-fields-and-input-semantics.md)를 따른다.

URLField의 JSON 입력도 `url-inputs.json`의 `null_path` × 4 profile을 전역 NUL 거부로 검사한다.
Native field 진단 순서의 parity로 계산하지 않으며 [ADR-0083](adr/0083-url-fields-and-input-normalization.md)을 따른다.

API는 기존 전역 NUL·Unicode·duplicate/resource 거부를 JSONField 안에도 적용한다. 독립 DRF direct input의 NUL/nul_key/surrogate
18개 observation과 parsed NUL/nul_key/surrogate/duplicate 4개 observation은 수용 정책이 다르다. Python bytes 6개는 Go 입력 domain 밖이며,
NaN/Infinity/-Infinity 18개는 typed Value 생성 단계에서 이미 거부한다. Parsed object의 1e400 한 개는 float overflow로 invalid인 DRF와
달리 exact JSON으로 유지한다. Reference raw를 덮어쓰거나 이 차이를 blanket skip으로 처리하지 않는다.

JSON 경로의 [SQLite 관찰](../internal/jsontest/testdata/django61-lookups-sqlite.json)에서 JSON null/false/true exact는 같은 이름의
문자열도 선택하고, 2^128-1 exact는 이웃 정수 2^128-2와 2^128도 선택했다. GoDj는 이 type/정밀도 손실을 경로에도 적용하지 않는다.
SQLite는 bounded codec을 호출하는 SQL 함수로 정확한 subtree를 비교하며 native 경로 함수의 NUL key prefix 충돌도 피한다.
Path equality는 canonical subtree text이므로 외부 writer의 subtree 공백/key 순서도 정리하지만 whole-field equality는 기존 TEXT 의미다.
PostgreSQL은 [별도 public ORM 관찰](../internal/jsontest/testdata/django61-lookups-postgres.json)처럼 native JSONB numeric equality를 유지한다.
GoDj는 literal object key와 index를 명시하므로 `JSONKey("0")`은 numeric key를 읽고 `JSONIndex(0)`만 배열을 읽는다.
Django의 numeric path 이름/negative index·자동 lookup 문법이나 PostgreSQL scalar의 array-index 추출을 암묵 재현하지 않는다.
없는 경로와 JSON null·root SQL NULL의 부정 조건 차이는 유지하며 NUL을 담은 PostgreSQL key는 DB 호출 전 거부한다.
Path lookup의 실행 source와 환경은 TEST_EVIDENCE에 별도로 기록한다.

Contains/contained_by는 PostgreSQL native 의미와 SQLite의 명시적인 미지원 경계를 따른다.
Key presence는 DB별 object/string/array 의미를 유지한다. SQLite의 root empty/NUL key는 native prefix 충돌 때문에
잘못된 행을 포함하는 raw를 그대로 보존하고 literal key로 보정한다. 정확한 selector는 `scope=root`, `keys=""`/`"\u0000"`
(has_key) 또는 singleton 목록(has_keys/has_any_keys), filter/exclude의 12조건이다.
SQLite의 빈 has_keys/has_any_keys는 root/a 경로·filter/exclude의 8조건 모두 고정 reference에서 OperationalError다.
GoDj는 이 8조건에 PostgreSQL의 의미를 채택한다. 존재하는 JSON 문서는 빈 all=true/any=false, SQL NULL·missing path는
unknown이며 기존 root SQL NULL·optional JOIN의 NOT 보정은 유지한다. 이 확장을 Django parity로 세지 않는다.
PostgreSQL의 NUL key는 양 scope·세 lookup·filter/exclude 12조건의 DataError를 DB 호출 전 invalid-value로 거부한다.
그 밖의 key-presence raw 결과를 blanket normalization하거나 누락하지 않는다.
Projection도 같은 정확한 타입·숫자와 literal path 정책을 적용한다. 별도 projection raw의 SQLite `name=a`에서
key_string_null/false/true/one/object/array 6행은 문자열 재해석을 막고, huge 1행은 정확한 정수를 반환한다.
`name=numeric_key`의 numeric_key/root_array 2행은 명시적인 객체 key를 선택한다. SQLite의 (empty_key, nul_key),
(nul_key, empty_key), (nul_key, empty_and_nul) 세 (path name, label)은 prefix 충돌을 보정한다. 총 12개 셀 차이를 명시적으로 검사한다.
PostgreSQL numeric_key의 2행과 index_zero/numeric_key에서 json_null/scalar_string/scalar_one/scalar_false의 8행은
객체 key/index 구분·strict container 의미를 적용한다. NUL projection 전체의 DataError는 GoDj의 사전 거부로 검사한다.
Missing과 stored JSON null을 값과 함께 별도 관찰하며, Python None을 Go의 두 상태를 합치는 근거로 사용하지 않는다.
대소 비교에는 이 저장 정책을 별도 profile로 드러낸다. `django61-comparison-sqlite.json`은 기본 Django raw이며,
`godj-canonical-comparison-sqlite.json`은 같은 public ORM에 기존 GoDj JSON 저장 표현의 encoder를 사용한 관찰이다.
둘 사이에는 `scope=root`, RHS `"a"`/`"null"`, gt/gte/lt/lte·filter/exclude·root/forward의 **32조건**만 결과 차이가 있다.
각 차이는 Unicode JSON string인 `d15` 또는 그 link `l_d15` 한 행의 포함 여부다. 기본 Django의 ASCII escape와
GoDj UTF-8 canonical TEXT 순서가 다른 결과이며, 나머지 조건과 네 Boolean 조합의 동일함도 fresh 검사한다.
두 profile을 합치거나 기본 Django raw를 canonical 결과로 덮어쓰지 않는다.

SQLite path의 number 대소 비교는 `9007199254740993.0000000000000001`과 `9007199254740993`, 이웃 128-bit 정수,
1e400/1e-400·긴 지수를 float 변환 없이 구분한다. 이 숫자 정책은 root TEXT 비교나 JSON exact의 저장 표현을 바꾸지 않는다.
JSON null/Boolean과 같은 이름의 문자열이 path 대소 비교에서 같은 TEXT 비교값을 가질 수 있는 DB별 의미와,
projection에서 JSON 타입을 보존하는 의미를 구분한다. SQL NULL/missing을 JSON null이나 문자열로 바꾸지 않는다.
Native Django SQLite의 path array/object RHS 실패 48조건은 GoDj의 pre-I/O unsupported로 검사하며 누락/skip하지 않는다.

JSON PK/FK·index·추가 transform·타입 변경/backfill은 별도 구현과 검증을 요구한다.
반올림/비정규 TEXT 저장을 제품 기능으로 채택하거나 backend 간 equality를 바꿀 때는 이 기록과 migration 의미를 다시 검토한다.

정렬도 같은 저장/type/정밀도 경계를 적용한다. 기본/canonical SQLite 정렬의 차이는 `scope=root`이면서
`sliced=false` 또는 `descending=false`인 root/forward × DISTINCT의 **12조건**이다. 나머지 20조건은 같다. JSON comparison raw의 `ordering_cases`는 root/path·forward·ASC/DESC·
DISTINCT·slice와 model/DTO·Count를 기본 Django 및 명시적 canonical SQLite profile로 구분한다.
GoDj의 SQLite path 정렬은 binary64 변환 대신 정확한 numeric key를 사용하므로 큰 이웃 정수·긴 소수·underflow/overflow를
합치지 않는다. 1/1.0·signed zero의 수학적 동률은 유지하며 JSON null/Boolean의 TEXT 정렬이 projected JSON 타입을 바꾸지 않는다.
DTO DISTINCT의 미선택 정렬은 Django의 암묵적인 선택 컬럼 확장과 달리 명시적 unsupported다.
[정렬 설계](adr/0071-json-values-and-native-storage-boundaries.md#json과-forward-값의-정렬)의 숨은 셀은 full-model 결과의
원래 컬럼과 DISTINCT 기준을 보존하는 내부 구현이며 DTO 선택 범위를 확장하지 않는다.

JSON `IContains`의 기본 Django SQLite/PostgreSQL과 canonical SQLite 관찰은 `django61-text-*.json` 및
`godj-canonical-text-sqlite.json`에 별도로 보존한다. Whole field의 공백/key/Unicode·숫자 표현은 기존 저장 정책을 따른다.
SQLite path의 숫자를 반올림하거나 NUL 뒤 문자열을 자르는 native LIKE 동작을 재현하지 않는다.
[독립 SQLite instr/lower probe](../conformance/runners/django/json_text_policy_reference.py)가 관찰한
[차이 raw](../internal/jsontest/testdata/godj-text-sqlite-deviations.json)는 root/forward × filter/exclude × 아래 7쌍의
**28조건**이다. `(scope, needle)`은 `(root, "1e-8")`, `(root, NUL)`, `(x, "1.0")`, `(x, "1e-8")`,
`(x, "768211455")`, `(x, "after")`, `(x, NUL)`이다. 큰 정수의 정확한 suffix, 원래 exponent token,
literal NUL과 그 뒤 문자열의 포함 여부가 달라진다. 각 차이는 원래 Django 행 목록까지 함께 검사한다.
기본 Django와 canonical 저장의 관찰을 합치지 않으며 Python 네 버전에서도 두 raw와 정책 차이를 fresh 비교한다.
PostgreSQL의 NUL 검색어 16조건은 reference 오류를 GoDj의 pre-I/O invalid-value로 검사한다.
기존 데이터 migration은 없으며 SQLite 숫자 token·NUL이 있는 검색 결과만 위 명시한 정책의 영향을 받는다.
ASCII 대소문자 범위·backend별 JSON null/missing·NOT은 보존한다. 기본 parity로 집계하거나 blanket skip하지 않는다.

## DEV-0016 — Decimal의 정확한 입력·저장과 초과 scale 거부

- Status: Accepted; model/storage and Form/API consumers verified locally
- Date: 2026-09-20
- Scope: [Decimal raw](../internal/decimaltest/testdata/django61.json)의 기본/lexical JSON number profile, SQLite storage probes,
  Form `input.cost=sNaN`의 세 non-null 초기값 changed exception,
  [precision migration raw](../internal/decimaltest/testdata/precision-changes-django61.json)의 아래 다섯 전환 profile.
- Related: [ADR-0069](adr/0069-exact-decimal-values-and-storage.md), [GDJ-0091](../work/0091-decimal-cost-models.md), [실행 증거](status/TEST_EVIDENCE.md)

기본 Python JSON parser는 decimal/exponent token을 float로 바꾼다. DecimalField에 도달하기 전에 큰 소수의 자릿수가 사라지거나,
underflow가 zero가 되거나 overflow가 Infinity가 된다. GoDj는 보존한 token을 직접 Decimal로 해석한다. 독립 비교기는 같은 원문을
public json.loads(parse_float=Decimal)와 고정 DRF에 전달한 별도 관찰을 사용한다. 기본 profile을 교체하거나 차이를 wildcard로 면제하지 않는다.

12/2 field의 19개 숫자 중 `1.200`, `1e309`, `-1e309`, `1e-9999`, `-1e-9999` 다섯 결과가 다르다. `1.200`은 원래 scale을 검사해
max_decimal_places이며 나머지는 zero/Infinity로 바꾸지 않고 max_digits다. 30/12 field의 별도 4개 관찰은
`123456789012345678.123456789012`, `999999999999999999.999999999999`, `9007199254740993.0`의 차이와 bare integer
`9007199254740993`의 동일함을 명시적으로 확인한다.

SQLite는 Decimal NUMERIC 값을 정수/REAL로 바꾸므로 큰 값의 정확한 round-trip을 보장하지 않는다. GoDj의 새 SQLite Decimal은
정확한 BLOB order key를 사용하며 native NUMERIC의 물리 형식과 호환된다고 표시하지 않는다. PostgreSQL은 native NUMERIC을 유지한다.
양 DB의 모델 write는 초과 precision/scale을 I/O 전에 거부한다. 고정 raw에서 ±1.235·±1.225를 반올림하여 저장/조회하는 동작을
현재 값의 성공 저장으로 취급하지 않는다. 정확히 표현되는 값과 canonical zero의 numeric equality는 유지한다.

Django Form의 sNaN input은 invalid이지만 초기 zero/negative_zero/1.5와의 changed 계산은 InvalidOperation이다. GoDj는 다른 invalid
입력처럼 검증 오류와 변경 상태를 반환하며 panic이나 부분 persistence를 만들지 않는다. 원래 예외 2×3개는 raw에 보존한다.

Precision 변경의 `reduce_scale_rounding`, `reduce_whole_overflow`, `scale_uses_existing_whole_capacity`,
`zero_whole_digits`, `zero_scale_rounding`은 고정 Django SQLite에서 DDL이 성공해도 조회 반올림 또는 InvalidOperation을 만든다.
GoDj는 기존 값이 변경 전후 precision에 정확히 맞지 않으면 migration을 거부한다. 나머지 일곱 profile은 값과 null을 보존한다.
Reverse도 같은 정책을 적용하며 큰 새 값이 있으면 이력과 schema를 보존한 채 실패한다. Native PostgreSQL probe의 scale 반올림도
채택하지 않는다. 독립 raw는 바꾸지 않고 구현·검증 source와 환경은 GDJ-0092의 실행 증거에서 별도로 기록한다.

모델·저장·typed/dynamic 비교·rollback과 원문 입력·Form/Admin·실제 비용 API·독립 client의 로컬 checkpoint를 완료했다.
환경별로 전체 경로를 검증한 source만 완료로 기록한다. Native SQLite NUMERIC 채택이나 반올림 API를 추가할 때 이 정책과 migration 의미를 다시 검토한다.

GDJ-0126은 [독립 Decimal expression observer](../conformance/runners/django/decimal_expression_reference/)의
30개 사례에 이 정책을 확장한다. SQLite `divide`, `divide_integer`, `divide_decimal_spelling`, `divide_native_scale`,
`remainder`, `large_literal`은 native REAL 연산·15자리 변환을 보존한 원본과 GoDj exact BLOB 결과를 별도로 확인한다.
고정 Django SQLite는 Decimal literal을 REAL로 cast하므로 `100 / 3`도 `33.3333333333333`이다.
PostgreSQL의 `divide_integer`에서는 Django/psycopg가 `Decimal('100')`·`Decimal('3')`을 정수 표기 SQL로 보내
native integer division 결과 `33`을 얻는다. GoDj는 상수의 원문 표기와 무관하게 명시적 Decimal kind를 NUMERIC으로
cast하여 `33.3333333333333333`을 얻는다. `divide_decimal_spelling`은 Django의 `100.0 / 3.0`과도 비교한다.
Canonical Decimal 값의 같은 의미를 지키기 위해 상수의 정수 표기만으로 연산 종류를 바꾸지 않는다.
`update_rounding`·`update_overflow`는 양 DB에서 GoDj가 target precision을 검사하여 전체 UPDATE를 거부하는 사례다.
PostgreSQL의 native NUMERIC dscale과 SQLite canonical operand scale에 따른 나눗셈 차이도 명시하며 공통 PASS로 합치지 않는다.
다른 사례를 wildcard로 면제하지 않는다. 새 사례의 실제 실행 상태는 TEST_EVIDENCE가 소유한다.

## DEV-0015 — Float non-finite 입력을 저장·JSON rendering 전에 거부

- Status: Verified (local checkpoint; Hosted scope is recorded separately)
- Date: 2026-09-20
- Scope: [Float raw 관찰](../internal/floattest/testdata/django61.json)의 serializer 중 `render_exception=ValueError`인 non-finite 값,
  JSON number의 `1e309`와 `-1e309`, SQLite `database.storage_special[label=nan]`.
- Reference: 고정 Django 6.1 / DRF 3.18.0 / Python 네 버전의 독립 public API 실행.
- Related: [ADR-0068](adr/0068-binary64-field-and-finite-json-boundaries.md), [GDJ-0090](../work/0090-floating-point-models.md),
  [실행 범위](status/TEST_EVIDENCE.md#gdj-0090--float-모델과-finite-소비자-연결).

DRF FloatField는 NaN/Infinity를 cleaned 값에 넣고 JSONRenderer에서 ValueError를 낸다. GoDj Float serializer는 해당 값을
field validation의 invalid로 먼저 거부한다. 저장이 끝난 뒤 응답만 실패하는 경로를 막기 위한 결정이다. 모델·query의 binary64
범위를 finite로 줄이는 결정은 아니며 PostgreSQL의 native NaN/Infinity 저장·비교는 유지한다. Form은 원래 Django처럼 finite만 받는다.

고정 serializer 관찰 360개 중 직접 field 비교 332개에는 non-finite 문자열 52개가 있다. 이 52개와 별도 JSON number 관찰의
exponent overflow 2개에서만 reference의 valid+render failure를 GoDj invalid로 대조한다. NaN을 오류 없이 NULL이나 zero로 바꾸지 않는다.
Typed float non-finite 12개와 Decimal non-JSON 8개는 Go closed-value/JSON constructor가 먼저 거부한다. Python Decimal 0.1의 4개는
이름을 명시한 decimal-token transport projection이며 Python 객체 호환성으로 표시하지 않는다. NUL 4개는 기존 global JSON 거부다.
비교기는 selector·각 bucket 수·reference 오류를 확인하며 wildcard mismatch나 test skip으로 처리하지 않는다.

SQLite의 native NaN write가 NULL로 바뀌는 관찰도 그대로 유지한다. GoDj SQLite compiler는 NaN parameter를 SQL 실행 전에 거부하고,
PostgreSQL은 허용한다. 실제 query/write·기존 행 보존·rollback을 양 backend의 local normal/race/CGO0에서 확인했다. ±Infinity나 finite 극값·subnormal을
같은 SQLite 거부 범위로 확대하지 않는다. SQLite의 -0 → +0 저장은 native 동작으로 명시하며 PostgreSQL의 zero sign 보존과 구분한다.

Float는 새 제품 의미이므로 이전 Float 데이터의 migration은 필요하지 않다. 향후 transport가 non-finite를 명시적으로 표현하거나
SQLite adapter가 별도 저장 방식을 제공할 때 이 정책과 정확한 selector를 재검토하고 supersede한다. 제품 source와 실행 환경의 범위는 연결한 TEST_EVIDENCE를 따른다.

## DEV-0014 — TimeInput의 초기 microsecond와 변경 감지를 보존

- Status: Verified
- Date: 2026-09-20
- Scope: GDJ-0088 raw reference의 `form[4,18,33,71,72,80,94,109,147,148].changed.same` 10개.
  기존 등록 contract/manifest의 상태·집계는 변경하지 않는다.
- Reference: Django 6.1 / DRF 3.18.0 / Python 3.14.3, UTC/en-us의
  [기본·소수초 Form 관찰](../internal/clocktimetest/testdata/django61.json).
- Related: [ADR-0066](adr/0066-clock-time-field-and-precision-boundaries.md), [GDJ-0088](../work/0088-clock-time-models.md),
  [실행 source와 범위](status/TEST_EVIDENCE.md#gdj-0088--clock-time의-모델소비자-연결).

Django 기본 TimeInput은 supports_microseconds=false여서 초기 `12:34:56.123456`을 `12:34:56`으로 만든다.
그 결과 같은 소수초 입력은 changed=true이고 소수초가 없는 동일 clock은 changed=false다. GoDj TimeInput은 초기 소수초를
보존해 전자를 unchanged, 후자를 changed로 처리한다. 다른 cleaned value·오류·null/required 의미는 바꾸지 않는다.

기본 위젯의 정밀도 제거를 재현하는 대안도 검토했지만, 값을 표시·재제출하는 과정에서 저장된 microsecond를 잃을 수 있어
채택하지 않았다. 독립 runner는 원래 기본 위젯의 152개 관찰을 그대로 보존하고, supports_microseconds=true 위젯의 152개를
별도로 실행한다. Go Form은 후자와 직접 비교한다. Fresh Python 재생은 양쪽 전체 결과와 정확한 차이 10개를 검사한다.
전체 Form corpus를 같다고 표시하거나 wildcard로 mismatch를 무시하지 않는다.

새 TimeField의 초기 제품 결정이므로 이전 GoDj Time 소비자에 대한 migration은 없고 Date/DateTime 의미도 바꾸지 않는다.
DB TIME 저장·권한·CSRF·transaction·source binding은 유지한다. 제품 source `9f0ffa8aeea143dd0da48789761235004dd4fa59`의
normal/race Form 비교와 Helpdesk 양 DB의 실제 Admin 편집·재조회, CGO0 소비자에서 정밀도 보존을 확인했다.
향후 widget별 precision 옵션을 추가하거나 기준 동작을 바꿀 때 이 지정된 selector와 데이터를 재검토하고 supersede한다.

## DEV-0013 — SQLite migration remake에서 삭제된 ID의 sequence 상한을 보존

- Status: Verified
- Date: 2026-09-20
- Scope: GDJ-0084 독립 graph 관찰의 `reverse_links.rows.a[2][0]`와 아래 GDJ-0100 scalar-default 관찰의 명시한 next_id 셀. 기존 등록 MIG 계약의 상태·집계는 변경하지 않는다.
- Reference: 고정 Django 6.1 / Python 3.14.7 SQLite, [raw 관찰](../internal/migrationgraphtest/testdata/django61.json)
- Related: [ADR-0064](adr/0064-historical-relation-graphs-and-sqlite-remakes.md), [GDJ-0084](../work/0084-relation-migration-graphs.md)

Django 관찰은 ID 1..100 생성 뒤 3..100을 삭제하고 FK 필드를 추가·제거하면 다음 ID가 3이다. GoDj는 remake 이전
sequence 상한 100을 보존해 다음 ID가 101이다. 이는 새 호환성 완화가 아니라 기존 PK/sequence 보존 정책을 새 독립 관찰과
대조해 드러낸 차이다. 관찰과 같은 재사용을 구현하는 대안은 기존 데이터 무결성 보장을 약화시키므로 채택하지 않는다.

SQLite의 table 교체로 과거 ID가 재사용되는 것을 막으며, PostgreSQL도 기존 sequence를 유지한다. 이미 저장된 ID나 FK는
바뀌지 않고 API/definition 형식의 변환도 필요하지 않다. 양 DB의 실제 lifecycle에서 101을 별도로 확인한다. Django PostgreSQL의
독립 실행 증거라고 주장하지 않는다. Connection/FK/transaction 보안 조건은 완화하지 않는다.

Graph 비교기는 raw Django 값이 정확히 3인 지정된 한 셀만 GoDj expected 101로 대조하며 나머지 모든 값은 그대로 비교한다.
Reference selector가 달라지면 실패하고 재검토한다. Raw oracle은 3을 보존하며 fresh-process 재생에서도 이를 확인한다.
양 DB의 normal/race/CGO0에서 이 차이와 나머지 관찰을 확인했다. 실제 source별 검증은 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)에 기록한다. 향후 ID 재사용 정책을 바꿀 때 이 결정을 supersede한다.

2026-09-27의 GDJ-0100 기본값 AddField에도 같은 상한 보존을 적용한다. [독립 SQLite capture](../internal/migrationdefaulttest/testdata/defaults-django61-sqlite.json)의
`observations.<case>.next_id`에서 case는 `integer`, `integer_min`, `boolean_false`, `empty_text`, `quoted_text`,
`nullable_default`, `float`, `decimal`, `uuid`, `json`, `date`, `time`, `duration`, `datetime`의 14개로 한정한다.
ID 1..3 생성 뒤 3을 지운 데이터에서 Add·reverse·reapply 후 Django SQLite는 3, GoDj는 4다.
각 raw 값이 정확히 3일 때만 expected 4로 대조한다. 행의 기본값·incoming 관계·최종 DB default 부재·누락 INSERT 결과는
그대로 비교한다. [PostgreSQL capture](../internal/migrationdefaulttest/testdata/defaults-django61-postgres.json)는 raw 4이며 보정하지 않는다.
양 DB 관찰은 고정 Django 6.1 / Python 3.14.3에서 직접 실행했다. Typed JSON null의 별도 Go invariant에는 이 Django 비교를 적용하지 않는다.

## DEV-0001 — 역방향 migration의 schema와 recorder를 같은 transaction으로 처리

- Status: Verified
- Date: 2026-08-08
- Contracts: MIG-018, MIG-020, MIG-022, MIG-024
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile; GoDj SQLite 3.53.3
- Related ADR/work/evidence:
  [ADR-0014](adr/0014-migration-plan-execution-atomic-reverse.md),
  [GDJ-0011](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0011-migration-plan-execution-compatibility-contracts.md),
  [GDJ-0012](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0012-migration-plan-execution-orchestrator.md),
  [EVID-20260808-010](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260808-010--gdj-0011-migration-plan-execution-compatibility-contracts),
  [EVID-20260808-011](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260808-011--gdj-0012-migration-plan-execution-orchestrator-and-atomic-reverse)

### Django의 관찰 가능 동작

Django 6.1의 backward migration은 schema transaction을 먼저 commit한 뒤 recorder row를
삭제합니다. MIG-018/020/022의 정상 또는 앞선 성공 backward step은 compact metrics에서
`transaction_model=schema_then_record`입니다. MIG-024는 A3 unapply를 완료한 뒤 A2 schema
reverse까지 commit하고, A2 recorder의 실제 write 전에 주입한 fault로 삭제가 실패합니다.
최종 schema는 A1만 남고 recorder rows는 A1/A2이며 phase는 `commit`입니다.

### GoDj에서 채택한 동작

기존 `Executor.Unapply`처럼 reverse schema operation과 recorder 삭제를 같은 transaction에서
처리합니다. Recorder 실패면 실패 migration의 schema와 recorder를 함께 rollback하고 앞선
migration commit만 보존합니다. 정상 backward 결과는 같지만 transaction model은
`schema_and_record`입니다. MIG-024형 실패에서는 A2 schema도 남고 A2 recorder도 남으므로
Django의 DB state와 phase가 달라집니다.

MIG-024의 구체적 product expectation은 phase `rollback`, A3 unapply만 durable commit,
최종 schema/records 모두 A1/A2입니다. A2 step은 `status=rolled_back`,
`schema_outcome=rolled_back`, `recorder_outcome=retained`,
`transaction_model=schema_and_record`, `fault_point=before_record_write`입니다.

### 이유와 고려한 대안

채택 이유는 schema와 applied history가 durable하게 불일치하는 실패 모드를 기본 제품
동작으로 만들지 않고, MIG-001..004에서 이미 검증한 한 migration 원자성을 유지하기
위함입니다. Django 경계를 그대로 구현하는 안, plan 전체를 한 transaction으로 묶는 안과
backend별 선택을 검토합니다. 상세 trade-off는 ADR-0014에 기록합니다.

### 사용자·데이터·migration 영향

정상 reverse 뒤 최종 schema/record는 동일합니다. 다만 recorder 장애가 발생하면 Django
운영자는 schema/history reconciliation이 필요할 수 있지만 GoDj는 실패 migration을 함께
rollback합니다. Django DB와 GoDj recorder를 직접 교환하거나 장애 복구 절차를 공유하는
경우 이 차이를 진단 출력과 문서에서 명시해야 합니다.

### backend/concurrency/security 영향

SQLite의 기존 pinned transaction과 backend interface를 유지할 수 있습니다. 다른 backend의
DDL transaction capability는 아직 검증하지 않았으므로 이 결정이 모든 backend에 자동으로
적용된다고 주장하지 않습니다. Process lock/crash recovery는 별도 Q-012 범위입니다.

### 구현과 검증 조건

- GDJ-0012의 `ExecutePlan`이 기존 same-transaction `Unapply`를 step primitive로 재사용
- MIG-018/020/022의 `transaction_model` 차이와 MIG-024의 DB state/phase 차이를 live
  product observation에서 재현
- Reference oracle/Django phase나 core comparator를 변경하지 않는 별도
  `godj-migration-execution-deviation-expected.json`
- Existing 57 differential, full/race/CGO=0/vet와 cancellation/failure gate 통과
- Manifest는 이 결정이 적용되는 네 계약만 `deviation`으로 분류하고 정확히 하나의
  `decision=DEV-0001`, `derived=false` provenance를 가짐
- Sparse product expectation의 등록되지 않은 selector/status/provenance 변경은 actual을
  쓰기 전에 exit 2로 실패

제품 구현 commit `3bcd25ce557cfddc2d73652f9154b6db0fd0b065`에서 네 계약을
전용 expected와 live SQLite actual로 검증했습니다. GDJ-0012 완료 당시 제품 분류는
`63 passing + 4 deviation`이었으며 67 exact passing으로 표현하지 않았습니다. 이후
recorder-restart, historical-state reconstruction과 lifecycle 제품 set이 추가된 현재 분류는
`92 passing + 5 deviation`이고, DEV-0001 네 계약은 그대로 유지됩니다. 검증 명령과 artifact hash는
[EVID-20260808-011](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260808-011--gdj-0012-migration-plan-execution-orchestrator-and-atomic-reverse)에
기록하며 현재 aggregate는
[EVID-20260809-017](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260809-017--gdj-0018-revision-fenced-migration-lifecycle-product-slice)에
기록합니다.

### 복귀 또는 supersede 조건

Django와의 exact backward transaction 호환이 schema/history 원자성보다 우선이라는 근거가
생기거나, backend별 recovery protocol이 partial commit을 안전하게 복구하면 새 ADR로 이
결정을 Rejected/Superseded할 수 있습니다.

## DEV-0002 — App zero의 incomparable sibling은 GoDj canonical order를 유지

- Status: Verified
- Date: 2026-08-09
- Extended: 2026-08-30 (MIG-122 target-plan product publication)
- Contracts: MIG-052, MIG-122
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile; GoDj SQLite 3.53.3 and bounded
  PostgreSQL 17.10 target-plan actual
- Related ADR/work/evidence:
  [ADR-0013](adr/0013-immutable-migration-planner.md),
  [ADR-0018](adr/0018-revision-fenced-migration-lifecycle-product-shape.md),
  [GDJ-0017](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0017-migration-lifecycle-compatibility-contracts-and-revision-fence-spike.md),
  [GDJ-0018](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0018-revision-fenced-migration-lifecycle-product-slice.md),
  [EVID-20260809-017](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260809-017--gdj-0018-revision-fenced-migration-lifecycle-product-slice),
  [ADR-0054](adr/0054-project-linked-targeted-migration-plan-and-reverse-safety.md),
  [GDJ-0052](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0052-project-linked-targeted-migrate-plan-and-bounded-reverse.md),
  [EVID-164](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-164--gdj-0052-phase-d-postgresql-product-publication-and-ownership-hardening),
  [EVID-165](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-165--gdj-0052-first-hosted-diagnostic-ci-isolation-and-frozen-local-final),
  [EVID-166](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-166--gdj-0052-second-hosted-timing-diagnostic-and-corrected-source-refreeze),
  [EVID-167](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260831-167--gdj-0052-corrected-exact-head-hosted-completion)

### Django의 관찰 가능 동작

MIG-052는 A1/A2/A3과 unrelated B1이 applied인 상태에서 alpha app을 zero target으로
내립니다. Django public orchestration의 plan과 committed step 순서는
`B1←A3←A2←A1`입니다. B1과 A3은 서로 dependency가 없는 incomparable reverse sibling이지만
Django의 private traversal에서는 B1이 먼저 선택됩니다.
MIG-122는 같은 app-zero graph의 public target-plan 결과를 별도 contract로 관찰하며 locked Django plan도
`B1←A3←A2←A1`입니다.

### GoDj에서 채택한 동작

Accepted ADR-0013의 canonical ascending planner policy를 그대로 사용해
`A3←A2←B1←A1`로 실행합니다. MIG-052 deviation scope는 locked Django lifecycle observation을 복사한
product expectation에서 다음 여섯 selector의 value를 replace하는 것으로 제한합니다.

- `result.plan[0]`, `result.plan[1]`, `result.plan[2]`
- `metrics.steps[0]`, `metrics.steps[1]`, `metrics.steps[2]`

MIG-122는 별도 target-plan expectation에서 `result.plan[0]`, `result.plan[1]`, `result.plan[2]` 세 selector만
replace합니다. 두 fixture와 code-owned policy는 manifest contract set으로 분리되며 한 surface의 selector가 다른
surface를 승인하지 않습니다. 그 밖의 `result`, resulting logical state, managed DB schema, recorder history,
phase와 metrics는 이 deviation으로 바꿀 수 없습니다. MIG-052의 phase는 두 구현 모두 `commit`입니다.

### 이유와 고려한 대안

Django 순서를 복제하려면 public 결과보다 private traversal detail을 기준으로 deterministic
planner order를 바꿔야 합니다. 이는 기존 MIG-005..016 planner contract와 다른 app/target의
순서를 넓게 흔들 수 있습니다. B1/A3은 dependency로 순서가 강제되지 않고 final state/DB/phase가
같으므로, 기존 canonical order의 안정성과 재현성을 유지하고 좁은 ordered payload만 deviation으로
승인했습니다.

검토한 대안은 Django traversal을 lifecycle adapter에서 특수 처리하는 안, app-zero에 별도
planner mode를 추가하는 안, plan/metrics order를 comparator에서 무시하는 안입니다. 첫 두 안은
public Planner와 lifecycle plan이 갈라지고, 마지막 안은 실제 ordered contract를 약화해 false
green을 만들므로 채택하지 않았습니다.

### 사용자·데이터·migration 영향

사용자는 app zero의 로그/plan/step 표시에서 incomparable B1과 A3의 순서 차이를 볼 수 있습니다.
두 migration이 dependency로 연결되지 않았다는 전제에서 최종 logical state, DB schema와 recorder
history는 동일합니다. B1 또는 A3에 외부 side effect가 생기는 future data migration은 이
deviation의 현재 범위에 자동 포함되지 않으며 새 contract/결정이 필요합니다.

### backend/concurrency/security 영향

두 순서 모두 migration별 fenced transaction과 revision successor를 사용합니다. Stale,
contention, integrity, rollback/unknown durability와 last-durable state 의미는 달라지지 않습니다.
이 결정은 SQLite/PostgreSQL lock 순서, retry, privilege 또는 security boundary를 완화하지 않습니다.
MIG-122의 PostgreSQL 17.10 actual은 이 bounded target-plan surface만 검증하며 다른 backend나
non-cooperative writer를 승인하지 않습니다.

### 구현과 검증 조건

- Lifecycle manifest에서 MIG-052만 `deviation`, 나머지 MIG-047..051/053..056은 `passing`
- Target-plan manifest에서 MIG-122만 `deviation`, MIG-119..121/123..128은 `passing`
- MIG-052와 MIG-122 provenance는 각각 정확히 하나의 `kind=decision`, `reference=DEV-0002`, `derived=false`
- `godj-migration-lifecycle-deviation-expected.json`은 위 여섯 replace selector만 소유
- `godj-migration-target-plan-deviation-expected.json`은 MIG-122의 세 plan replace selector만 소유
- Code-owned DEV-0002 policy는 exact MIG-047..056/MIG-119..128 manifest set을 구분하고 ambiguous/neither/partial/
  duplicate manifest, selector/status/provenance의 누락·추가·중복과 unknown decision을 actual 생성 전에 fail-closed
- Lifecycle adapter는 public `Executor.Migrate`와 live SQLite DB를 사용하며, target-plan adapter는 public
  `Executor.Plan`/`Executor.Migrate`와 실제 project process ownership 경계를 oracle-blind backend로 관찰함
- 두 adapter 모두 contract ID/oracle/static dispatch를 하지 않으며 별도 external product flow가 실제
  SQLite/PostgreSQL 17.10을 검증
- Target/definition/history/fault propagation, source guard와 semantic mutation gate 통과
- 두 독립 actual이 byte-identical하고 reviewed expectation과 10 contract/0-diff
- Locked lifecycle oracle, not-implemented static fixture와 `SHA256SUMS` 보존.
  초기 lifecyclefence 모형의 byte 보존 제약은 GDJ-0057에서 실제 제품 회귀로 대체했다.

Machine/conformance commit `fd49d5147beefead640f43ae6fd5c83860a17a06`에서 검증했습니다.
Lifecycle manifest는 13,735 bytes, SHA-256
`5ec1f6bdf35fddce144d4623134b89be05a9d2b12b06fe72df27a4bc935af0d0`, sparse expectation은
6,769 bytes, SHA-256 `58e773ac6a2eb52faa6ecec78982e75219c5b978ae8295a8902e8bebe8158f1b`입니다.
두 actual은 각각 98,304 bytes, SHA-256
`a32e768323dae33a312267d5f8041818570d55f1fd887b29580cf8d4c5b3064b`로 byte-identical했고,
9 exact + DEV-0002 expectation에서 10/0-diff였습니다. Aggregate 제품 분류는
`92 passing + 5 deviation`입니다.

위 값은 MIG-052 lifecycle publication의 역사적 fixture/hash와 당시 aggregate이며 소급 변경하지 않습니다.
GDJ-0052 Phase D source `a92efb5f09eb4dcf3094fddf84a21ff65fa604f3`, tree
`06f90a90eb61de13c234dfc2356b6b4ed085f087`은 별도 target-plan manifest 6,796 bytes/SHA-256
`0636eb512d7de824b79d44d17373b3db4c2a6e6f7c712cc9e803480b33ce0496`와 MIG-122 sparse expectation
2,673 bytes/SHA-256 `7e0c04e21237da15ab979d9b4bfec41cf81063c37e7ba5dd753c2dc0bfceb317`을 게시했습니다.
PostgreSQL 17.10 normal/race/CGO0와 SQLite external product flow가 통과했고 그 GDJ-0052 completion aggregate는 reference
26/291/650=`254 passing + 25 deviation + 12 oracle_locked`, product 25/279=`254 passing + 25 deviation`이며 당시
MIG-075..086만 reference-only locked였습니다.
GDJ-0054 Phase D는 MIG-129..138을 새 deviation 없이 exact ten `passing`으로 게시했습니다. GDJ-0055는 SYS-021..030을 모두
`passing`으로 게시했고 새 deviation을 추가하지 않았습니다. Current aggregate는 reference
27/311/702=`274 passing + 25 deviation + 12 oracle_locked`, product 26/299=`274 passing + 25 deviation`이며
MIG-075..086만 reference-only locked입니다. EVID-176은 GDJ-0054 local product/source-bound proof를, EVID-179는 current
aggregate와 GDJ-0055 terminal proof를 소유합니다.
Phase E predecessor full-local, corrected-source refreeze와 exact-head Hosted는 위 EVID-165/166/167이 각각 소유하며
ADR-0054/GDJ-0052는 Accepted/completed입니다.

### 복귀 또는 supersede 조건

Django와의 exact sibling execution order가 existing GoDj planner stability보다 우선해야 한다는
사용자 근거가 생기거나, dependency/side-effect contract가 B1/A3의 order를 의미 있게 만들면 새
ADR과 deviation으로 이 결정을 Superseded합니다. 단순히 comparator를 완화하거나 locked oracle을
수정해서 복귀하지 않습니다.

## DEV-0003 — Template은 closed value algebra만 해석하고 arbitrary attribute/callable을 실행하지 않음

이 항목은 이전 엔진의 관측 기록이다. 현재 화면은 typed templ 컴포넌트를 사용한다. WEB-021부터 WEB-027은 고정 Django 관측으로 보존하고, 같은 원본에 기록된 FRM-001부터 FRM-005는 실행한 Go 폼 결과와 계속 비교한다.


- Status: Verified
- Date: 2026-08-24
- Contracts: WEB-022, WEB-027
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile; GoDj closed template value runtime
- Related ADR/work/evidence:
  [ADR-0043](adr/0043-safe-template-and-model-form-validation.md),
  [GDJ-0043](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0043-safe-template-validation-session-auth-and-article-admin.md),
  [Local EVID-123](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-123--gdj-0043-template-form-auth-admin-frozen-local-checkpoint),
  [Hosted EVID-124](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-124--gdj-0043-exact-head-hosted-completion)

### Django의 관찰 가능 동작

Locked WEB-022 reference는 같은 probe에 class attribute `name=attribute-value`와 dictionary lookup
`name=dictionary-value`를 함께 두고 renderer가 dictionary lookup을 한 번 호출해 attribute fallback보다 우선했음을 관찰합니다.
따라서 `attribute_fallback_shadowed=true`, `object_dictionary_lookups=1`입니다. Locked WEB-027 reference는 dotted
lookup에서 zero-argument callable을 자동 호출해 `auto_called=true`,
`rendered_return_category=callable_return`, `callable_invocations=1`을 관찰합니다.

### GoDj에서 채택한 동작

`templates.Value`는 String/Boolean/Integer/List/Object/Null/SafeHTML의 closed algebra만 받습니다. Raw `any`,
reflection, Go struct attribute/property, application dictionary callback, function/method 값을 template resolver에
게시하지 않습니다. WEB-022는 closed Object member와 list-index 결과 자체는 렌더링하지만 경쟁 attribute fallback이나
application callback이 없으므로 `attribute_fallback_shadowed=false`, `object_dictionary_lookups=0`입니다. WEB-027은
`auto_called=false`, `rendered_return_category=closed_value`, `callable_invocations=0`입니다. DEV-0003은 이 다섯 selector만
교체합니다.

### 이유와 고려한 대안

Python callable auto-call을 복제하면 template text가 context/error 경계 없이 DB/network I/O나 mutation을 실행할 수 있습니다.
Reflection 기반 zero-argument method 호출, caller FuncMap, marker interface로 허용 callable을 구분하는 안을 검토했지만 첫 public
slice의 권한 표면과 실패 의미를 과도하게 넓혀 채택하지 않았습니다. Handler가 값을 명시적으로 계산해 closed context에 넣는 경계를
사용합니다.

### 사용자·데이터·migration 영향

Django template에서 attribute/property/callable처럼 보이거나 application `__getitem__`에 의존하던 값을 GoDj template으로 옮길 때
handler 또는 typed adapter가 먼저 평가해 closed Object/List 값으로 게시해야 합니다.
Template render 자체는 application I/O나 mutation을 유발하지 않습니다. Persisted data, Schema IR, migration과 generated ABI에는 변화가
없습니다.

### backend/concurrency/security 영향

Backend 영향은 없습니다. Immutable Engine과 closed Value는 concurrent render에서 application callable state를 공유하지 않습니다.
이 차이는 template injection이 임의 Go method/function 실행으로 확대되는 경로를 닫는 보안 경계입니다.

### 구현과 검증 조건

- WEB-022와 WEB-027만 이 set의 `deviation`이고 각각 정확히 하나의 `decision=DEV-0003`, `derived=false` provenance를 가짐
- Sparse expectation과 code-owned policy는 WEB-022 result/metrics 각 한 selector와 WEB-027 result 두 selector/metrics 한
  selector만 허용
- Exported template Value/Context 진입점에 function, raw `any`, empty interface 또는 reflection callable ingress가 없음을 source/API gate로 검증
- Oracle-blind actual은 expected/oracle/fixture를 읽지 않고 public Engine/Value 경계에서 closed result를 생성
- Local affected/full/386/external/audit는 EVID-123에서 통과했고 exact submitted-head EVID-124/CI #134도 통과해 `Verified`

### 복귀 또는 supersede 조건

Context/error/cancellation과 I/O 권한을 명시적으로 표현하는 안전한 typed callable capability가 별도 ADR로 설계되고 실제 사용자 요구가
확인되면 DEV-0003을 supersede할 수 있습니다. Reflection이나 comparator 완화만으로 Django auto-call을 복원하지 않습니다.

## DEV-0004 — Admin logout redirect와 session cookie lifetime을 명시적으로 고정

- Status: Verified
- Date: 2026-08-24
- Contracts: AUT-004, AUT-005
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile; GoDj process-memory session store
- Related ADR/work/evidence:
  [ADR-0044](adr/0044-session-auth-csrf-and-bounded-article-admin.md),
  [GDJ-0043](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0043-safe-template-validation-session-auth-and-article-admin.md),
  [Local EVID-123](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-123--gdj-0043-template-form-auth-admin-frozen-local-checkpoint),
  [Hosted EVID-124](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-124--gdj-0043-exact-head-hosted-completion)

### Django의 관찰 가능 동작

AUT-004의 Django Admin logout POST는 authenticated session을 flush한 뒤 redirect 없이 200 logout view를 반환합니다. AUT-005의
기본 login session cookie는 browser-session cookie라 `Expires`와 `Max-Age`가 없고, deletion cookie의 HttpOnly observation은
false입니다.

### GoDj에서 채택한 동작

실제 `admin.Site` logout POST는 session과 bearer cookies를 삭제한 뒤 `/admin/login/`으로 302 redirect합니다. Session cookie는
configured 2-hour lifetime을 wire `Expires`와 `Max-Age=7200`으로 명시하고, login과 deletion 모두 HttpOnly를 유지합니다. 따라서
DEV-0004의 exact scope는 다음 네 selector입니다.

- AUT-004 `result.redirect`: `none` → `admin_login`
- AUT-005 `result.delete.http_only`: `false` → `true`
- AUT-005 `result.login.expires_present`: `false` → `true`
- AUT-005 `result.login.max_age`: `null` → `7200`

Deletion cookie의 Go 내부 `MaxAge < 0`은 wire에서 `Max-Age=0`으로 직렬화되므로 reference와 같은 normalized 0이며 deviation이
아닙니다.

### 이유와 고려한 대안

별도 logged-out template 대신 좁은 static route set의 login으로 돌아가고, server-side absolute/idle expiry와 client expiry를
명시적으로 정렬합니다. Django browser-session cookie를 그대로 쓰는 안과 logout 200 view를 추가하는 안도 가능하지만 첫 bounded
Admin surface에 별도 template/state를 늘리지 않는 현재 구성을 채택했습니다. 명시적 2시간 cookie는 브라우저 재시작 뒤에도 expiry까지
남을 수 있으므로 무조건 더 안전하다고 주장하지 않습니다.

### 사용자·데이터·migration 영향

Logout 직후 사용자는 login 화면으로 이동합니다. 로그인 cookie는 브라우저 종료가 아니라 최대 2시간의 client expiry를 가집니다.
Server session flush, 이후 anonymous request, cookie path/SameSite/Secure와 deletion 의미는 reference expectation과 동일합니다.
Schema/migration/generated Article data에는 영향이 없습니다.

### backend/concurrency/security 영향

현재 session store는 process-memory only이며 restart/multi-process 공유를 지원하지 않습니다. HttpOnly는 script access를 줄이지만
explicit persistence는 브라우저 재시작 경계를 넓힙니다. TLS/non-loopback production cookie policy는 이 deviation이 승인하지 않습니다.

### 구현과 검증 조건

- AUT-004/AUT-005만 DEV-0004 `deviation`이고 각각 정확히 하나의 decision provenance를 가짐
- Sparse expectation과 code-owned policy는 위 네 selector만 exact order로 허용
- Actual은 실제 `admin.Site` login/logout HTTP route, Runtime cookie change와 server Store row를 관찰하며 surrogate response를 합성하지 않음
- Raw cookie/session/CSRF/password/hash 값은 actual, oracle, diagnostic에 직렬화하지 않음
- Local affected/full/386/external/audit는 EVID-123에서 통과했고 exact submitted-head EVID-124/CI #134도 통과해 `Verified`

### 복귀 또는 supersede 조건

Browser-session cookie 또는 logout confirmation view가 제품 요구가 되면 새 ADR에서 expiry/UX/CSRF tradeoff를 검토해 supersede할 수
있습니다. Wire deletion normalization 차이를 새 deviation으로 확대하지 않습니다.

## DEV-0005 — 첫 Admin은 Article 하나와 publish action 하나만 게시

- Status: Verified
- Date: 2026-08-24
- Contracts: ADM-002
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile; GoDj SQLite 3.53.3 Article Admin
- Related ADR/work/evidence:
  [ADR-0044](adr/0044-session-auth-csrf-and-bounded-article-admin.md),
  [GDJ-0043](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0043-safe-template-validation-session-auth-and-article-admin.md),
  [Local EVID-123](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-123--gdj-0043-template-form-auth-admin-frozen-local-checkpoint),
  [Hosted EVID-124](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-124--gdj-0043-exact-head-hosted-completion)

### Django의 관찰 가능 동작

Locked ADM-002 Admin list에는 `delete_selected`와 fixture `publish_selected` 두 action이 있고, reference Admin registry에는 Article 외
auth 관련 모델까지 세 개가 등록됩니다.

### GoDj에서 채택한 동작

첫 immutable Registry는 generated Article adapter 하나만 등록하고 selected-row action은 bounded atomic `publish` 하나만 게시합니다.
ADM-002 product expectation은 `result.actions=[publish]`, `metrics.registered_models=1`이며 그 밖의 list column/order/page/row와
query metrics는 reference와 같아야 합니다.

### 이유와 고려한 대안

Generic bulk delete action은 confirmed single-object delete, permission/mutation-zero, audit와 rollback 의미보다 넓은 public surface를
추가합니다. Django auth/group model discovery도 current Schema IR/system migration을 우회합니다. 첫 slice에서는 실제 Article 사용자
흐름에 필요한 한 모델과 selected publish만 구현하고 multi-model discovery와 bulk delete를 후속 작업으로 둡니다.

### 사용자·데이터·migration 영향

Admin list에서 bulk delete와 auth 관련 모델은 보이지 않습니다. Article은 add/change/confirmed delete로 관리하고 선택 게시만 action으로
수행합니다. Existing Article schema/data와 migration 형식에는 변화가 없습니다.

### backend/concurrency/security 영향

Publish는 selected ID cap과 `db.Atomic`을 사용하며 SQLite/PostgreSQL capability 경계를 유지합니다. 권한 없는 사용자는 action을 볼 수
없고 실행할 수 없습니다. 이 결정은 general multi-model Admin, object permission 또는 durable audit를 승인하지 않습니다.

### 구현과 검증 조건

- ADM-002만 `deviation`이고 정확히 하나의 `decision=DEV-0005`, `derived=false` provenance를 가짐
- Sparse expectation과 code-owned policy는 `result.actions`와 `metrics.registered_models` 두 selector만 허용
- Oracle-blind actual은 실제 list HTML, immutable Registry descriptor, SQLite row state와 public Site request를 관찰
- List/search/page와 selected publish의 나머지 result/db_state/metrics는 locked reference와 exact match
- Local affected/full/386/external/audit는 EVID-123에서 통과했고 exact submitted-head EVID-124/CI #134도 통과해 `Verified`

### 복귀 또는 supersede 조건

Generic confirmed bulk delete 또는 auth/group model registration이 별도 system-state 설계와 함께 제품 범위가 되면 새 contract/ADR로
DEV-0005를 좁히거나 supersede합니다. DOM이나 action 이름 comparator를 완화해서 복귀하지 않습니다.

## DEV-0006 — Closed int64 route type and stricter numeric grammar

- Status: Verified
- Date: 2026-08-24
- Contracts: WEB-028, WEB-029
- Reference profile/backend: DRF 3.18.0 + Django 6.1 / CPython 3.14.3 / SQLite 3.50.4 exact profile;
  GoDj closed signed-64-bit route runtime
- Related ADR/work/evidence:
  [ADR-0045](adr/0045-closed-parameterized-routing-and-reverse.md),
  [GDJ-0044](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0044-session-authenticated-article-json-api-and-parameterized-routing.md),
  [Local EVID-125](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-125--gdj-0044-article-api-frozen-local-checkpoint),
  [Hosted EVID-126](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-126--gdj-0044-exact-head-hosted-completion)

### Django/DRF의 관찰 가능 동작

Locked parameter-routing reference는 Python `int`를 route parameter type으로 보고합니다. `<int64>` converter 자체는
`-1`, `01`, `9223372036854775808`, `x`를 거부하지만, 뒤의 `api/<path:_remaining>` JSON-404 fallback route가
resolver match를 소유하므로 observation의 `matched`는 `true`입니다. HTTP 결과는 모두 404입니다. Valid `0`, `1`,
`9223372036854775807`의 type은 모두 `int`입니다. 이 관찰은 DRF/Python 내부 객체 호환을 요구하지 않지만 exact
reference bytes에는 남습니다.

### GoDj에서 채택한 동작

GoDj의 `<int64:name>` converter는 `0|[1-9][0-9]*`의 canonical non-negative signed-64-bit
범위만 match합니다. 따라서 exact sparse policy는 다음 여덟 selector만 바꿉니다.

- WEB-028 `result.parameter.pk_type`: `int` → `int64`
- WEB-029 `result.invalid[0..3].matched`: 각각 `true` → `false` (`-1`, `01`, overflow, non-decimal)
- WEB-029 `result.valid[0..2].type`: 각각 `int` → `int64`

나머지 static precedence, reverse path, 404/405/Allow, ambiguity와 resource-cap 결과는 locked reference와 같아야 합니다.

### 이유와 고려한 대안

Go의 public type과 DB primary-key 경계는 signed 64-bit입니다. Reference의 JSON-404 catch-all fallback match를 제품
route match로 보존하면 converter 성공과 fallback representation ownership이 섞입니다. `int` 이름을 모방하거나 raw string
catch-all converter를 먼저 열 수도 있지만 type contract와 injection surface를 흐려 채택하지 않았습니다.

### 사용자·데이터·migration 영향

Resource ID URL은 leading zero, sign, overflow와 non-decimal segment를 404로 거부합니다. 정상 ID는 canonical decimal로
reverse됩니다. Existing static Web/Admin route와 Article DB/schema/migration/generated ABI는 바뀌지 않습니다.

### backend/concurrency/security 영향

DB별 영향은 없고 router는 immutable construction 뒤 concurrent read만 수행합니다. Strict grammar는 ambiguous normalization과
oversized integer가 application handler에 도달하는 경로를 닫습니다. Arbitrary regex/UUID/path converter를 승인하지 않습니다. 이후 추가한 bounded `<str:name>`의 의미와
dot/control/backslash/byte 한도 차이는 [ADR-0045](adr/0045-closed-parameterized-routing-and-reverse.md)의 보완을 따른다.
기존 정수 reference의 위 selector를 바꾸지 않는다.

### 구현과 검증 조건

- WEB-028/029만 DEV-0006 `deviation`이고 각각 exact `decision=DEV-0006`, `derived=false` provenance를 가짐
- Sparse expectation과 code-owned policy는 위 여덟 selector의 exact order/type/value만 허용
- Oracle-blind actual은 expected/oracle/fixture를 읽지 않고 public `web.Route`, `ReverseWith`, `Int64Parameter`를 실행
- Root-list comparison도 selector/type/count를 fail-closed하게 검증하고 unexpected difference는 0이어야 함
- EVID-125 local full/386/external/audit와 EVID-126 exact submitted-head hosted matrix가 통과해 `Verified`

### 복귀 또는 supersede 조건

다른 typed converter나 arbitrary-precision ID가 실제 제품 요구가 되면 별도 ADR/contract로 converter algebra와 ambiguity를
검증해 supersede할 수 있습니다. Comparator 완화나 Python type 이름 모방만으로 복귀하지 않습니다.

## DEV-0007 — Article JSON API error taxonomy

- Status: Verified
- Date: 2026-08-24
- Contracts: API-001, API-003, API-010
- Reference profile/backend: DRF 3.18.0 + Django 6.1 / CPython 3.14.3 / SQLite 3.50.4 exact profile;
  GoDj JSON-only API on SQLite and PostgreSQL 17.10
- Related ADR/work/evidence:
  [ADR-0046](adr/0046-json-serializer-and-session-authenticated-article-api.md),
  [GDJ-0044](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0044-session-authenticated-article-json-api-and-parameterized-routing.md),
  [Local EVID-125](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-125--gdj-0044-article-api-frozen-local-checkpoint),
  [Hosted EVID-126](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260824-126--gdj-0044-exact-head-hosted-completion)

### Django/DRF의 관찰 가능 동작

Locked API-001 reference는 bounded probe의 oversized JSON body를 generic `parse_error`와 HTTP 400으로 분류합니다.
API-003의 authenticated unsafe-method CSRF 실패 세 건과 API-010의 missing-CSRF delete는 generic
`permission_denied` detail을 반환합니다.

### GoDj에서 채택한 동작

Body cap 초과는 transport/resource-limit 소유권을 보존해 `request_too_large`와 HTTP 413으로 반환합니다. Authenticated
unsafe request가 session/permission을 통과했지만 CSRF에 실패하면 `csrf_rejected`로 구분합니다. Exact sparse policy는 다음
여섯 selector만 바꿉니다.

- API-001 ordered observation `[10].response.error_codes.detail`: `parse_error` → `request_too_large`;
  `[10].response.status`: `400` → `413`
- API-003 `result.unsafe_attempts[0..2].response.error_codes.detail`: 각각 `permission_denied` → `csrf_rejected`
- API-010 `result.missing_csrf.error_codes.detail`: `permission_denied` → `csrf_rejected`

Status 403, response shape, authentication/permission order, headers와 Article mutation 0은 reference expectation과 동일합니다.

### 이유와 고려한 대안

Oversized input은 malformed JSON과 달리 server-declared resource cap을 초과했으므로 413이 retry/diagnostic ownership을 더 정확히
표현합니다. CSRF를 permission denial로 뭉개는 안도 가능하지만 GoDj의 stable machine-readable envelope에서는 실패 단계를
구분하면서도 credential/session/token bytes나 internal cause를 노출하지 않는 편을 채택했습니다.

### 사용자·데이터·migration 영향

JSON client는 oversized body에서 413/`request_too_large`, CSRF 실패에서 403/`csrf_rejected`를 받습니다. Invalid/denied
request의 Article row mutation은 0이고 schema/migration/generated ABI에는 영향이 없습니다.

### backend/concurrency/security 영향

SQLite/PostgreSQL 모두 handler persistence 전에 같은 parser/auth/CSRF 경계를 통과합니다. 구체적인 CSRF 실패 category는
노출하지만 secret, expected token, cookie/session ID나 permission internals는 직렬화하지 않습니다. Durable/distributed session이나
production proxy body-limit 정책을 승인하지 않습니다.

### 구현과 검증 조건

- API-001/003/010만 DEV-0007 `deviation`이고 각각 exact `decision=DEV-0007`, `derived=false` provenance를 가짐
- Sparse expectation과 code-owned policy는 위 여섯 selector의 exact order/type/value만 허용
- Oracle-blind actual은 expected/oracle/fixture를 읽지 않고 public JSON parser, API session wrapper와 Article adapter를 실행
- Denial/oversize에서 Article DB mutation 0, raw secret/cause serialization 0과 unexpected differential 0을 검증
- EVID-125 local full/386/external/audit와 EVID-126 exact submitted-head hosted matrix가 통과해 `Verified`

### 복귀 또는 supersede 조건

API-wide standardized problem details 또는 trusted proxy body-limit ownership이 별도 ADR로 채택되면 taxonomy를 재검토할 수
있습니다. DRF prose/code를 모방하거나 comparator를 완화하는 것만으로 복귀하지 않습니다.

## DEV-0008 — Restart 뒤 process-local CSRF key로 stale masked token을 거부

- Status: Verified
- Date: 2026-08-24
- Contracts: SYS-009
- Reference profile/backend: Django 6.1 / CPython 3.14.3 / SQLite 3.50.4 exact profile;
  GoDj SQLite and PostgreSQL 17.10 actual
- Related ADR/work/evidence:
  [ADR-0047](adr/0047-explicit-single-runtime-system-state.md),
  [GDJ-0045](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0045-durable-single-runtime-system-state-and-article-restart.md),
  [Local EVID-127](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260825-127--gdj-0045-durable-system-state-frozen-local-checkpoint),
  [Corrected refreeze EVID-128](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260825-128--gdj-0045-first-hosted-lock-failures-and-corrected-local-refreeze),
  [Hosted EVID-129](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260825-129--gdj-0045-corrected-exact-head-hosted-completion),
  [ADR-0048](adr/0048-database-coordinated-system-state-and-shared-csrf-key-ring.md),
  [GDJ-0046](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0046-database-coordinated-multi-runtime-system-state-and-shared-csrf-keys.md),
  [Phase E EVID-133](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260826-133--gdj-0046-phase-e-frozen-source-and-corrected-local-final),
  [Hosted EVID-134](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260826-134--gdj-0046-corrected-exact-head-hosted-completion)

### Django의 관찰 가능 동작

Django의 accepted CSRF token은 cookie secret과 masked token의 secret이 일치하는지 검증합니다. Process A에서 받은 같은 CSRF
cookie와 masked token을 process B에 전달해도 secret이 유지되면 unsafe request가 수용됩니다. SYS-009 independent reference가
이 public behavior를 separate process와 file-backed DB에서 잠급니다.

### GoDj에서 채택한 동작

Client가 보존한 독립 CSRF cookie secret은 restart 뒤에도 남지만 masked token은 process-local CSPRNG key로 서명됩니다. Restart 뒤
process A의 token은 process B에서 403과 Article mutation 0으로 거부합니다. 같은 authenticated cookie로 safe GET을 수행해
process B가 새로 만든 token은 unsafe mutation에 성공합니다.

Actual은 stale POST 직전에 process B cookie jar의 CSRF cookie가 process A의 cookie와 byte-equal함을 증명하고, safe GET 뒤에도
같은 cookie secret이 유지된 상태에서 masked token만 교체됐음을 확인해야 합니다. Cookie 누락·회전 또는 새 secret 발급으로 인한
403은 이 deviation의 증거로 인정하지 않습니다.

계획한 sparse selector는 SYS-009 stale-token lane의 다음 네 값뿐입니다.

- `result.pre_restart.accepted`: `true` → `false`
- `result.pre_restart.status`: success status → `403`
- `db_state.pre_restart.article_delta`: `1` → `0`
- `metrics.pre_restart_mutations`: `1` → `0`

Fresh-token lane과 auth/session/permission/DB state의 나머지 값은 locked reference와 같아야 합니다. Exact oracle/actual은 이
네 selector 외 unexpected difference 0을 검증했습니다.

### 이유와 고려한 대안

Signing key까지 durable하게 저장하거나 deployment-shared ring을 주입하면 restart 전 masked token을 수용할 수 있지만 key rotation,
multi-instance 배포와 secret lifecycle을 함께 결정해야 합니다. GDJ-0045의 첫 single-runtime durable state는 restart가 기존 masked
token의 trust boundary를 끊고 safe request에서 remask하는 좁은 zero-config 정책을 채택했습니다. 이후 Accepted ADR-0048/GDJ-0046은
explicit active/validation key ring을 별도 opt-in 경계로 구현했지만 zero-config 동작과 이 deviation을 제거하지 않았습니다.

### 사용자·데이터·migration 영향

Server restart 직후 열린 page가 이전 token으로 보낸 첫 unsafe request는 403이 될 수 있습니다. Session/cookie는 살아 있으므로
safe refresh로 새 token을 받은 뒤 작업을 재시도할 수 있습니다. Rejected request의 Article/audit mutation은 0입니다.

### backend/concurrency/security 영향

SQLite/PostgreSQL 차이는 없고 raw CSRF cookie/token/key는 DB audit, observation, error와 log에 포함하지 않습니다. 이 decision
자체는 zero-config one-runtime sequential restart만 다룹니다. Explicit shared ring을 구성한 cooperative multi-runtime deployment는
SYS-019에서 cross-Runtime/staged-rotation을 검증하지만, 구성하지 않은 Runtime은 계속 이 DEV-0008 의미를 따릅니다.

### 구현과 검증 조건

- SYS-009 independent Django reference와 oracle-blind Go actual을 distinct OS process로 생성
- Exact sparse policy가 stale-token 네 selector만 허용하고 fresh-token extra difference를 거부
- Stale token은 403/Article·audit mutation 0, fresh token은 expected mutation 1
- Raw cookie/token/key의 artifact, DB audit, stdout/stderr/temp leak 0
- ADR-0047 Accepted, EVID-127/128 local gates와 EVID-129 exact hosted matrix 통과로 `Verified`

### 복귀 또는 supersede 조건

Default configuration 자체를 persistent/shared key policy로 바꾸고 그 migration·rotation·secret-provider 경계를 별도 ADR에서
채택할 때만 Django behavior로 복귀하거나 새 deviation으로 supersede합니다. ADR-0048의 explicit opt-in ring만으로는 zero-config
SYS-009를 supersede하지 않습니다. Comparator를 완화하거나 stale-token case를 삭제해서 통과시키지 않습니다.

## DEV-0009 — Bearer 실패 challenge는 RFC 6750 error 의미를 명시

- Status: Verified
- Date: 2026-08-27
- Contracts: AUT-012, AUT-013, AUT-015
- Reference profile/backend: DRF 3.18.0 / Django 6.1 / CPython 3.14.3 / SQLite 3.50.4 exact profile;
  GoDj SQLite and digest-pinned PostgreSQL 17.10 actual
- Related ADR/work/evidence:
  [ADR-0049](adr/0049-first-party-bff-and-bearer-api-authentication.md),
  [GDJ-0047](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0047-api-authentication-profiles-and-bearer-article-api.md),
  [EVID-138](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260827-138--gdj-0047-corrected-exact-head-hosted-completion)

### Django의 관찰 가능 동작

DRF 3.18 `TokenAuthentication`의 Bearer-keyword exact observation은 syntactically valid unknown/inactive token을
401로 거부하면서 response detail code를 `authentication_failed`, `WWW-Authenticate`를 parameter 없는 `Bearer`로
반환합니다. Authenticated principal의 permission 거부는 403 `permission_denied`이며 challenge가 없습니다. Session
cookie가 함께 있어도 invalid Bearer가 선택된 AUT-015 lane은 unknown token과 같은 401
`authentication_failed` + `Bearer` 결과입니다.

### GoDj에서 채택한 동작

GoDj strict Bearer resource-server profile은 HTTP status와 mutation 의미를 유지하면서 RFC 6750 error category를 fixed
challenge에 명시합니다. Unknown/inactive credential은 401 JSON `not_authenticated`와
`Bearer error="invalid_token"`, authenticated principal의 permission 부족은 403과
`Bearer error="insufficient_scope"`를 반환합니다. Session cookie가 있어도 invalid Bearer를 session profile로
fallback하지 않습니다.

Sparse expectation은 다음 일곱 `result` replacement만 허용합니다.

- AUT-012 `[0].response.error_codes.detail`:
  `authentication_failed` → `not_authenticated`
- AUT-012 `[0].response.www_authenticate`:
  `Bearer` → `Bearer error="invalid_token"`
- AUT-012 `[1].response.error_codes.detail`:
  `authentication_failed` → `not_authenticated`
- AUT-012 `[1].response.www_authenticate`:
  `Bearer` → `Bearer error="invalid_token"`
- AUT-013 `www_authenticate`: `null` → `Bearer error="insufficient_scope"`
- AUT-015 `[1].response.error_codes.detail`:
  `authentication_failed` → `not_authenticated`
- AUT-015 `[1].response.www_authenticate`:
  `Bearer` → `Bearer error="invalid_token"`

DB/token-table selector는 없으며 valid credential, missing/unsupported credential, Article mutation, verifier count와
나머지 result/metrics는 locked reference와 같아야 합니다.

### 이유와 고려한 대안

DRF의 generic authentication failure vocabulary를 그대로 복제하는 안보다 RFC 6750의 resource-server error category를
명시하면 client가 missing credential, invalid token과 insufficient scope를 status/challenge에서 구분할 수 있습니다. Dynamic
realm/scope/description/URI를 반사하거나 verifier error text를 노출하는 안은 credential·permission leakage surface를 넓히므로
채택하지 않았습니다. 한 endpoint에서 Session과 Bearer를 순서대로 시도하는 안도 invalid Bearer downgrade와 CSRF ownership을
모호하게 하므로 채택하지 않았습니다.

### 사용자·데이터·migration 영향

Client가 보는 401/403 status와 성공/실패의 Article durable state는 reference와 같습니다. 차이는 invalid token과 permission
denial response의 fixed JSON detail category/challenge입니다. Raw bearer, permission 이름과 verifier cause는 포함하지 않습니다.
Schema, migration, session row와 token table을 추가하거나 변경하지 않습니다.

### backend/concurrency/security 영향

이 차이는 persistence backend와 무관한 request authentication 경계입니다. SQLite Article E2E와 digest-pinned Linux/amd64
Go 1.26.5 + PostgreSQL 17.10 Article Bearer E2E normal/race/CGO0 및 two-process attestation이 통과했습니다. Bearer adapter는
cookie/query/body fallback과 CSRF를 사용하지 않고, redacted opaque token과 injected verifier만 소유합니다. JWT/opaque token
발급, refresh family, OAuth/OIDC, key rotation/revocation과 production BFF는 이 deviation의 범위가 아닙니다.

### 구현과 검증 조건

- Manifest는 AUT-012/013/015만 `deviation`이고 각각 exact `decision=DEV-0009`, `derived=false` provenance를 가짐
- `godj-api-authentication-deviation-expected.json`은 위 일곱 result replacement만 exact order/type/value로 소유
- Code-owned DEV-0009 policy는 selector/status/provenance의 누락·추가·중복과 unknown decision을 actual 생성 전에 fail-closed
- Oracle/expected/deviation fixture를 읽지 않는 GoDj actual이 exact 10/10, unexpected difference 0으로 로컬 통과
- SQLite와 PostgreSQL Article Bearer user-flow E2E, PostgreSQL two-process attestation 및 affected
  normal/race/CGO0/vet/generate와 `make godj-conformance` 통과
- EVID-136 initial local final 뒤 first hosted run `33044776835`가 26 jobs success/1 macOS Intel outer-timeout으로 종료됨
- EVID-137의 Intel-only 45-minute correction, attestation recapture와 corrected full `make ci`, Linux/386,
  1,077-file external archive 통과
- Corrected submitted head `5f97fa8...`, tree `2b53c031...`의 EVID-138/CI #155 run `33049861740`이 exact
  27/27 jobs·360/360 steps success, failure/cancel/skip/annotation 0으로 통과
- ADR-0049 Accepted와 terminal evidence를 근거로 `Verified`

### 복귀 또는 supersede 조건

DRF generic challenge parity가 RFC 6750 error category보다 우선해야 한다는 제품 근거가 생기거나 더 넓은 standardized problem
details/authentication profile이 채택되면 새 ADR/deviation으로 supersede합니다. Locked DRF oracle을 수정하거나 comparator에서
challenge/detail을 무시해 복귀하지 않습니다.

## DEV-0010 — GoDj migration writer의 current format과 안정 오류 taxonomy

- Status: Verified
- Date: 2026-08-30
- Contracts: MIG-103, MIG-104, MIG-105, MIG-106, MIG-107
- Reference profile/backend: Django 6.1 / SQLite 3.50.4 exact profile의 MIG-103..106;
  GDJ-0138에서 갱신한 GoDj decision oracle의 MIG-107; GoDj SQLite와 PostgreSQL 17.10 actual
- Related ADR/work/evidence:
  [ADR-0052](adr/0052-project-linked-deterministic-makemigrations.md),
  [GDJ-0050](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0050-project-linked-deterministic-makemigrations.md),
  [EVID-150](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-150--gdj-0050-phase-d-postgresql-product-publication-and-external-consumer-checkpoint),
  [EVID-151](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-151--gdj-0050-first-hosted-diagnostic-and-frozen-local-final),
  [EVID-152](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-152--gdj-0050-corrected-head-hosted-failure-and-test-harness-refreeze),
  [EVID-153](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260830-153--gdj-0050-corrected-exact-head-hosted-completion)

### Django 또는 Phase-A decision oracle의 관찰 가능 동작

Django MIG-103은 관찰한 새 `ForeignKey`의 `on_delete`를 `CASCADE`로 기록합니다. MIG-104는 operation 이름을 이어 붙인
`0002_category_article_summary_article_category`를 사용합니다. MIG-105/106은 app-local Python migration directory의
`__init__.py`, `0001_initial.py` roster와 사람이 읽는 다중 행 command output을 관찰합니다.

MIG-107의 독립 Python 기준은 GoDj가 거부할 변경을 다룹니다. 지원 범위 밖의 필드 변경, 같은 앱에서의 모호한 모델 교체, 기본키 교체, 백필 없는 필수 필드 추가를 `unsupported_delta`, noncanonical applied leaf를 `noncanonical_leaf`로 분류합니다. GDJ-0085에서 지원하는
self/cyclic 관계를 거부 case에서 제외하고 backfill 없는 required field 추가로 교체했습니다. 현재 독립 Python decision을
실행하여 MIG-107 관찰만 다시 기록했으며 같은 artifact의 나머지 11개 관찰과 Django profile은 그대로 보존합니다.
GDJ-0138은 non-PK field removal을 지원하므로 해당 거부 사례를 `primary_key_replacement`로 교체했습니다. 독립 Python
decision에서 이 관찰만 재생성하고 나머지 관찰·profile이 같음을 확인했습니다. `512c17f1`의 원격 실행에서 이 거부 사례를 포함한 writer 계약 12건이 DEV-0010의 기대와 일치했다. [현재 계약 검증](status/TEST_EVIDENCE.md#512c17f1-생성물과-공통-호환성)

### GoDj에서 채택한 동작

MIG-103의 GoDj 선언은 같은 앱과 다른 앱을 참조하는 두 FK에 각각 `PROTECT`를 지정한다. Writer는 선언의 삭제 정책을 definition에 보존하고, semantic input digest에서
`0002_auto_7fb2bf122b7c` 같은 결정적 successor 이름을 만듭니다. Migration file은 project-owned flat root의
`<app>_<name>.godj.json`이고 read-only/clean 결과와 candidate roster는 bounded canonical JSON 한 줄로 출력합니다. Python
package marker나 `.py` source를 만들지 않습니다.

MIG-107 actual은 production API가 소유하는 안정된 code만 노출합니다. GDJ-0085는 self/cyclic 모델의 자동 계획을 구현했으므로
현재 Go-owned 거부 목록의 `self_or_cyclic_relation`을 `required_field_without_backfill`로 교체합니다. GDJ-0138에서는
`field_removal` 대신 `primary_key_replacement`를 거부합니다. M1에서 설치된 앱의 명확한 모델 제거를 지원하면서 모델 거부 사례를 `ambiguous_model_replacement`로 갱신했습니다. 나머지 미지원 변경과 noncanonical leaf를 포함한 일곱 case는
`unsupported_change`입니다. Go-owned 기준의 재생 일치를 별도 검사하고,
code selector만 제품 error taxonomy로 변환합니다. Raw cause, path 또는 secret을 error code로 반사하지 않습니다.

Sparse expectation은 result dimension의 exact 열아홉 replacement만 허용합니다.

- MIG-103: 두 `on_delete` selector의 `CASCADE` → `PROTECT`
- MIG-104: migration name 한 selector의 semantic Django name → digest-derived GoDj name
- MIG-105: dry-run의 before/after flat roster와 canonical JSON output 세 selector
- MIG-106: clean/check 두 case의 before/after flat roster와 canonical JSON output 여섯 selector
- MIG-107: 일곱 case의 Go-owned decision-oracle code → stable production error code

Exit status, candidate/write/DB-open count, no-mutation, dependency/operation payload, interruption/resume와 나머지 result/metrics는
locked reference와 같아야 합니다.

GDJ-0085의 독립 Django 6.1 autodetector/SQLite 관찰은
[별도 raw reference](../internal/migrationgraphtest/testdata/django-autodetect61.json)에 보존합니다. Django는 관계를 뒤에 붙이는
historical field order와 `0002_initial` 같은 이름을 만들 수 있습니다. GoDj는 선언의 model/field 순서를 BeforeField로 보존하며
기존 결정적 이름 규칙을 사용합니다. 비교는 정확한 이름별 field/constraint graph와 실제 관계 값에 적용하고, GoDj의 field order는
독립 선언 순서와 따로 대조합니다. Raw plan이나 Django의 historical order를 고치지 않습니다. Populated required Add 실패 뒤
삭제된 ID의 상한은 Django remake와 GoDj native Add에서 다를 수 있으며, 상한을 보존하는 기존 DEV-0013 정책을 유지합니다.

### 이유와 고려한 대안

MIG-103의 GoDj 선언에 `CASCADE`를 대입하면 입력이 요청한 삭제 동작이 바뀐다. Python migration 파일을 그대로 생성하는 방식도 프로젝트가 채택한 데이터 전용 definition과 맞지 않는다. Human-readable stdout을 별도 기본
format으로 추가하면 automation contract가 이중화됩니다. Phase-A 전용 세분 taxonomy를 public error로 유지하는 안도 internal
detector 구조를 외부 ABI로 고정하므로 채택하지 않았습니다.

### 사용자·데이터·migration 영향

MIG-103의 Django 입력은 `CASCADE`, GoDj 입력은 `PROTECT`를 명시한다. GoDj의 FK는 `PROTECT`, `CASCADE`, nullable 필드의 `SET_NULL`을 표현한다. [Django 비교 입력](../conformance/runners/django/migration_writer_scenarios.py) · [GoDj 비교 입력](../conformance/runners/godj/migration_writer_scenarios.go) · [관계 선언 검사](../schema/ir/normalize.go)

같은 선언과 이력으로 writer를 다시 실행하면 기존 파일이 보존된다. 현재 writer는 지원하는 속성·관계·제약 변경과 기본 키가 아닌 필드의 제거를 계획한다. `RemoveField`의 역방향은 열의 선언과 논리적 위치를 복원한다. 정방향에서 삭제한 행별 값은 소실된다. 이름 변경인지 구분할 수 없는 필드 교체와 기본 키 제거는 자동 계획에서 거부한다. [지원하는 변경과 조건](adr/0052-project-linked-deterministic-makemigrations.md) · [변경 감지](../internal/migrationautodetect/detect.go) · [필드 제거](../migrations/remove_field.go)

### backend/concurrency/security 영향

Writer planning/publication은 DB-free이고 supported local filesystem의 retained root, directory-inode lock, fresh plan/CAS와
recoverable no-replace publication을 사용합니다. SQLite와 PostgreSQL 17.10 generated migrate/no-op/restart actual, PostgreSQL
normal/race/CGO-disabled, repository-external public module flow가 Phase D에서 통과했습니다. DSN/password, raw build input과
temporary protocol은 stdout/stderr/artifact에 남기지 않습니다.

### 구현과 검증 조건

- Manifest는 MIG-103..107만 `deviation`이고 각각 exact `decision=DEV-0010`, `derived=false` provenance를 가짐
- `godj-migration-writer-deviation-expected.json`은 위 열아홉 result replacement만 exact order/type/value로 소유
- Code-owned DEV-0010 policy가 selector/status/provenance의 누락·추가·중복과 unknown decision을 actual 전에 fail-closed
- Oracle/expected/deviation fixture를 읽지 않는 GoDj actual이 MIG-099..110 exact 12/12, unexpected difference 0으로 통과
- MIG-099/100/101/102/108/109/110은 `passing`, MIG-103..107은 이 Verified deviation으로 product aggregate에 포함
- PostgreSQL 17.10 normal/race/CGO-disabled actual과 repository-external public API/project runner flow 통과
- Predecessor full `make ci`, Linux/386 compile-only/relation/archive는 EVID-151에서, workflow correction 뒤 current
  source-bound attestation/focused refreeze는 EVID-152에서 통과
- Exact submitted tree `48994a0...`는 EVID-153/CI #171 run `33280434425`의 source 변경 없는 failed-job rerun 뒤
  effective 41/41 jobs·464/464 steps, failure/cancel/skip/annotation 0과 PostgreSQL 각 21/21/0으로 terminal 검증

### 복귀 또는 supersede 조건

MIG-103 비교 입력의 삭제 정책, migration 파일 형식·이름 또는 공개 오류 분류가 바뀌면 영향을 받는 selector와 이 결정을 다시 검토한다. MIG-107의 Phase-A decision oracle을 Django 관찰로
재분류하거나 comparator에서 file/output/error selector를 무시해 복귀하지 않습니다.

## DEV-0011 — DateTime 입력의 NUL을 거부하고 문자열 전체를 해석

- Status: Verified
- Date: 2026-09-19
- Contracts: GDJ-0074의 직접 Form 관찰 roster; 기존 manifest의 passing contract로 계산하지 않음
- Reference profile/backend: locked Django 6.1 / Python 3.14.3 / UTC Form, DB 독립
- Related ADR/work/evidence: [ADR-0061](adr/0061-datetime-field-and-canonical-instant-values.md), [GDJ-0074](../work/0074-datetime-field-and-model-time-values.md), [실행 증거](status/TEST_EVIDENCE.md)

### Django의 관찰 가능 동작

고정 환경에서 `2026-09-19T03:34:56Z` 뒤 NUL 문자를 붙인 입력도 valid다. Python datetime parser가 NUL 뒤를 무시하며
같은 시각을 반환한다. Required/optional 두 관찰 모두 원본 fixture에 그대로 보존한다.

### GoDj에서 채택한 동작과 이유

GoDj의 Form과 JSON DateTime parser는 NUL과 그 뒤의 suffix를 포함한 입력을 invalid로 거부한다. 문자열 전체를 해석하는 기존
입력 검증 경계와 일치시키고, 서로 다른 소비자가 잘린 문자열과 전체 문자열을 다르게 해석하는 상황을 만들지 않는다.
Reference의 잘린 입력 수용을 재현하는 대안은 채택하지 않는다. 정상 ISO 시각·빈 입력·offset의 의미는 이 결정으로 바뀌지 않는다.

### 영향과 검증 조건

미배포 새 필드이므로 기존 저장 데이터의 migration은 없다. 양 DB에는 parser를 통과한 같은 typed 값만 전달하며 transaction·concurrency
정책은 변경하지 않는다. Go 비교는 NUL 2건을 parity 성공으로 세지 않고 deviation 전용 assertion으로 invalid를 요구한다.
추가 parser 회귀는 NUL 뒤 garbage도 거부하는지 확인한다. 일반 locale/DST 등 아직 구현하지 않은 문법은 이 deviation의 범위가 아니다.
Upstream의 NUL 수용이 바뀌면 고정 fixture와 reference 버전을 함께 검토하고 이 기록을 supersede한다.


## DEV-0012 — Choice JSON 입력도 scalar type을 유지

- Status: Verified
- Date: 2026-09-19
- Contracts: GDJ-0076의 직접 choice 입력 roster; 기존 manifest contract의 parity로 계산하지 않음
- Reference profile/backend: locked Django 6.1 / DRF 3.18.0, DB 독립 입력 검증
- Related ADR/work/evidence: [ADR-0063](adr/0063-model-choices-and-metadata-only-migrations.md), [GDJ-0076](../work/0076-model-choices-and-metadata-migrations.md), [실행 증거](status/TEST_EVIDENCE.md)

Django model에서 파생한 DRF Integer ChoiceField는 선택값 0이 있으면 JSON 문자열 `"0"`도 정수 0으로 받는다.
그 밖의 잘못된 scalar 종류는 membership 비교 중 invalid_choice로 분류한다. 원본 입력과 결과는
[독립 관찰](../schema/testdata/choices-django61.json)에 그대로 보존한다.

GoDj의 choice serializer는 기존 JSON scalar type 경계를 유지한다. Integer choice는 JSON integer, String choice는 JSON string만
받으며 종류 불일치는 type이다. 선언한 nullability의 null 처리는 별도다. 타입이 맞고 membership이 다르면 invalid_choice다.
문자열 숫자 coercion을 추가해 OpenAPI integer enum과 실제 서버의 수용 입력이 달라지는 대안은 채택하지 않는다.
Form은 HTML 문자열 표현을 받으므로 독립 Django Form 결과와 따로 대조한다.

비교 테스트는 serializer의 type 차이를 명시적으로 검사한다. 이를 DRF parity로 집계하지 않는다.
현재 typed schema·generated client·서버 parser가 같은 입력 영역을 유지하는지 확인하고, 정수 JSON 문자열을 공개적으로
수용하는 정책을 채택할 때에는 해당 세 경계와 이 기록을 함께 변경한다. 환경별 완료는 TEST_EVIDENCE를 따른다.


2026-09-26, GDJ-0099의 Ticket `labels` integer-list JSON 입력에도 같은 strict scalar 정책을 적용했다.
고정 DRF PrimaryKeyRelatedField(many=True, pk_field=IntegerField)의 숫자 문자열·정수형 소수 coercion과
빈 object 수용 등 12개 관찰은 [SQLite](../examples/helpdesk/testdata/ticket-collection-django61-drf318-sqlite.json)·
[PostgreSQL](../examples/helpdesk/testdata/ticket-collection-django61-drf318-postgres.json)의 `coercions`에 별도 보존한다.
GoDj는 JSON 배열과 int64 정수 원소만 받는다. 문자열/소수/bool/중첩 값은 type, null 원소는 null이며 원소 index를 붙인다.
소속 Category 밖·없는 key의 애플리케이션 진단은 labels/invalid_choice다. DRF의 invalid·does_not_exist taxonomy와
같다고 주장하지 않는다. 48개 canonical 관찰에서는 수용/거부·오류 field·최종 행/집합·retained identity를 비교한다.
진단 code 동등성이나 더 넓은 DRF coercion을 그 48개 PASS에 포함하지 않는다.
Typed OpenAPI와 독립 생성 client가 같은 exact int64·생략/빈 배열 영역을 사용하며 별도 migration은 필요 없다.
넓은 입력을 채택할 때 serializer·OpenAPI·client와 이 기록을 함께 바꾼다. 기준과 source별 검증은
[ADR-0075](adr/0075-many-to-many-storage-and-mutation-ownership.md#ticket-컬렉션의-실제-저장과-transport)와 TEST_EVIDENCE를 따른다.


## DEV-0013 — Credential session의 Go 표현과 invalid identity 정리

- 상태: accepted; 구현·환경별 검증은 [GDJ-0100](../work/0100-multi-user-credential-and-session-lifecycle.md)과 [Evidence](status/TEST_EVIDENCE.md)에서 구분
- 기준: 고정 Django 6.1의 User·실제 session/auth middleware, 독립 양 DB 관찰
- 범위: [ADR-0076](adr/0076-credential-snapshots-and-session-binding.md)의 서버 세션 credential binding

비밀번호 교체·재해싱 후 이전 세션 거부, 권한·username 변경의 다음 요청 반영은 독립 관찰과 비교한다.
[SQLite](../web/sessionauth/testdata/credential-session-django61-sqlite.json)와
[PostgreSQL](../web/sessionauth/testdata/credential-session-django61-postgres.json)는 기존 session 행의 존재도 정규화로 지우지 않는다.
Django의 비활성 사용자는 anonymous가 되지만 기존 DB session 행이 남는다. GoDj는 기존 invalid-principal 정책에 따라
그 행도 폐기하며 실패를 오류로 반환한다. 이 차이를 DB 부작용 parity로 집계하지 않는다.

GoDj stamp는 서버 내부의 ID·salted encoded-password digest이며 Django의 SECRET_KEY 기반 HMAC wire 형식이 아니다.
Django key fallback, password hash upgrade 정책·unusable password·현재 로그인 세션 보존과 password-reset flow를
이 단면의 지원으로 추론하지 않는다. ID-only 기존 세션은 재로그인이 필요하며 자동 승격하지 않는다.
기존 operator policy CAS의 전역 revocation은 여전히 유지한다. 모델 기반 multi-user policy와 권한 갱신은 별도 구현 조건이다.

[독립 login lifecycle 관찰](../conformance/runners/django/login_lifecycle_reference.py)과 두 backend fixture는
last_login/세션 저장 실패 및 인증 뒤 password/active 변경을 그대로 기록한다. GoDj의 저장 Identity binding은
last_login과 세션을 동일 transaction으로 확정하고 현재 credential/admission을 재검사한다.
Django의 시각만 남는 실패 또는 다음 요청에서 감지하는 stale credential과 의도적으로 다르다.
같은 계정 재로그인도 GoDj는 항상 ID를 회전한다. 계정 교체의 payload 삭제와 일반 login/access/logout 관찰은 비교한다.
자세한 소유권과 generic/legacy 범위는 [ADR-0076](adr/0076-credential-snapshots-and-session-binding.md#로그인-관찰과-세션-수립)을 따른다.

[독립 reset 관찰](../conformance/runners/django/password_reset_reference.py)의 credential/email 변경·만료 경계와
secret fallback은 비교하되 token wire 형식은 Go가 소유한다. Native의 `bindings.inactive`, `bindings.last_login_microsecond`,
`clock.future`가 true라는 관찰을 유지한다. GoDj는 현재 active/usable과 저장 시각 전체 정밀도를 검사하고 미래 발급을 거부한다.
Native `stale_confirmation`의 두 성공과 profile/active 복구도 원본에 남긴다. GoDj는 마지막 token 재검사로 하나만 저장하며
password/현재 revision만 patch하고 session 폐기·audit까지 원자 처리한다. 메일·HTTP reset 소비자 parity는 별도 조건이다.

## DEV-0014 — Superuser와 canonical permission 경계

- 상태: accepted design; 핵심 구현 중, 소비자 전환·환경별 검증은 [GDJ-0100](../work/0100-multi-user-credential-and-session-lifecycle.md)과 [Evidence](status/TEST_EVIDENCE.md) 참조
- 기준: 고정 Django 6.1 User/ModelBackend, [독립 runner](../conformance/runners/django/identity_reference.py)
- 범위: [ADR-0076](adr/0076-credential-snapshots-and-session-binding.md)의 Principal.Has와 명시적 permission API

Active superuser는 등록되지 않은 canonical permission도 허용하고, staff는 model permission을 자동 부여하지 않는다.
Inactive는 어떤 permission도 허용하지 않는다. 이 결과와 active staff의 Admin 진입은 Django 관찰을 따른다.
단, Django의 active superuser는 `has_perm("not-a-permission")`도 true다. GoDj는 기존 lowercase dotted permission 문법을
superuser에게도 적용한다. `Principal.Has`는 false, permission 선언/검증 API는 invalid input을 반환한다.
차이를 허용하는 관찰은 `observations.roles.101.malformed_permission`과 `observations.roles.111.malformed_permission`뿐이다.
전체 role·권한·inactive·Admin gate의 차이를 이 항목으로 면제하지 않는다. 실제 Django capture의 true 값도 그대로 보존한다.

`Principal.Permissions()`는 명시적 grant snapshot이며 Django superuser의 전체 등록 permission 열거 API와 같은 기능이 아니다.
Catalog enumeration·관리 API의 후속 구현을 이 반환값으로 대체하지 않는다.


## DEV-0015 — Slug JSON의 절대 문자열 끝

- 상태: accepted; 구현·환경별 실행은 [GDJ-0105](../work/0105-slug-fields-and-indexed-article-addresses.md)와 [Evidence](status/TEST_EVIDENCE.md) 참조
- 기준: 고정 Django 6.1/DRF 3.18.0/Python 3.14.3
- 범위: [ADR-0084](adr/0084-slug-fields-and-column-index-ownership.md)의 ASCII SlugField JSON 입력

DRF ASCII SlugField의 `$`는 `trim_whitespace=False`일 때 단일 마지막 LF 앞에서도 일치한다.
독립 fixture의 `serializers.untrimmed.newline_end`는 원문 `plain\n`을 성공으로 보존한다.
GoDj는 Django의 Slug validator/Form과 같은 절대 끝 의미를 JSON에도 적용하여 이 경우 `invalid`로 거부한다.
정상 trim profile과 Unicode profile의 결과를 이 예외로 면제하지 않는다. 테스트는 native의 수용 관찰과 Go의 거부를
모두 명시적으로 확인하며 해당 사례를 DRF parity로 집계하지 않는다.

JSON의 NUL은 기존 전역 값 경계에서 거부한다(두 입력 × 여덟 profile). Native validator의 `None`→`"None"`
coercion은 Go string validator의 입력 범위 밖이고, Form/JSON의 null 처리는 별도로 비교한다.
