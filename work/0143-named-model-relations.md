# GDJ-0143 명명한 모델의 관계 조회와 Q2 후속 순서

Q1에서 남긴 모델 annotation과 관계 조회를 [PR #66](https://github.com/progresshans/godj/pull/66)에서 연결한다. 한 행에 모델, 계산된 값,
연관 모델을 함께 반환한다. 실제 사용자는 생성된 모델의 기존 접근자로 작성자·분류·라벨을 읽는다.
[실행 계획 Q2](../docs/EXECUTION_PLAN.md) · [사용 예](../docs/DEVELOPER_EXPERIENCE.md#모델의-계산값과-관계-미리-읽기)

| 요구 | 담당 코드 | 검증과 상태 |
| --- | --- | --- |
| 이름이 있는 모델과 단일 관계 조인 | `orm/annotation.go`, `orm/annotation_relations.go`, `orm/select_related_query.go` | scalar·alias·관계 집계, nullable FK와 역방향 OneToOne을 생성 앱에서 실행한다. |
| 다대다 일괄 조회·페이지·실패 후 재시도 | `orm/result_query.go`, `orm/result_page.go`, 기존 prefetch 실행기 | 부모 커서 종료, 빈 페이지, 차용 세션 만료, 자식 실패 후 캐시, 전체 및 재조회 SQL 수를 양 DB에서 검사한다. |
| 프로젝트 소유권과 DTO 경계 | `codegen/project_facade_annotations.go`, `orm/derived_result.go`의 기존 결과 단계 | 두 호출 순서, 외부 선택자 거부, DTO·Count·Exists·Derive와 첫 집계의 논리적 그룹을 검사한다. |
| 독립 비교 | `conformance/runners/django/collection_aggregate_reference/observe.py`, 생성 소비자 | 동일 입력의 티켓과 중복·NULL 연결을 사용한다. 각 DB의 Django가 읽은 실제 분류·라벨·개수와 쿼리 횟수를 대조한다. |

amd64 race에서 누적 35분을 넘긴 생성 소비자 묶음은 기존 다섯 묶음 안에서 재배정했다. Apple Silicon 계정 앱의 생성 시간이 두 실행에서 준비 한도를 넘어, DTO에 쓰이지 않는 모델 관계 코드의 컴파일을 제거했다. 기존 10분 한도에서 두 계정 앱의 생성과 명령을 검증한다. [배정 근거](../docs/status/TEST_EVIDENCE.md#amd64-race-소비자-실행-시간) · [컴파일 실측](../docs/status/TEST_EVIDENCE.md#모델-관계가-없는-결과의-컴파일-비용)

후속 Q2는 텍스트 함수군부터 시작한다. 타입별로 적용 가능한 함수와 결과 타입, 빈 문자열·NULL·정렬 및
구조가 다른 앱의 사용 경로를 목록화한다. 그 뒤 numeric·형 변환·NULL·JSON·통계, tuple membership과 집합 연산,
컬렉션 값 선택·정렬 및 남은 lookup/group 조합을 진행한다. 명명 표현식으로 쓰는 변경은 Q3에 속한다.
이번 PR의 검증 환경과 결과는 [실행 이력](../docs/status/TEST_EVIDENCE.md#q2-명명한-모델과-관계-조회)에 기록한다.
