# 아키텍처

GoDj의 모델 의미와 계층별 소유권을 설명한다. 현재 지원 폭은 [구현 현황](status/IMPLEMENTATION_MATRIX.md),
동시성·실패 의미는 [CONCURRENCY](CONCURRENCY.md), 결정 이유는 [ADR](adr/README.md)를 따른다.
아래 경계는 현재 개발 기준이며 과거 생성 파일 이름이나 내부 버전을 보존하기 위한 호환 계층은 만들지 않는다.

## 전체 흐름

```text
Schema DSL → normalized Schema IR
               ├─ codegen → model, fields, descriptor, codec, project relation binding
               ├─ migration historical state
               └─ runtime metadata → Form / Admin / API

typed query ─┐
             ├─ immutable Query AST → backend compiler → database
lookup input ┘
```

| 계층 | 소유하는 일 | 소유하지 않는 일 |
|---|---|---|
| schema / schema/ir | 모델 의미의 검증·정규화·직렬화 | DB I/O, 생성된 model import |
| codegen | 모델별 정적 타입·접근자·descriptor 연결과 안전한 publication | 모델 공통 runtime 동작의 반복 복사 |
| orm / query | typed query, 평가·cache, DB 독립 AST | SQL dialect, 연결 pool |
| db / backend 구현 | compile, 값 변환, I/O, transaction, capability | Admin 권한 정책 |
| migrations | definition, history, graph, historical state, 실행 의도 | 현재 model struct로 과거 schema 추측 |
| project / internal/projectcheck | 프로젝트 설정과 실행 파일의 조립·명령 수명 | product policy를 전역 환경에서 추측 |
| forms / admin / serializers / api / web | 모델 metadata·권한·표현의 조합 | 생성 model에 숨은 I/O를 template에서 실행 |

## Schema와 생성

Schema IR은 normalized model 의미의 원본이다. 각 소비자가 별도 field/default/nullability 정의를 만들지 않는다.

일반 `IntegerField`는 signed int64이며 nullable/default를 같은 IR에서 소비한다. 읽기 전용 Auto ID와 writable integer의
typed capability를 구분하고 양 backend·Form/Admin·JSON 경계를 함께 연결한다. [ADR-0059](adr/0059-signed-integer-field-and-model-growth.md)를 따른다.
Nullable `BooleanField`는 `*bool`로 읽으며 nil·false·true를 구분한다. Create/Patch는 생략·명시적 null·bool 값을
구분하고 pointer·query/eager cache의 복사를 유지한다. Forward Boolean lookup의 sealed capability는 nullable target을
받지만 미지원 Boolean F 비교를 허용하지 않는다. [GDJ-0086](../work/0086-nullable-boolean-models.md)의 검증 상태를 따른다.
입력은 검증 후 복사하고, caller가 가진 slice·map·nested metadata를 바꿔 이미 만든 schema나 query 의미를 변경할 수 없어야 한다.
FK target은 app/model identity로 선언하고 project binding 시 graph 전체를 해석한다. 현재 FK target과 relation kind의 제한은
[Backend Matrix](BACKEND_MATRIX.md)에 명시한다.

선언 package는 generated target package를 import하지 않는다. 사용자 코드가 새 model/field 이름을 참조해 기존 생성물이
compile되지 않아도 생성기는 실행할 수 있어야 한다. [ADR-0006](adr/0006-codegen-input-package-boundary.md)이 이 bootstrap
분리의 이유를 보존한다.

`codegen.ProjectSpec`은 app schema와 project layout을 연결한다. 생성기는 전체 후보를 검증한 뒤 publication하며,
실패 시 기존 정상 결과를 보존한다. 결정적 output, gofmt, 입력 identity, generated drift와 전체 후보 compile은 의미 있는
검증이다. 과거 파일 수·test 이름·byte 길이를 그대로 유지하는 것은 제품 계약이 아니다.
후보 compile과 외부 앱 metadata 검사는 소유한 임시 환경에서 먼저 `go telemetry off`를 실행한다.
Go의 백그라운드 telemetry가 명령 종료 후 임시 경로를 다시 만들지 않도록 하며, 설정은 해당 환경 안에 둔다.
초기화와 정리 오류·취소는 호출자에게 전달한다.

재사용 앱은 `AppSpec.External`과 비어 있는 Directory로 라이브러리의 파일 소유권을 표시한다.
호스트는 외부 app의 정규화 schema·네 companion ABI를 확인하고 전체 관계 graph와 project binding을 소유한다.
같은 프로젝트 폴더의 외부 companion도 read-only로 검사하며 현재/이전 publication 소유 파일과 겹치면 거부한다.
[ADR-0077](adr/0077-reusable-app-models-and-host-relation-ownership.md)이 marker·검증·삭제 경계를 설명한다.

공통 relation cache는 `orm.RelationCache[T]` runtime이 소유하고 생성 코드는 typed 연결을 만든다.
여러 direct·nested forward 및 OneToOne reverse eager target은 traversal 경로로 식별한 immutable projection 집합과 `RelatedSelectQuery[S]`를 공유한다.
Parent prefix를 먼저 배치하고 공통 prefix를 합친다. 닫힌 typed target tree가 구체 Go type·scanner·하위 cache 복제를 소유한다.
생성 코드는 타입 지정·문자열 경로 선택과 객체의 하위 관계 접근을 이 runtime에 연결하며 경로 조합별 타입을 만들지 않는다.
OneToOne reverse와 혼합 tree는 같은 `RelatedSelect`/`RelatedSelection`과 명시적 project binding을 사용한다.
Generated object factory는 모든 단일 traversal을 연결한다. Facade의 `.Related` selector와 문자열 mixed path도 같은 tree를 사용한다.
물리 forward field 목록은 assignment·저장이 소유하고 reverse accessor는 source column인 것처럼 처리하지 않는다.
명시적 reverse `Set*`는 두 wrapper의 전체 candidate를 준비한 뒤 함께 게시한다. 실제 FK는 자식 Save가 저장하며
부모 Save는 reverse 자식을 자동 저장하지 않는다. Forward With/Clear는 기존처럼 독립 wrapper를 반환한다.
구현·환경별 검증 범위는 [GDJ-0096](../work/0096-one-to-one-service-reports.md)을 따른다.
Project bundle의 renderer는 같은 준비된 모델·관계 해석을 공유한다.
App schema도 생성 호출마다 한 번 정규화하고 canonical hash를 계산해 app renderer·manifest·facade가 공유한다.
`ir.NormalizeAndHash`의 반환 schema는 caller 소유이며 수정하면 hash도 다시 계산해야 한다. 전역 schema cache는 두지 않는다.
Generated namespace는 실제 생성 AST의 package/import/receiver 선언에서 수집한다. 별도 수작업 심볼 목록을 복제하지 않으며,
standalone 생성은 필요한 선행 companion까지 같은 규칙으로 검증한다. Promoted raw field/method의 충돌은 별도 source audit을
유지하고 전체 후보 compile도 수행한다. Bundle은 raw rendering 뒤 seal·format·parse를 한 번에 마친다.
App renderer 목록은 standalone과 bundle이 공유한다. Create/Patch assignment와 관계 storage의 단일 field는 normalized IR에서
직접 출력하며 이를 위해 전체 model/app metadata를 매번 만들지 않는다. Query/object/reverse의 project model binding도 같은
검증·출력 owner를 사용한다.
식별자의 공통 어휘는 `internal/identifiers`, 관계 삭제 policy fingerprint는 `internal/relationpolicy`가 소유한다.

생성물의 manifest와 recovery journal은 서로 다른 입력의 파일이 섞이거나 중단 뒤 부분 결과가 정상으로 인정되는 일을 막는다.
소유 파일, source namespace와 입력 snapshot을 확인하고 다른 사용자의 파일을 덮어쓰지 않는다. Publication의 원자성과
복구 범위는 local filesystem 기준이며 임의 네트워크 filesystem의 crash durability를 보장하지 않는다.
[ADR-0036](adr/0036-project-schema-generated-bundle-and-recoverable-publication.md)에 대안과 failure model이 있다.

## ORM과 관계

Typed selector는 model/field/value type을 compile time에 연결한다. 동적 lookup은 요청에서 받은 이름을 metadata로
검증한 뒤 같은 AST를 만든다. 알 수 없는 field·lookup·relation 경로는 SQL 실행 전에 명시적으로 거부한다.
AST의 생성자는 caller 입력을 복사하고 private 불변 저장소는 파생 plan끼리 공유한다. Mutable accessor 결과는 복사한다.
`WithConditions`와 `WithWhere`는 잘못된 값·source membership·expression budget을 구성 시점에 오류로 반환한다.
Parameter binding과 identifier quoting은 backend compiler가 소유한다.
SQLite는 연결 생성 시 driver의 `_dqs=0`을 강제하여 미존재 quoted column을 문자열로 해석하지 않는다.
이 정책은 pool의 새 연결·교체·재개방과 DML/DDL에 적용하며 caller의 DSN 옵션으로 해제할 수 없다.
따라서 적용하지 않은 모델 필드 조회는 저장된 값처럼 보이는 가짜 결과 대신 실제 DB 오류를 반환한다.
Root scalar의 typed `In`과 dynamic `__in`은 빈 목록·NULL member를 보존한 같은 AST를 사용한다. Nullable negation의 NULL 의미를
양 compiler가 유지하며, 확실히 빈 source도 전체 plan 검증을 마친 뒤에만 I/O를 생략한다. 빈 COUNT는 0, MIN/MAX는 NULL이고
synthetic cursor는 query와 transaction lifetime에 묶인다. [목록 조회의 의미](adr/0062-scalar-membership-and-empty-query-execution.md)를 따른다.
같은 행의 scalar 값 tree는 쓰기와 projection·조건·정렬·그룹/집계 operand가 공유한다. CASE의 Boolean/값 tree 전체에
예산을 적용하며 원본 field metadata를 계산 결과의 kind/nullability로 바꾸지 않는다. 계산식 NOT의 SQL 3값 의미와
field lookup의 NULL 보정은 구분한다. [Scalar 표현식](adr/0090-query-update-and-scalar-expressions.md)을 따른다.
DB 독립 projection·ordering·relation key·scalar 의미 검사는 `db/internal/queryplan`이 공유한다. 각 compiler는
물리 identifier 제한과 quoting, schema qualification, parameter 형식과 SQL 배치를 소유한다.
관계 projection의 provenance·edge 충돌, 정렬된 alias와 JOIN 방향·nullable outer join도 공통 계획에서 결정한다.
하나의 selected forward projection과 다른 forward/reverse filter JOIN을 조합하며, scanner는 root와 selected target의 열만 읽는다.
Reverse filter의 중복 행은 Distinct가 없는 한 유지하고 반환 객체·관계 cache는 각각 독립 복제한다.
Forward/reverse/ManyToMany 조건은 `QueryRelation`·`ChainRelations`와 하나의 generated `BindRelations`/dynamic parser를 사용한다.
같은 Filter는 collection 연결 행을 공유하고 연속 Filter는 독립 scope를 갖는다. 부정 collection은 명시한 row identity의
correlated EXISTS로 준비한다. 물리 hop·부재 행·manager의 한 번만 재사용하는 core filter 의미는
[컬렉션 조회 결정](adr/0075-many-to-many-storage-and-mutation-ownership.md#공통-관계-조회와-필터별-연결-행)을 따른다.

`NewManager`는 descriptor metadata를 생성 시점에 한 번 deep copy하고 기본 plan을 준비한다. 같은 Manager의 읽기·쓰기는
이 스냅샷을 사용한다. Metadata 변경을 반영하려면 새 Manager를 만든다. `Using`은 준비된 불변 plan을 공유하되 매번 독립
평가 state를 만든다. 쓰기 descriptor는 primary key와 full field reference/name index도 한 번 준비한다.
각 WriteFieldValue callback 직전에 해당 field를 복사하며 Scan·Clone·write callback의 일관성과 동시성은
descriptor 구현자가 소유한다. Project-bound lazy/reverse 객체도 검증된 model로 기본 plan을 한 번 준비한다.

Nullable read와 write의 omitted/null/value는 구분한다. Save의 update field 선택·force mode·PK 유무는 명시적 입력이다.
DB rollback이 application memory를 자동 복원하지는 않는다. Query plan과 평가 cache도 별개의 수명이다.
Scalar 집계는 COUNT/MIN/MAX/SUM/AVG와 명시적인 그룹 결과를 지원한다. 정수 AVG는 Float이고 source/result domain은
별도다. [그룹/집계 의미](adr/0091-grouped-results-and-having.md)의 operand와 조합 경계를 따른다.
현재 관계 filter의 cold Count는 JOIN 결과에 Distinct·정렬·슬라이스를 적용한
SELECT를 감싸 DB에서 COUNT(*)를 실행한다. Eager Count는 selected target projection만 제외하고 같은 필터·슬라이스를 센다.
성공한 eager All cache가 있으면 그 길이를 재사용한다. 일반 collection/reverse 집계와 forward MIN/MAX의 public typed 표면은 별도 범위다.

관계 상태는 project가 연결하고 model 객체의 소유권에 따라 관리한다. 같은 객체의 cache 공유, 복사·Fresh 이후 독립성,
eager/prefetch의 성공 후 일괄 publication과 assignment 뒤 FK/cache reconciliation을 구분한다.
Lazy relation I/O는 context와 error를 갖는 호출로 드러난다. 서로 다른 materialization 사이의 전역 identity map은 없다.
더 자세한 복사·취소 계약은 [CONCURRENCY](CONCURRENCY.md)에 있다.

ManyToMany의 직접 prefetch는 기존 through QuerySet과 target FK의 eager projection을 재사용한다.
공통 `PrefetchQuery`가 owner 조회와 선택한 collection batch의 성공 후 publication·cache를 소유하고 generated facade는
typed selector와 model cache 연결을 제공한다. 반환 model의 변경은 원래 평가 cache나 다른 materialization을 바꾸지 않는다.
Custom target query의 조회 기반은 `ResultPrefetch`의 추가 owner cell과 필터별 join scope를 같은 Query AST에 보관한다.
각 compiler가 SQL을 만들며 runtime이 target 조건을 through source 조건으로 다시 해석하지 않는다.
중첩 ManyToMany prefetch는 typed/path tree와 공통 model materialization으로 하위 cache를 전달한다.
Filtered child의 조건·정렬·DISTINCT와 명시한 하위 prefetch 설정은 query refinement에도 남는다.
Collection 변경과 manager Fresh는 기본 관계 조회로 돌아간다. 설정된 target query의 eager·추가 prefetch는 하위 설정을 보존한다.
Eager parent 재사용·직접 tree 조합과 owner별 slice는 아직 남아 있다.
세부 읽기·session 경계는 [컬렉션 prefetch 결정](adr/0075-many-to-many-storage-and-mutation-ownership.md#직접-컬렉션-prefetch)을 따른다.

## Migration

```text
strict definition sources → opaque LoadedDefinitionSet
  → complete graph/history validation → historical ProjectState
  → fresh target plan → backend-owned revision session
  → each step: validate fence → schema + recorder + successor revision → commit
```

Definition은 실행 가능한 Python/Go plugin이 아니라 current data format이다. Unknown field/version, duplicate key/identity,
비정상 문자열·범위 초과·resource limit과 graph 모순을 명시적으로 거부한다. 전체 load가 성공하기 전에는 partial set을
게시하지 않는다. Canonical digest는 정규화된 의미를 식별하며 caller-owned 원문이나 runtime model을 execution authority로
다시 사용하지 않는다. Codecs는 backend handle이나 credential을 포함하지 않는다.

각 source inventory 항목의 `HistoryDigest`는 해당 migration의 정규화한 본문과 직접 의존하는 migration들의 이력 해시를 묶는다.
따라서 선행 정의를 수정하면 후손의 해시도 바뀌고, 후속 migration과 무관한 앱을 추가하면 기존 값은 유지된다.
SQLite와 PostgreSQL은 NULL 허용 여부를 바꾸는 `AlterField`, 기본값이 있는 `AddField`·`RemoveField`를 처음 적용할 때 이 해시를 앱·migration 이름과 함께 저장한다. 이 연산들은 적용이나 역적용 때 기존 행을 과거 필드 선언에 따라 갱신할 수 있다. 열 변경, 행 갱신, 적용 기록과 revision은 같은 트랜잭션에서 확정한다.

첫 해시를 기록할 때 recorder를 형식 2로 전환한다. 기존 행의 해시 열은 SQL NULL로 두고 이전 형식의 이력도 읽고 역적용할 수 있다. `Plan`과 `Migrate`는 실행할 단계가 0개여도 저장된 모든 해시를 현재 정의와 대조한다. 정의가 없거나 선행 정의가 달라지면 트랜잭션을 열기 전에 `definition_history_mismatch`를 반환한다. 해시를 새로 기록하거나 해시가 있는 행을 역적용하는 단계에는 backend의 `DefinitionHistory` 지원이 필요하다. [실행기](../migrations/lifecycle.go) · [SQLite 기록](../db/sqlite/migration_lifecycle.go) · [PostgreSQL 기록](../db/postgres/migration_lifecycle.go)

Loader가 정의·source inventory를 복사하고 검증된 immutable graph를 한 번 게시한다. 내부 lifecycle과 SQL projection은
이를 빌려 읽으며 매번 전체 정의를 복사하거나 같은 graph를 재구축하지 않는다. `Digest`는 저장된 문자열을 반환하고,
`Sources`와 `Definitions`는 각각 요청한 mutable view만 복사한다. 외부 raw reconstructor 입력은 별도 검증·복사 경계다.
지원 operation의 non-nil 포인터는 이 경계에서 값으로 정규화한다. Raw DirectExecutor도 현재 built-in operation만 받으며,
embedding wrapper·typed nil·unknown type은 I/O 전에 거부한다. Go method promotion을 재현하는 호환 계층은 두지 않는다.
`LoadedDefinitionSet.Reconstructor`는 준비된 graph를 빌리되 operation resource·chronology·readiness를 검증한다.
Writer의 최초 historical replay는 Detect와 snapshot이 공유하며, 변경된 candidate와 각 durable prefix의 strict load/replay는 별도로 수행한다.

Historical `ProjectState`는 적용할 당시의 schema를 dependency 순서로 재구성한다. 현재 generated model의 field를 읽어
과거 migration을 복원하지 않는다. 모든 definition을 검증하고 chronology·known history·exact target을 확인한 뒤 backend
실행을 시작한다. Source-only check와 DB-backed history check는 서로 다른 결과다.
상태의 equality는 복제 없이 schema 의미를 비교한다. App 변경은 바깥 map과 변경된 schema만 복사하고 바뀌지 않은 private
schema를 공유한다. 공개 Schema/Model/Clone과 mutable replay builder의 복사는 유지한다.

`AddField.BeforeField`는 기존 historical field 앞의 논리적 삽입을 표현하며 빈 값은 append다. Definition/hash/resource 검증과
양방향 replay가 위치를 함께 보존한다. DB의 physical column 순서는 다를 수 있으나 이름별 전체 field/constraint metadata와
physical ordinal의 무결성은 확인한다. 삽입·제거 과정은 이전 snapshot이 빌려 읽는 배열을 변경하지 않는다.
`RemoveField`의 정방향은 열과 그 안의 값을 삭제한다. 역방향은 당시 선언과 논리적 위치를 복원한다. 기존 행에서 기본값 없는 nullable 열은 NULL로, 지원하는 상수 기본값을 가진 열은 그 값으로 채운다. 채운 테이블에 기본값 없는 필수 열을 복원하는 작업은 거부한다. [필드 제거](../migrations/remove_field.go) · [작성기 결정](adr/0052-project-linked-deterministic-makemigrations.md)

`DeleteModel`은 삭제 당시의 모델 전체와 바로 다음 모델 이름을 정의에 저장한다. 같은 논리 이름을 다시 사용하려면 이전 모델의 생성·삭제와 새 모델의 생성이 의존 순서로 연결돼야 한다. FK와 다대다 관계, 자동 중간 테이블을 사용하는 데이터 작업도 해당 모델이 존재하는 시점의 정의에 묶인다. [모델 수명](../migrations/model_lifetime.go) · [정의와 상태 복원](../migrations/delete_model.go)

`RenameModel`은 정규화된 이전·이후 선언으로 같은 모델을 식별한다. 선언 순서와 기존 PK를 유지하고, 자기참조·다른 앱의 FK·다대다 대상·명시적 through·자동 중간 모델을 참조하는 FK를 새 역사 상태에 연결한다. 이름 변경 전후의 모델을 쓰는 연산에는 해당 시점까지의 의존 이력이 필요하다. 실제 테이블명이 달라지면 소유한 객체를 native DDL로 바꾸고 순번과 행을 유지한다. [Schema IR 규칙](../schema/ir/model_rename.go) · [역사 상태](../migrations/rename_model.go) · [양 DB 동작](BACKEND_MATRIX.md#모델-이름-변경)

Planner는 불변 identity graph를 사용하며 같은 입력에 canonical plan을 만든다. 비교 불가능한 sibling의 합법적 순서는
Django와 다를 수 있다. [DEV-0002](DEVIATIONS.md#dev-0002--app-zero의-incomparable-sibling은-godj-canonical-order를-유지)는 이를 명시적으로
분류하며 final schema/history, dependency order와 durable prefix를 대신 생략하지 않는다.

Plan은 실행 권한을 가진 불변 token이 아니다. Preview 뒤 writer가 history를 바꿀 수 있으므로 실행은 새 revision snapshot에서
fresh plan을 만든다. Each-step fence는 DDL/recorder 첫 mutation 전에 검사하고 schema·recorder·successor revision을 한
transaction에 묶는다. 전체 migration 목록을 하나의 outer transaction으로 감싸지 않아 성공한 앞부분은 뒤 실패 후에도 남는다.

SQLite FK DDL은 같은 pinned connection의 FK 설정·물리 schema를 검증하고, 허용한 경우에만 remake한다. 기존 rows,
NULL/default 의미, PK/sequence와 FK constraint를 보존해야 한다. 선언된 unique index는 정확한 catalog 검사를 거쳐 remake 후 재생성하며
실패하면 기존 index·행·sequence와 함께 rollback한다. [고유성 소유권](adr/0072-column-uniqueness-and-constraint-ownership.md)을 따른다.
Self/cyclic graph와 검증된 inbound FK는 historical Create/Add 순서로 지원하며, 검증하지 않은 index·trigger·물리 구조를
조용히 재작성하지 않는다. FK Remove remake와 self Delete는 BEGIN 전 private FK suspension, 최종 FK 검사와
terminal 뒤 설정 복원/폐기를 하나의 owner가 책임진다. [ADR-0064](adr/0064-historical-relation-graphs-and-sqlite-remakes.md)를 따른다. 지원하지 않는 작업은 mutation 전에 capability error로 끝낸다.
IR intent의 resource 순회는 `internal/irresource`, graph·detached intent 복사는 DB와 무관한 `internal/migrationgraph`가 소유한다. 각 backend의
limit·오류·DDL 의미는 그대로 분리한다. History의 정렬·canonical hash는 두 backend가 같은 순수 구현을 사용한다.
PostgreSQL은 detached intent 전체를 preflight와 완료 시 검증하고, SQL 직전에는 transition과 현재 operation 전체의 seal을
검증한다. 최종 physical 검사와 전체 seal 검증이 끝나기 전에는 recorder 성공을 기록하지 않는다.

`sqlmigrate`는 정확히 한 migration의 의존 이력을 복원한다. 정방향은 적용 직전 상태에서 정의 순서로, `--backwards`는
적용 직후 상태에서 역순으로 SQL을 만든다. `RunData`는 원래 연산 위치에 주석을 남기며, 역함수가 없는 작업을 만나면
SQL 출력 전에 오류를 반환한다. `RunSQL`은 명시된 방향의 문장과 매개변수를 정의 해시에 묶는다. 실행기는 현재 연산 번호로 봉인된 문장 묶음을 요청하고, backend는 기존 트랜잭션과 값 바인딩을 사용한다. 미리보기는 같은 문장에서 backend의 값 리터럴을 사용한다. 내장 renderer는 DB 연결이나 적용 이력을 읽지 않는다. 실제 실행기는 backend capability와 현재 이력을 다시 검증한다.

`SeparateDatabaseAndState`는 물리·상태 연산 목록과 순서를 같은 정의 해시에 포함한다. 관계의 생성·삭제 순서와 후속 데이터 함수의 역사 모델은 상태 연산을 따른다. 물리 연산은 자신의 임시 모델 상태에서 실행 계획을 만들고 기존 backend의 스키마 검사와 같은 revision 트랜잭션을 사용한다. 역적용은 그룹 직전 상태에서 물리 연산의 중간 단계를 복원한 뒤 역순으로 실행한다. [양방향의 상태 재구성](../migrations/separate.go)

같은 migration에서 분리한 SQL과 모델·데이터 연산이 만나는 지점에는 중간 카탈로그 검사가 있다. 계획은 전체 자원 한도, 정방향·역방향의 연산 번호, 각 구간의 모델과 관계 이름 소유권을 검증한다. 실행 중에는 직전 구간이 만든 테이블 구조를 확인하고 다음 구간의 입력을 같은 트랜잭션에서 읽는다. SQL 뒤에 다시 검사할 연산이 없으면, 앞서 관측한 모델에 대해 SQL 그룹의 명시적 상태 변경을 마지막 검사에 반영한다. 다른 테이블의 검증 책임은 커밋 전까지 유지한다. SQLite의 지연 외래 키는 전체 migration 끝에서 확인한다. PostgreSQL은 각 구간에서 테이블의 실제 식별자와 열을 다시 확인하고 잠금을 트랜잭션 종료까지 보유한다. [카탈로그와 모델 이력](../internal/migrationgraph/catalog_phases.go) · [SQLite](../db/sqlite/migration_relation.go) · [PostgreSQL](../db/postgres/migration_schema.go)
Backend renderer는 operation마다 ordered statement group을 반환한다. Root는 metadata-only의 빈 group과 필수 물리 SQL을
구분하고 group 수·전체 statement 수·총 byte 한도를 검사한 뒤 flat SQL 목록으로 복사한다. Group의 일부가 잘못되거나 취소되면
출력 전체가 실패한다. [SQL projection 계약](adr/0055-project-linked-deterministic-migration-sql-projection.md)을 따른다.

## CLI와 프로젝트

`godj version`과 `version.Current()`는 각각 실행 중인 도구/프로젝트 바이너리에 링크된 framework의
build metadata를 읽는다. 고정 module·개발 source·로컬/원격 replacement를 구분하고 외부 프로젝트의 VCS 정보를
framework dependency에 귀속하지 않는다. [버전 조회](../version/README.md)는 호환성 검증이나 자동 upgrade를 수행하지 않는다.

전역 `godj`는 `godj.toml`로 project-owned runner를 찾는다. Runner는 선언 schema·migration catalog·backend opener·operator
정책을 조립한다. 전역 도구와 프로젝트의 명시적 protocol을 구분하여 host의 다른 설정이나 source를 암묵적으로 섞지 않는다.

`settings.Environment`가 진입점의 환경 snapshot을, `settings/database`가 명시적 DB 선택과 설정 진단을 소유한다.
프로젝트는 환경 key·default/override 정책과 backend opener를 조립한다. 전역 CLI는 이 opener를 직접 import하거나
실행하지 않는다. 설정 생성은 I/O를 하지 않으며 열린 backend의 수명은 해당 invocation/runtime owner가 맡는다.
PostgreSQL adapter는 명시한 URL identity와 TLS 파일을 사용하고, 드라이버의 ambient 설정과 기본 credential 파일을
연결 입력에서 제외한다. 기본 TLS는 verify-full이며 service 선택·중복/미지원 옵션은 명시적으로 거부한다.
동작과 검증 경계는 [DB 설정](../settings/database/README.md)에 둔다.
설치 app registry는 Schema IR과 같은 label 규칙을 사용한다. [앱 lifecycle](../apps/README.md)은 전체 dependency graph를
검사한 뒤 callback을 순서대로 실행하고, 실패 또는 명시적인 종료에서 resource를 역순 정리한다.
선언 snapshot과 resource lifetime을 분리하며 startup이 migration·repair를 암묵적으로 수행하지 않는다.
HTTP server는 graceful shutdown 기한 뒤 연결을 강제로 닫은 경우에도 기존 application 호출과 stream 정리의 반환을 기다린다.
새 application 진입은 종료 barrier에서 막고, 서버 반환 뒤에만 앱/DB resource를 닫을 수 있다. Callback의 취소 협력은 필요하다.
[`project/server`](../project/server/README.md)는 프로젝트의 Start/Listen/Ready와 HTTP drain·Stop을 한 invocation에서 조정한다.
Startup 취소는 앱 context에 전달하지만 준비 완료 뒤에는 HTTP 요청의 drain이 끝나야 앱 context를 취소한다.
프로젝트가 설정·backend·인가 정책을 소유하며 공통 server가 migration이나 resource를 추측해 생성하지 않는다.
`project/server.Serve`는 전역 개발 서버가 넘긴 listener/control channel을 검증하고 후보의 준비와 요청 수신을 분리한다.
기본 `runserver` watch는 source·bundle·build·startup을 확인한 후보를 같은 주소에 게시하며, 기존 요청의 drain과
실패 후보·자손·workspace 회수를 join한다. `--no-reload`는 단일 실행이다. 환경 변경·DB migration·계정 변경은 명시적인
사용자 작업으로 남긴다. 자세한 수명과 제한은 [ADR-0042](adr/0042-project-linked-runserver-and-article-development-loop.md)를 따른다.

잘못된 argv와 descriptor는 불필요한 build/init/I/O 전에 거부한다. 실제 child 실행은 timeout·cancel·signal·stdout/stderr·reap의
소유자를 하나로 둔다. 성공 결과는 strict bounded protocol로 검증한 뒤 게시한다. Child/build의 실패 원인을 보존하되
credential·사용자 secret·원문 private path를 공개 오류에 붙이지 않는다. Build 실패만 category/code 뒤에 제한된 sanitized 원인을 추가한다.
공통 빌드 도구는 dependency/compiler cache를 재사용하며 runtime의 private workspace·환경과 분리한다. 자세한 실행 범위는 [TESTING](TESTING.md)에 있다.
Private Go 빌드의 race 계측은 실행 중인 도구의 compile-time build tag를 따른다. 호스트의 임의 GOFLAGS를
복원하지 않으며, 계측한 CLI가 선언 runner·candidate·runtime을 준비할 때 같은 계측을 유지한다.

`internal/wirejson`은 strict lexical/구조 검사와 bounded read를, `internal/projectwire`는 ProjectSpec·Schema IR의 wire 표현과
크기 계산을 소유한다. Envelope·숫자/배열/깊이 budget·오류 우선순위·overflow 후 drain 정책은 각 protocol이 선택한다.
Definition JSON의 결정적인 source/JSON-pointer 오류 선택은 별도 loader 책임이다.
CLI의 retained project·workspace·build·child·cleanup은 공용 실행 owner가 관리한다. 명령별 terminal policy가 공개 결과를
선택하며, 완료된 migrate/read 결과나 durable publication을 늦은 취소로 덮어쓰지 않는다. TTY credential과 foreground server의
전용 수명은 각각 operator와 runserver가 소유한다.

`makemigrations`는 model difference에서 지원하는 작업만 작성한다. Input/catalog을 publication 시점에도 다시 확인하여 stale
plan이 파일을 덮어쓰지 않게 한다. `showmigrations`는 한 snapshot의 상태 출력이며 이후 writer를 막는 lock이 아니다.

## Web, Form, Admin, API

Web request는 명시적 context·routing·representation 경계를 갖는다.
닫힌 int64/str converter가 typed reverse·borrowed accessor·route description을 공유한다. Str은 UTF-8 512 bytes 이하이며
slash/backslash·control·dot segment를 거부한다. OpenAPI는 실제 kind와 byte/문자 한도를 구분하고 router가 최종 검사한다.
기본 Web 실패 로그는 원본 path 대신 route name을 남긴다. [경로 결정](adr/0045-closed-parameterized-routing-and-reverse.md)을 따른다.
Response는 불변 buffered body 또는 유한 stream descriptor다. Stream은 전체 middleware가 성공한 뒤 별도 context I/O로 열며
빌린 Request/upload 수명을 연장하지 않는다. Same-handle metadata·별도 byte 한도·once close와 header 이후 transport abort를
유지한다. Storage alias와 URL 생성은 현재 모델/사용자의 인가를 대신하지 않는다. [파일 응답](../web/streaming.md)을 따른다.
 Template은 closed value를 render하고 기본 escape를
적용한다. Model method나 arbitrary attribute lookup이 template evaluation 중 I/O를 실행하게 하지 않는다. Safe HTML은
검토 가능한 construction 경계에서만 만든다.

Template은 startup에서 참조·cycle을 검증하고 상속 parent와 불변 block override를 준비한다. 기본 root block은 별도 override로
복제하지 않고 block 없는 child는 부모 map을 공유한다. Engine의 render 깊이로 실행할 수 없는 상속에는 map을 준비하지 않으며,
실제 Render는 기존 깊이·취소·오류 위치를 유지한다. JSON List/Object는 생성 시 입력 container와 자식 유효성을 확인해 게시하고,
Encode와 Spec.Bind는 그 private 불변 상태를 신뢰한다. 문자열 유효성과 출력별 resource limit은 계속 검사한다.
JSON·HTML escape는 출력 예산을 검사하며 최종 버퍼에 직접 기록한다. 큰 중간 escape 문자열을 만들지 않고,
오류가 나면 부분 출력을 게시하지 않는다. 성공한 독점 출력 버퍼는 반환 시 소유권을 이전한다.
Public Response 입력과 mutable getter의 방어적 복사는 유지한다.

Multipart 업로드는 `uploads`가 크기/개수·메모리/임시 파일과 읽기 capability의 수명을 소유한다. Web Request는 한 번 파싱하고
handler 종료 시 자원을 정리한다. Form은 문자열과 파일을 분리해 metadata만 순수 검증하며 파일 내용 읽기·영구 저장은
명시적인 context/error 경계에서 수행한다. 기존 참조·새 파일·clear 의도와 저장 결과를 구분한다.

모델 FileField/ImageField는 Schema IR에서 이름 길이·nullability를 정의하고 생성 값은 string 또는 *string이다. Query AST와 DB에는
저장 이름만 전달한다. Model Form은 이름 후보와 업로드 capability를 분리하며 typed 준비에 남은 업로드는 Model/Save를
차단한다. 명시적인 SaveFiles가 실제 게시 이름과 필드별 결과를 반환한 뒤 caller의 DB scope가 참조를 저장한다. 파일 게시와
DB commit을 하나의 결과로 합치거나 모델 삭제/clear에 파일 삭제를 숨기지 않는다. [파일 경계](adr/0082-file-storage-publication-and-reference.md)를 따른다.

모델 ImageField의 폭/높이 참조는 Schema IR에 저장하고 같은 모델의 정수 필드 소유권을 정규화한다. 공통 ModelForm이 검증한
업로드에서 크기를 계산해 model clean 전에 후보와 typed 저장 입력에 넣는다. 크기 필드는 폼·JSON·PostClean의 독립 입력이
아니며 생성 모델/ORM의 일반 이름 대입은 I/O를 하지 않는다. 실제 모델에서 역사적 참조를 검사하고 wire/생성 metadata/이력의
동일성에 포함한다. 저장 이름 유지 시 자동 재검사와 전체 파일 기능의 남은 범위는 [ADR-0082](adr/0082-file-storage-publication-and-reference.md)를 따른다.

BinaryField의 원래 bytes는 불변 `binaryvalue.Value`가 소유하며 base64는 Form/JSON/history의 표현이다.
생성 모델과 공통 Query AST는 bytes를 문자열·파일 이름과 구분한다. `NonEditable`은 Schema IR의 공통 입력 정책이며
자동 ModelForm 제외·명시적 선택/override/bind 거부·모델 serializer의 read-only 투영을 소유한다.
저장 초기값의 표현 검사는 편집용 폼 선택을 요구하지 않는다. 일반 서버 ORM 쓰기와 명시적 trusted PostClean 출력의
권한은 각 호출자가 소유한다. [Binary/입력 정책](adr/0085-binary-fields-and-model-input-policy.md)을 따른다.

Form/Admin/API는 normalized model metadata를 소비한다. Field allowlist, read-only, nullable와 validation은 의미가 같을 때
공유하고, HTML form 제출과 JSON PUT/PATCH의 omitted 규칙처럼 서로 다른 protocol 의미는 유지한다. Persistence·permission·audit는
application이 명시적으로 연결한다. Admin snapshot은 실제 list/form 필드를 요구하고 저장 전용 새 필드의 매핑을 강제하지 않는다.
Nullable Boolean은 `NullBooleanSelect`의 unknown/true/false 입력을 사용한다. JSON은 bool/null만 허용하고 숫자나 문자열을
Boolean으로 강제 변환하지 않는다. Helpdesk PUT은 required/default를 적용하고 PATCH는 생략된 필드에 default를 적용하지 않는다.
두 수정 방식 모두 생략한 nullable 필드를 보존하며 명시적 null만 값을 지운다. 현재 행 조회와 변경은 같은 transaction이 소유한다.
Form Spec은 field index와 기본 초기값을 준비하고 요청의 초기값이 있을 때만 값을 분리해 겹친다. Bind는 소유한 cleaned 값과
오류를 불변 결과로 게시한다. `Bind(ctx, ...)`는 ImageField의 업로드 읽기·디코딩에 context를 전달하며
사용자 validator와 model clean은 계속 pure다. Validation 오류는 field/cross/unknown 순서를 유지해 한 번 합치며 mutable slice/map getter는
복사한다. API Page도 생성 시 검증한 불변 result list를 응답 사이에 공유한다.
ModelChoice는 명시적인 int64 관계 key/label snapshot이며 Forms 자체는 DB를 조회하지 않는다. 빈 선택지는 fail-closed다.
Admin은 target 읽기 권한을 확인한 뒤 요청별 snapshot을 만들고 저장 전 다시 확인한다. Application의 write transaction이
현재 Category membership·고유성과 native 실패를 소유한다. Report의 JSON CRUD·nullable reverse와 Admin PROTECT는
[일대일 ADR](adr/0073-one-to-one-cardinality-and-reverse-objects.md#작업-보고서와-명시적-관계-선택)을 따른다.
명시적으로 제공한 snapshot 값은 known field/type 검사를 받는다. Serializer가 임의 model memory나 credential을 reflection으로 노출하지 않는다.
`ModelEncoder`와 `ModelProjector`는 시작 시 선택 metadata를 복사해 준비하고 각 객체의 reader 결과를 계속 검증한다.
Article Service는 공통 article repository를 직접 사용하며 Admin의 not-found 변환은 등록 callback 경계가 소유한다.
Full update와 patch는 transaction 골격을 공유하되 입력 검증·field mask·audit action은 구분한다.

`api/openapi`는 같은 serializer Spec에서 writable full/partial 입력과 ModelEncoder 응답 schema를 구분해 투영한다.
Article과 Helpdesk의 operation 선언은 실제 route·permission·query·body·response를 소유한다. Web route compiler와 OAS metadata를
검증한 뒤 불변 문서를 게시하며, 문서 생성 중 handler·Require·DB I/O는 실행하지 않는다.
Authentication의 선택적인 description은 실제 공개 cookie/header 이름만 제공한다. Secret과 token 형식은 추측하지 않는다.
최종 application의 route 설치·middleware·인가 검증, parser의 lexical·byte·정규화 제약은 계속 각각의 runtime이 소유한다.
이름 있는 local schema의 참조는 startup에서 graph와 budget을 검사하고 정체성을 유지한다. JSON negotiation은 같은
`api.JSONPolicy`에서 middleware와 문서가 함께 읽는다. 외부 생성 Go client는 별도 module의 integration 검증이 소유한다.
자세한 투영과 인증 보안 요구의 의미는 [ADR-0058](adr/0058-model-derived-openapi-and-operation-ownership.md)을 따른다.

Authentication은 Session 또는 명시적으로 선택한 Bearer profile을 사용한다. Bearer가 잘못되었을 때 다른 credential로 fallback하지
않으며 권한 거부·인증 실패·CSRF 실패를 구분한다. Raw token/password와 verifier cause는 logs·errors·audit에 남기지 않는다.
Principal은 생성 시 복사·검증한 private 권한을 공유하고 Permissions는 별도 slice를 반환한다. Session ID는 외부 입력을
ParseID에서 엄격히 검증한다. Record의 값 map은 입력·변경·mutable snapshot에서 복사하며 touch·load·rotation의 불변 전달은 공유한다.
계정 모델과 login·password·role·catalog 역할은 프로젝트 Schema IR에서 명시적으로 선택한다. 기본 identity 앱의
User/Group/Permission과 사용자 정의 모델은 생성 binding과 같은 typed credential/session/관리 owner를 사용한다.
현재 계정과 직접·그룹 grant 합집합을 native snapshot에서 읽고 비밀번호를 DB 밖에서 검증한 뒤 credential/domain/active와
현재 권한을 다시 검사한다. Admin은 active staff를 요구하며 superuser도 canonical permission과 deny overlay를 따른다.

공개 `createsuperuser`는 실제 typed Description의 입력을 한 번 전달해 빈 domain의 소유권·선택 계정·첫 감사를 원자적으로
저장한다. 별도의 `commands_package`가 policy와 DB 연결을 소유하고 선언 runner는 생성 모델을 import하지 않는다.
Article/scaffold는 독립 domain·audit·session 설치 뒤 `NewAccountRuntime`과 읽기 전용 `InspectStartup`을 조립한다.
기동은 password를 다시 받거나 데이터를 이전하지 않는다. 결과 유실·unknown은 operation receipt와 실제 저장 상태로
조정하며 자동 재시도하지 않는다. 알려진 `godj_system` 이력이 있으면 첫 선택 domain의 이행 기록과
같은 operation의 역사 저장소 퇴역 표시를 기동 시 확인한다.

기존 `AdoptOperator`·`OpenIdentity`는 역사적인 operator→고정 User 도메인의 API다.
그 User를 첫 선택 domain으로 이행하는 책임은 `systemstate.IdentityHandoff`에, 선택 계정 모델 사이의 명시적 전환은
`identity/model.Transition`에 있다. [계정 전환과 복구 계약](adr/0076-credential-snapshots-and-session-binding.md)
`identity/account`는 같은 runtime의 일반 login/logout·password change와 선택적인 email reset Form/API를 구성한다.
Reset은 CSRF-only admission과 application-owned proof cookie를 구분하며, token을 서버 session으로 옮긴 뒤 token-free
URL로 전환한다. 현재 proof·credential 재검사, password/session/audit의 원자 저장과 공개 응답/내부 오류 보고는 각각
persistence와 account consumer가 소유한다. Article은 명시적 sender·origin·keys·공통 password 정책을 이 구성에 연결한다.
Session Store의 `Access`는 현재 record를 한 번 읽고 `AccessPolicy`의 record 검증·clock 확인·idle/absolute 만료 판정·
갱신 또는 만료 삭제를 한 원자적 연산에서 수행하며 active/expired/missing을 구분한다. Manager.Load는 이 연산을 사용하고,
Store.Load는 갱신 없는 원시 조회다. 정책 검증·취소가 실패하면 저장 내용을 바꾸지 않는다.
Access는 단조로운 access/idle deadline과 고정 absolute lifetime을 보존하며 rotation된 ID를 되살리지 않는다.
Clock은 저장소 원자적 범위에서 호출되므로 신속히 반환하고 I/O나 manager/store 재진입을 하지 않아야 한다.
Clock·entropy callback의 panic은 그대로 전파하되 source lock과 저장소 transaction은 해제한다.
선택 계정 감사는 append-only domain 기록이며 현재 권한으로 bounded history를 읽는다. 계정/domain 변경으로 과거 행을
삭제하거나 새 domain이 승계하지 않는다. 기존 system-state의 capacity 기반 prune은 해당 역사 저장소의 별도 계약이다.

System-state와 application mutation이 같은 transaction이어야 하는 흐름은 동일 backend coordination domain에서 수행한다.
Multi-runtime 안전성은 같은 normalized policy를 사용하고 fence에 참여하는 writer 사이의 계약이다. 비협력 writer·외부 process의
직접 SQL이나 자동 분산 policy 전파까지 보장하지 않는다.

## 설계 기록

과거 format tuple·optional relation handoff·additive generated companion 유지 규칙은
[ADR-0035](adr/0035-pre-release-current-only-format-and-generated-publication.md)에서 폐기했다.
그때의 strict decoding, immutable snapshot, provenance, historical replay, revision fence, rollback/unknown outcome,
FK physical preflight와 candidate failure preservation은 위 현행 경계에 남긴다.
대체된 ADR 원문과 실행 과정은 [고정 Git 문서](https://github.com/progresshans/godj/tree/003afee4524a0294ada8f02c140781f3e1751a5c/docs/adr)에서
필요할 때만 확인한다.

Duration은 normalized day/subday microsecond의 별도 값이며 전체 모델 범위를 각 DB의 저장 범위와 구분한다.
SQLite의 int64 microseconds와 PostgreSQL의 native interval 변환은 backend가 소유한다. Form/JSON 입력은 canonical 모델 표현과
별도다. 공통 JSON number는 정확한 token과 byte 한도를 유지하며 Duration의 pinned numeric coercion은 field에 한정한다.
[ADR-0067](adr/0067-duration-model-range-and-number-input.md)을 따른다.

Float는 binary64 모델과 finite Form/JSON 입력을 구분한다. IR default는 canonical bit 문자열이며 typed/dynamic AST·생성 default·scanner가
±0을 보존하고 NaN은 하나의 quiet bit pattern으로 정규화한다. SQLite NaN은 I/O 전에 오류이며 PostgreSQL은 native 특수값 비교를 유지한다.
AST/cache identity는 bit 기반이고 Form·Helpdesk no-op은 숫자 equality라 ±0 변경만으로 저장하지 않는다. Float serializer가 정확한 JSON token을
해석하며 공통 parser의 정밀도·자원 한도는 유지한다. [ADR-0068](adr/0068-binary64-field-and-finite-json-boundaries.md)을 따른다.
