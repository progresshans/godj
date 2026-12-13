# 단일 값 관계 표현식의 독립 기준

`observe.py`는 synthetic `input.json`만으로 고정 Django 6.1의 외부 결과를 관찰한다.
Go 구현·출력·기대값을 읽지 않는다. Source는 Django commit
`fe0a859f537d4238cf49fca39073513206f83122`, BSD-3-Clause이며 관련 18개 설치 module을
`source-verification.json`의 upstream URL·byte 수·SHA-256과 대조한다. 전체 wheel source 동일성의 주장은 아니다.

Python 3.14.10·Django 6.1·psycopg 3.3.6과 PostgreSQL 17.10(`server_version_num=170010`)을 요구한다.
의존성은 [고정 uv profile](../../../reference/related-expressions/pyproject.toml)과 lock이 소유한다.
SQLite의 실제 native 버전·OS/architecture·locale/TZ는 출력에 기록한다. SQLite 임시 파일 또는 고유 PostgreSQL schema를
소유하고 각 관찰의 transaction을 rollback하며 전체 저장 전후 동일성과 종료 뒤 정리를 요구한다.

기존 17개 사례는 optional forward/chain·reverse OneToOne/mixed 경로, 두 computed 값 비교·NOT·NULL 포함 OR,
CASE의 값/조건, 그룹/조건부 Count·정렬/slice·DISTINCT·전역 숫자 집계와 Decimal/Duration/Float/Boolean 값을 다룬다.
문자열 사례 4개는 같은 관계의 길이·대소문자·양쪽과 각 방향 공백 제거·뒤집기, 필터와 정렬, 그룹별 개수,
리터럴 10개의 결과를 관찰한다. 데이터에는 SQL NULL, 빈 값, 한글, 결합 문자, 일반 공백·탭·줄바꿈 없는 공백이 들어 있다.
다중 인자 사례 6개는 관계 열을 연결·치환·절단한 결과와 검색, 계산한 그룹 키, 실제 그룹 크기를 사용한 절단,
리터럴 10개와 위치·길이 조합 10개의 결과 및 SQLSTATE를 포함한다. Django의 64비트 정수 식에
`Cast(..., IntegerField())`를 적용해 실제 PostgreSQL 위치 인자의 범위를 대조한다.
반복과 채움 4개 사례는 직접 입력·명시적 값 표현식, 20개 입력에 대한 세 함수, 관계 열과 그룹별 개수의 결과를 대조한다.
음수 폭을 열이나 식에서 읽을 때 두 DB의 차이를 유지한다. 세 함수를 각각 실행해 PostgreSQL에서 한 함수의 NUL 거부가 다른 두 함수의 결과를 가리지 않게 한다.
`expansion_control`에는 세 함수가 각각 만든 1,048,577바이트의 길이만 기록한다. 같은 입력에서 GoDj가 오류를 반환하는
[DEV-0028](../../../../docs/DEVIATIONS.md#dev-0028--문자열-반복과-채움의-결과-크기)은 아래 동등성 비교에 넣지 않는다.
정수는 JSON 정수, Decimal은 정규 문자열, Duration은 정확한 microsecond 정수로 기록한다.
Backend별 결과를 섞지 않고 같은 backend의 Go 소비자 결과와 대조한다.

현재 CI는 PostgreSQL 일반·race·CGO=0의 `core-consumers-2`에서 다음 두 DB의 원본을 생성하고 Go와 대조한다.

```sh
uv sync --project conformance/reference/related-expressions --frozen
uv run --project conformance/reference/related-expressions --frozen python \
  conformance/runners/django/related_expression_reference/observe.py \
  --vendor sqlite --output "$RUNNER_TEMP/related-expression-reference/django61-sqlite.json"
uv run --project conformance/reference/related-expressions --frozen python \
  conformance/runners/django/related_expression_reference/observe.py \
  --vendor postgres --output "$RUNNER_TEMP/related-expression-reference/django61-postgres.json"
```

PostgreSQL URL은 해당 CI owner가 환경변수 `GODJ_TEST_POSTGRES_URL`로 제공한다. 출력에는 URL이나 credential을 저장하지 않는다.
`TestGeneratedRelatedExpressions`는 `GODJ_RELATED_EXPRESSION_REFERENCE_DIR`에서 같은 실행의 두 파일을 읽고
현재 observer/input/manifest hash·31개 순서·최상위 관측 성공·storage 보존/정리를 확인한다. 예상하는 DB 오류는 해당 위치 입력의 결과로 대조한다.
Native owner의 잘리지 않은 Go child JSON events도 `godj-related-native.jsonl`로 같은 artifact에 보존한다.
두 root와 양 DB의 runtime/reference 전체 102개 run/pass·skip 0, 별도 부모의 잘못된 사용 11개에 대한 컴파일 거부를 요구한다.
Portable 실행은 reference test 자체를 구성하지 않고 native invariant 검사를 실행하며 독립 기준 대조로 계산하지 않는다.
환경별 실제 실행 결과는 [TEST_EVIDENCE](../../../../docs/status/TEST_EVIDENCE.md)에 기록한다.
