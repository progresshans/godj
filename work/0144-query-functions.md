# GDJ-0144 모델 조회 함수

Q2의 함수군을 공통 Query AST에서 구현하고 실제 데이터의 타입·NULL·관계·그룹·후속 결과를 두 DB에서 검증한다.
선행 Q1의 명명 결과를 재사용한다. 명명한 모델과 관계 미리 읽기의 구현은 [PR #66](https://github.com/progresshans/godj/pull/66)에서 시작해 [#65](https://github.com/progresshans/godj/pull/65)로 통합했다. [실행 계획 Q2](../docs/EXECUTION_PLAN.md)

| 요구 | 구현 위치와 사용 경로 | 검증 |
|---|---|---|
| `Length`, `Lower`, `Upper`, `Trim`, `LTrim`, `RTrim`, `Reverse` | `query/function.go`의 단항 서명, `orm.Text`와 `DynamicExpression`. 모델 필드·리터럴·관계·annotation·선택 열을 받는다. | 잘못된 타입·다른 조회의 결과 열을 거부한다. 생성 앱에서 typed/dynamic 결과와 계획을 대조한다. |
| DB 고유 의미와 저장 | 각 backend의 함수 compiler. SQLite는 물리 TEXT와 UTF-8을 확인하고 PostgreSQL은 자체 text 연산을 실행한다. | 결합 문자·한글·빈 문자열·NULL·공백, 대소문자와 정렬, SQLite의 내장 NUL 및 PostgreSQL의 동일 입력 거부, UPDATE의 rollback을 검사한다. |
| 실제 모델 소비자 | Article 제목으로 표시 키와 글자 수를 조회한다. 별도 생성 앱은 nullable 관계에서 만든 표시값을 HTML과 JSON으로 제공한다. | 원문 보존, HTML 이스케이프, JSON `null`과 빈 값, 필터·정렬·그룹·MIN/MAX를 확인한다. [Article](../examples/article/articleapp/text_report_test.go) · [독립 앱](../codegen/consumertest/testdata/relatedexpression/text_test.go) |
| `Concat`, `StrIndex`, `Replace`, `Substr`, `Left`, `Right` | 공통 AST에서 인자 수·타입·NULL·소유권을 정한다. 각 backend가 문자 위치와 범위를 처리한다. | Article의 제목에서 검색어를 찾아 발췌한다. 생성 앱의 HTTP 검색, 그룹 개수로 정한 너비, 152개 값의 결합, 65,000자 치환 결과, 실제 쓰기와 롤백을 검증한다. [독립 소비자](../codegen/consumertest/testdata/relatedexpression/composed_text_test.go) · [실행 환경](../docs/status/TEST_EVIDENCE.md#q2-문자열-결합과-부분-추출) |

[단항 함수](https://github.com/progresshans/godj/pull/67)와 [다중 인자 함수](https://github.com/progresshans/godj/pull/68)를 함께 사용한다. [통합 검증](../docs/status/TEST_EVIDENCE.md#개발-빌드와-조회-통합)
생성 앱에서 명명한 문자열 결합 결과와 같은 행의 nullable 관계를 한 쿼리로 읽는다. 같은 대상을 공유하는 두 행, 빈 문자열과 대상 부재, 재조회 시 같은 캐시를 [실제 소비자](../codegen/consumertest/testdata/relatedexpression/composed_text_test.go)가 확인한다.

## 다음 범위

`Repeat`·`LPad`·`RPad`는 설계 단계다. 고정 Django에서 직접 입력한 음수와 값 표현식·열을 구분하고, 0·공백 생략·빈 채움·NULL·다중 바이트 문자와 DB별 오류 시점을 비교한다.
결과의 문자 수와 바이트 수를 구분하고 정수 변환·곱셈·덧셈 한계를 결과 할당 전에 확인한다. 관계와 그룹에서 얻은 너비, 실제 쓰기 실패와 롤백도 양 DB에서 검증한다.

`Ord`·`Chr`, MD5·SHA 계열과 collation 선택은 DB별 허용 범위와 오류를 기록한다.
이후 수치·형 변환·NULL·JSON·통계 함수와 Q2의 tuple membership·집합 연산·컬렉션 조회를 이어간다.
문자열 transform을 lookup 경로에 조합하는 요구는 Q2의 lookup 범위에서 검증한다. 명명 결과를 이용한 쓰기는 Q3가 소유한다.

[Django 함수 목록](https://docs.djangoproject.com/en/6.1/ref/models/database-functions/#text-functions) · [실행 원본과 환경](../docs/status/TEST_EVIDENCE.md#q2-문자열-함수)
