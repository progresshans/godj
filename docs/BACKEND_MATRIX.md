# Backend 범위

공통 AST·historical state를 유지하고 backend 차이는 capability, compiler와 schema editor가 소유한다.
아래는 구현 범위이며 현재 변경의 모든 플랫폼 PASS를 의미하지 않는다. 실행 결과는 [Evidence](status/TEST_EVIDENCE.md)에 있다.

| 기능 | SQLite | PostgreSQL |
|---|---|---|
| Driver | modernc.org/sqlite, database/sql | pgx database/sql adapter |
| Query/CRUD | current scalar/FK AST와 typed write | current scalar/FK AST와 typed write |
| 문자열 함수 | `Length`는 첫 NUL까지, 대소문자는 SQLite 규칙. 원본 TEXT·UTF-8을 확인하고 `Reverse`는 코드 포인트를 뒤집는다. | `Length`는 문자 수, `Lower`·`Upper`는 DB collation을 따른다. text는 NUL 저장을 거부한다. 양 DB의 `Trim` 계열은 U+0020을 제거한다. [검증](status/TEST_EVIDENCE.md#q2-문자열-함수) |
| 문자열 결합·검색·치환·절단 | 각 문자열의 TEXT·UTF-8을 검사한다. `INSTR`·`REPLACE`는 NUL 뒤도 처리하고 `SUBSTR`는 첫 NUL까지의 문자를 사용한다. `Right`의 위치·길이는 같은 조회 범위에 바인딩한다. | `STRPOS`·`REPLACE`·`SUBSTR`·`LEFT`·`RIGHT`를 사용한다. 위치와 길이의 int64→int4 변환은 범위 초과 시 `22003`, 음수 부분 문자열 길이는 `22011`이다. 양 DB에서 결합은 NULL을 빈 문자열로 취급한다. [위치별 비교](status/TEST_EVIDENCE.md#q2-문자열-결합과-부분-추출) |
| `Repeat`·`LPad`·`RPad` | SQL에 등록한 Go 함수가 UTF-8 TEXT와 정수 타입을 확인하며 NUL 뒤도 처리한다. 음수 폭 표현식은 뒤에서 그만큼 문자를 덜어 낸다. 결과가 `SQLITE_MAX_LENGTH`를 넘으면 할당 전에 `CodeInvalidValue`를 반환한다. 더 낮은 연결 한도는 엔진이 적용한다. | 내장 함수의 음수 폭 표현식은 빈 값이다. 횟수·폭의 int4 변환 범위 초과는 `22003`, 내장 함수의 결과 크기 범위 초과는 `54000`, NUL은 `22021`이다. 두 DB에서 음수 반복 표현식은 빈 값이다. [입력 예제](DEVELOPER_EXPERIENCE.md#제목을-채우고-밑줄-만들기) |
| Read snapshot | pinned BEGIN의 첫 읽기 snapshot, 읽기 전용 callback·기존 retention/quarantine | REPEATABLE READ READ ONLY, 읽기 전용 callback·실패 연결 discard |
| Conflict insert | nullable column의 non-NULL 값을 포함한 명시적 unique tuple의 native no-op·0/1행 결과, ordinary/relation/coordinated session | 같은 AST·결과·session 계약, schema-qualified target |
| 행 잠금 | 명시적 SelectForUpdate는 빈 query에서도 unsupported | writable transaction의 UPDATE/NO KEY UPDATE·NOWAIT/SKIP LOCKED·명시적 root/관계 OF; nullable outer target·DISTINCT/window 제한 |
| 조회 후 생성/갱신 | owned transaction 또는 borrowed savepoint, native 읽기/쓰기 충돌 전파 | 같은 scope 계약과 기존 root 행 잠금; SKIP LOCKED·root를 제외한 명시적 target 거부 |
| Native bulk insert | 다중 VALUES·ordered RETURNING, uniqueness-only ignore·명시적 target update, 32766 parameters; 같은 statement의 중복 upsert key는 native 순서 적용 | 같은 AST/원자 batch·결과 소유권, 65535 parameters; 같은 statement의 중복 upsert key는 native cardinality 오류 |
| ManyToMany root manager | 같은 AST의 collection 조회/Distinct, add/remove/clear/set·nullable/nonunique through·retained ID/payload·self symmetry·AtomicRelation·cache 소유권 | 같은 runtime/AST·native conflict·incoming 정책, root transaction ownership |
| Borrowed session / model facade | UsingSession/InSession·기존 fence 참여, ordinary/relation/coordinated session lifetime과 warm/empty/eager query 검사 | 같은 공통 facade/runtime·native session 검사, outer transaction 소유권 |
| Borrowed session batch execution | 같은 pinned/transaction 연결의 source rowset·명시적 배치 크기·scan/yield 분리 | WITHOUT HOLD cursor·bounded FETCH·rowset close 뒤 같은 session의 yield; outer commit 소유권 유지 |
| Root batch execution | raw admission 뒤 연결 고정·같은 연결의 read/write/atomic·종료 후 root 복귀; retained lease 소유권 | WITH HOLD cursor·같은 연결의 read/write/atomic·동기 종료 SQL·종료 후 root 복귀; 실패한 cursor/transaction의 discard |
| Relation query | current forward/reverse, eager/prefetch | current-profile relation 경로 |
| Relation delete | supported FK/OneToOne의 CASCADE·PROTECT·SET_NULL, recursive collector·exact-key 삭제 | 같은 graph/runtime과 native FK·AtomicRelation |
| OneToOne | 명시적 cardinality·FK+UNIQUE·single reverse/prefetch·직접 조건/isnull/Boolean 조합·typed forward/reverse eager tree | 동일 공통 AST/runtime과 native 제약 |
| Migration | revision session, current Create/Delete/Add/Remove와 choices·Decimal precision·Unique·관계 cardinality/reverse namespace/delete policy AlterField의 검증된 형태 | current schema-bound lifecycle와 해당 capability |
| Populated scalar AddField | 명시적 상수 default의 sealed remake·1회 backfill, incoming FK·행·index·sequence 보존 | ADD COLUMN의 임시 DEFAULT 뒤 같은 transaction의 DROP DEFAULT, 관계·행·sequence 보존 |
| Explicit ManyToMany migration | 기존 through의 Add/Remove/Rename·reverse, DDL 없는 전체 graph/catalog 검증과 행·sequence 보존 | 동일한 상태·history 계약, endpoint/through 잠금·catalog 검증 |
| Automatic ManyToMany migration | 소유 table Create/Add/Remove/Rename·reverse, link PK·sqlite_sequence·rootpage 보존, managed pair index 이름 변경 | 같은 logical operation, link PK·table/sequence OID·last_value/is_called 보존, managed PK/FK/unique/sequence 이름 변경 |
| SQL projection | 이력 정의로 정방향·역방향 SQL과 테이블 재구성 순서 생성 | 지정 schema의 정방향·역방향 DDL과 제약·인덱스 순서 생성 |
| 일반 column index | DBIndex의 BINARY/ASC 단일 index·Create/Add/Alter/Remove·reverse·remake 보존·namespace/catalog 소유권 | column collation·default B-tree opclass의 단일 index·같은 lifecycle/소유권; Django pattern-opclass 추가 최적화는 별도 |
| Field/model uniqueness | column·named tuple unique index·Create/Add/Alter와 constraint Add/Remove·reverse·remake 보존·모든 key catalog | column·named tuple UNIQUE·독립 B-tree·Create/Add/Alter와 constraint Add/Remove·reverse·모든 key catalog |
| System state | file-backed cooperative runtime와 explicit operator | schema-bound cooperative runtime와 explicit operator |
| CGO | pure Go 경로 | pure Go 경로 |

CASCADE의 native 기반은 양 DB에서 FK를 `ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED`로 생성한다.
정책 변경·역방향은 SQLite의 sealed remake와 PostgreSQL constraint timing ALTER를 사용하며, 실제 timing drift를 거부한다.
SQLite의 retained FK/unique·행·sequence 보존과 required 순환 생성/삭제·deferred COMMIT 실패 후 정리를 영향 범위에서 검증했다.
PROTECT/SET_NULL은 기존 즉시 검사 표현을 유지한다. 공통 ORM과 generated project deleter는 CASCADE의 전체 도달 그래프를 고정하고,
모든 보호 검사 뒤 SET_NULL·중복 없는 exact-key 삭제를 실행한다. Transitive fingerprint는 후손의 변경도 I/O 전에 거부한다.
TicketLabel의 migration·scoped 소비자와 양 DB CASCADE/PROTECT·실패 경로를 연결했다.
[GDJ-0098](../work/0098-cascade-and-ticket-label-links.md)은 source `93e77bd9c19d6e7b137de3a068c40a403970e73d`의 Hosted 전체 통합까지 완료했다.

## 현재 schema와 query 폭

기본값 AddField는 revision-fenced lifecycle과 자동 계획·SQL projection에 연결했다. Nullable 필드도 선언한 값을 기존 행에
채우며 최종 DB default는 남기지 않는다. Scalar 저장 한도·unique 제약은 유지하고 실패 시 catalog·history·revision도 rollback한다.
Default 없는 required 추가는 빈 테이블을 요구한다. Legacy SQLite DirectExecutor는 기존 empty-table 제한을 유지한다.
PK·FK 기본값과 callable default는 후속 범위다. 등록한 Go 함수의 행 접근은 [적용 당시 모델의 데이터 변환](#적용-당시-모델의-데이터-변환)을 따른다. [소유권](adr/0064-historical-relation-graphs-and-sqlite-remakes.md)을 따른다.

채운 테이블의 `AlterField`는 같은 열의 NULL 허용 여부를 양방향으로 바꾸며, 고유성과 선언한 상수 기본값도 함께 변경할 수 있다.
필수 열로 바꿀 때 기본값은 기존 NULL에만 적용한다. 최종 열에는 DB 기본값이 없으며, 되돌릴 때 이미 채운 행의 값은 보존한다.
명시적 기본값 없이 NULL이 남으면 필수 제약에서 실패한다. 고정 Django의 SQLite schema editor와 같이 `blank=True`인 문자열·바이너리 열은 이때 각각 빈 문자열·빈 바이트로 채운다.
PostgreSQL은 같은 입력의 기존 NULL을 거부한다. 중복값이나 NULL로 실패하면 해당 migration의 행·제약·기록·revision이 함께 롤백된다.
SQLite는 인덱스와 키 할당 상태를 보존하는 테이블 재생성을 사용한다. PostgreSQL은 잠긴 테이블에서 제약 변경과 값 갱신을 실행한다.

두 DB는 이 NULL 허용 변경과 기본값을 선언한 필드 추가·제거를 적용할 때 정의의 `HistoryDigest`를 각각 BLOB·BYTEA 32바이트로 기록한다. revision과 이력 해시는 각 앱·migration 이름에 대응하는 값까지 검증한다. 마지막 해시를 역적용한 뒤에도 recorder는 형식 2를 유지한다. [기록 형식과 기존 DB 처리](ARCHITECTURE.md) · [양 DB 검증 범위](status/TEST_EVIDENCE.md#m1-적용한-migration의-정의-대조)

Schema는 Auto primary key, signed int64 Integer(nullable/default 포함), Char, Email, URL, Slug, File, Image, Text, Date, DateTime, Time, Duration, Float, Decimal, Binary, UUID, JSON, Boolean과 AutoField-target ForeignKey/OneToOne을 지원한다.
일반 Integer는 양 DB에서 BIGINT이며 자동 ID·identity와 구분한다. [정수 의미](adr/0059-signed-integer-field-and-model-growth.md)를 따른다.
Text는 양 DB에서 저장 길이 제약 없는 TEXT이며 nullable/string default를 지원한다. [Form widget·빈 입력 의미](adr/0060-text-field-and-form-widget-semantics.md)는 저장 nullability와 구분한다.
DateTime은 UTC 연도 1..9999·microsecond 정밀도다. SQLite DATETIME의 고정 여섯 자리 UTC text와 PostgreSQL TIMESTAMP WITH TIME ZONE을 사용하며
nullable/time default·comparison/F·projection/Min/Max를 지원한다. [시간 값과 남은 범위](adr/0061-datetime-field-and-canonical-instant-values.md)를 따른다.
String/int64 choices는 DB 제약을 추가하지 않는다. Choices-only AlterField는 양 DB의 revision-fenced lifecycle에서 DDL 없이 상태·recorder를 갱신하며 물리 catalog 검증은 수행한다. [선택값 의미](adr/0063-model-choices-and-metadata-only-migrations.md)를 따른다.
`schema.DBIndex(bool)`와 SlugField의 기본 index는 `ColumnIndexes` capability를 통해 양 DB lifecycle에 연결한다.
PrimaryKey/Unique는 별도 일반 index를 만들지 않으며 flag는 history와 생성 metadata에 남는다.
일반 index의 추가/제거·unique 전환과 같은 저장 구조의 string 의미 변경은 선언한 범위에서 원자적으로 실행한다.
미선언/변조 index·다른 owner의 이름·capability 누락은 거부한다. [Slug/인덱스 의미](adr/0084-slug-fields-and-column-index-ownership.md)를 따른다.
Column uniqueness는 `schema.Unique()`·IR·생성 metadata·historical definition/digest·자동 변경 계획까지 연결했다.
PK는 이미 고유하므로 별도 Unique flag를 정규화하며, Unique FK는 many-to-one/reverse collection을 유지한다.
양 DB는 field·named model uniqueness의 `UniqueConstraints` capability를 제공하며 정확히 선언한 native constraint/index만 허용한다.
Named model constraint의 CreateModel/AddConstraint/RemoveConstraint·역방향·자동 계획과 native 실행을 연결했다.
SQLite는 별도 unique index의 모든 BINARY ASC key와 rowid를 검사하며 FK remake에서 유지되는 index를 재생성한다.
PostgreSQL은 모든 conkey/indkey·방향·collation·operator class를 검사한다. CreateModel의 named 제약은 CREATE TABLE 뒤 별도 ALTER로 추가하여
같은 field의 여러 선언도 native 이름별로 남긴다. 모든 statement는 같은 migration transaction과 operation에 속한다.
ORM은 수정한 member가 속한 복합 제약을 전체 candidate로 사전 검증한다. Category Label의 Form/Admin/API/client도 이 경로를 사용한다.
검증 대상인 모든 모델·direct/transitive target의 미선언 index는 거부한다. Legacy direct editor에는 이 capability를 확장하지 않는다.
기존 중복으로 UNIQUE 추가/역방향 적용이 실패하면 행·catalog·revision/recorder를 보존하고 명시적 수정 후 재시도한다.
Insert/update의 non-PK 충돌은 `integrity_error/unique_constraint`이며 native cause와 context 취소를 유지한다.
공통 ORM의 생성·수정 고유성 사전 검증은 같은 typed mutation과 양 DB exact 조회를 사용하며 저장 제약을 대체하지 않는다.
Form/Admin/API는 확인된 입력 거부를 field/non-field 진단으로 전달한다. Helpdesk 외부 UUID의 실제 migration·양 DB HTTP
소비자와 SQLite 기반 generated client를 연결했다. 실행 오류·취소·rollback 실패는 입력 오류로 바꾸지 않는다.
Column uniqueness 통합은 [GDJ-0095](../work/0095-model-uniqueness.md), named 제약·Label 소비자 통합은 [GDJ-0097](../work/0097-composite-uniqueness-and-labels.md)에서 완료했다. [제약 소유권](adr/0072-column-uniqueness-and-constraint-ownership.md)을 따른다.
OneToOne은 Unique FK와 별도 cardinality를 보존하며 default/named/hidden reverse와 required/nullable 선언을 지원한다.
`AlterFieldRelation` capability는 같은 target/delete policy에서 cardinality·reverse 이름과 관련 Unique 변경을 실행한다.
Unique가 그대로면 metadata-only이며 달라지면 실제 DDL이 필요하다. 기존 중복에 의한 적용 실패는 행·catalog·recorder/revision을 보존한다.
성공한 역방향 적용은 이전 cardinality·reverse 이름·Unique 상태를 복구한다.
Single reverse의 정상 부재·cardinality 오류·cache/prefetch와 양 DB PROTECT/SET_NULL을 연결했다.
단일 reverse는 관계/field isnull과 nullable/Boolean을 포함한 현재 scalar lookup·IN·AND/OR/NOT를 지원한다.
자식의 부재는 physical FK nullability와 별개이며, 조건이 존재를 요구하면 INNER, 나머지는 LEFT OUTER로 부모 행을 보존한다.
일반 Unique FK의 collection reverse는 기존 direct non-null exact 범위를 유지한다. Typed reverse/mixed eager tree를 구현했으며
Facade의 reverse selector·문자열 mixed path도 같은 tree를 사용한다. Forward With/Clear와 명시적 reverse Set은
required/nullable·unsaved·재할당·native 중복 실패의 메모리/저장 경계를 보존한다. Required OneToOne Clear는 메모리에서 가능하나
Save/Unwrap은 I/O 전 required 오류다. Cold reverse clear는 조회 없이 아무 자식도 바꾸지 않는다.
명시적 PK 0의 관계 presence와 absence를 구분한다. PostgreSQL은 새 AutoField 행의 수동 PK INSERT/identity sequence 조정을
현재 unsupported로 거부한다. 이는 key-present target의 관계 할당과 별개이며, 없는 target의 FK 저장은 실제 제약으로 거부한다.
ServiceReport migration·scoped ModelChoice Form/Admin·JSON CRUD/reverse·OpenAPI/client를 연결했다.
Runtime의 관계 삭제는 양 backend의 CoordinatedAtomicRelation과 동일 transaction/fence를 사용한다.
[GDJ-0096](../work/0096-one-to-one-service-reports.md)의 소비자 통합 milestone을 완료했으며 source·플랫폼 범위는 TEST_EVIDENCE가 소유한다.
[일대일 의미](adr/0073-one-to-one-cardinality-and-reverse-objects.md)를 따른다.
Date는 timezone/clock 없는 Gregorian 연도 1..9999의 `calendar.Date`다. 양 DB에서 DATE와 canonical `YYYY-MM-DD`를 사용한다.
Nullable/default·comparison/IN/F·projection/Min/Max·forward relation을 지원하며 [날짜 경계](adr/0065-calendar-date-field-and-input-boundaries.md)를 따른다.
Time은 자정을 포함하는 날짜·시간대 없는 clock과 별도 NULL이다. 양 DB TIME과 canonical clock parameter를 사용하며
literal/default·typed/dynamic query·IN/F·projection/Min/Max·forward relation을 연결했다. PostgreSQL timetz와 구분하고
SQL text scanner의 precision/24:00 경계는 [ADR-0066](adr/0066-clock-time-field-and-precision-boundaries.md)를 따른다.
Decimal은 immutable coefficient/exponent와 명시적 max_digits 1..1000·decimal_places 0..max_digits를 사용한다.
SQLite BLOB numeric order key와 PostgreSQL NUMERIC(p,s)는 초과 scale을 반올림하지 않는 공통 write 검증을 거친다.
Typed/dynamic comparison·IN·F·projection·Min/Max와 generated root/eager scan, historical create/add/remove를 연결했다.
Form/Admin의 원문 precision 검증과 Helpdesk 예상 비용의 fixed-scale JSON/OpenAPI·독립 client까지 연결했다.
Precision-only AlterField는 기존 값을 변경 전후 범위로 검사하고, SQLite에서는 metadata만, PostgreSQL에서는 NUMERIC typmod를 변경한다.
Reverse의 범위 초과는 값을 반올림하지 않고 실패한다. SQLite의 Django NUMERIC 물리 형식 채택·unbounded NUMERIC·일반 타입 변경과 독립적인 기본값 변경은 미지원이다.
[정확한 값·물리 저장 경계](adr/0069-exact-decimal-values-and-storage.md)를 따른다.
UUID는 모든 128-bit pattern의 복사 가능한 값과 별도 NULL을 사용한다. SQLite CHAR(32)의 canonical lowercase hex TEXT와 PostgreSQL native UUID를 연결했다.
Typed/dynamic comparison·IN/F·projection·Min/Max·forward 및 현재 reverse exact scalar, historical create/nullable add와 reverse를 지원한다.
PostgreSQL 17의 UUID Min/Max는 canonical text의 C collation 집계 뒤 native UUID로 반환하며, NULL 정렬 위치는 DB별 기존 의미를 유지한다.
Form/Admin/API와 Helpdesk 외부 참조·독립 client를 연결했다. UUID PK/FK·generation/callable default는 별도 범위다. Column uniqueness는 위 backend별 범위를 따른다. [UUID 값과 저장](adr/0070-uuid-model-values-and-storage.md)을 따른다.

Char/Text의 literal `IExact`는 공통 AST에서 root와 관계 경로에 적용한다. SQLite는 LIKE literal escape,
PostgreSQL은 양쪽 UPPER와 column::text 변환을 사용한다. Go에서 Unicode를 casefold하지 않으며 현재 PostgreSQL의
UTF8/libc/C profile을 유지한다. NULL/F/JSON RHS의 지원으로 넓히지 않는다.
[비교·사용자 생성 정책](adr/0076-credential-snapshots-and-session-binding.md#문자열-iexact와-사용자-생성-중복-정책)을 따른다.

Binary는 immutable 원래 bytes를 SQLite BLOB와 PostgreSQL bytea로 저장하며 빈 바이트와 SQL NULL을 구분한다.
양 DB의 typed/dynamic 비교·IN/F·정렬·투영·Min/Max·관계 경로와 상수 default 추가·index/unique lifecycle을 연결했다.
PostgreSQL bytea Min/Max는 hex의 C collation 집계 후 bytes로 복원하는 명시적 확장이다.
SQLite의 외부 TEXT/숫자 저장을 bytes로 암묵 변환하지 않는다. `MaxLength`는 디코딩된 입력 길이이며 일반 ORM/기존 출력에
소급하지 않는다. `AlterFieldInputPolicy`는 다른 속성이 같은 편집 가능 여부 또는 Binary 길이 변경을 DDL 없이 적용하고,
catalog 검증·recorder/revision·역방향 의미를 유지한다. [Binary/입력 정책](adr/0085-binary-fields-and-model-input-policy.md)을 따른다.

JSON은 immutable 문서와 exact number token을 사용하며 nil pointer(SQL NULL)와 JSON null을 구분한다.
SQLite TEXT/JSON_VALID CHECK와 PostgreSQL native JSONB, strict read·parameter·historical create/add/reverse를 연결했다.
Exact/IN/F exact·isnull·projection·forward와 non-null reverse exact를 지원한다. 명시적 key/index 경로의 exact/IN/isnull을 typed/dynamic과 같은 AST로 연결했다. PostgreSQL은 root/path·forward contains/contained_by를 native JSONB 연산으로 처리하고 SQLite는 capability 오류로 거부한다.
Root/path·forward has_key/has_keys/has_any_keys도 지원한다. PostgreSQL native JSONB membership과 SQLite object-key 의미,
SQLite의 literal empty/NUL 보정·빈 목록 확장은 ADR-0071/DEV-0017에 명시한다. Root JSON 경로 projection도 typed nullable 결과로 연결했다. 관계 filter source의 root scalar/JSON 경로 DTO는 같은 JOIN과 선택값 기준 DISTINCT를 사용한다. Forward 대상의 JSON 문서 전체와 경로도 nullable DTO로 연결한다. Literal JSON의 gt/gte/lt/lte는 root/path·forward에서 DB별 의미로 처리한다. SQLite path의 array/object RHS는 미지원이며 whole field와 PostgreSQL path는 지원한다. JSON root/path·forward 정렬은 backend 값 의미와 정확한 경로 숫자를 유지한다. Literal 문자열 IContains도 root/path·forward에서 지원한다. SQLite는 저장 TEXT/정확한 subtree와 ASCII 문자 범위, PostgreSQL은 native JSONB TEXT 변환과 UPPER/LIKE를 사용한다. SQL NULL/missing·JSON null의 차이와 정확한 숫자/NUL 검색 정책은 ADR-0071/DEV-0017을 따른다. JSON Min/Max·ordered F·collection value/path projection·정렬은 현재 미지원이다. Single reverse OneToOne의 값/경로 선택은 공통 single-valued 경로를 사용한다.
GoDj write의 object key 정규화와 native JSONB numeric equality·지수 전개를 구분하며 PostgreSQL NUL과 readback 크기 초과를 거부한다.
Form/Admin/API·OpenAPI와 Helpdesk JSON 소비자·독립 client를 연결했다. Helpdesk는 native readback 뒤 응답 한도 검사까지 transaction 안에서 처리한다. [JSON 값과 저장](adr/0071-json-values-and-native-storage-boundaries.md)의 범위를 따른다.

이 기능의 현재 검증 완료 여부는 [CURRENT](status/CURRENT.md)와 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)가 소유한다.


Columnless ManyToMany 선언과 자동 storage projection·generated metadata는 지원한다. 명시적 through의 선택한 두 FK는
nullable이거나 pair unique가 없어도 기존 제약을 유지한다. `ExplicitManyToMany` capability는 Add/Remove/Rename·reverse와
retained binding의 전체 historical graph/catalog 검증을 소유하며 데이터·DDL을 재작성하지 않는다. Definition/digest와 자동 계획은
선언을 보존하고, 최초 생성은 모델과 선택한 FK를 만든 뒤 AddManyToMany를 배치한다.
`AutomaticManyToMany` capability는 같은 logical operation 안에서 소유 table의 Create/Add/Remove/Rename·reverse를 수행한다.
Raw CreateModel의 columnless 선언·자동 계획과 SQL projection도 지원한다. 실제 관리 밖의 참조를 조용히 retarget하지 않으며,
transient table과 파생 제약 이름까지 초기/최종 검증한다. 소유 table끼리의 의존성은 먼저 생성·역순 제거하고, owner의 저장 FK가
자신의 intermediary를 다시 참조하는 생성 순환은 모델을 만든 뒤 AddField로 작성한다. 일반 collection manager/query는 아직 미지원이다.
모든 Django Field, relation-as-PK, arbitrary `to_field`나 범용 constraint/index migration을 지원하지 않는다.
Scalar comparison·Boolean composition·same-model field reference와 projection/aggregate는 구현한 AST 범위 안에서만 허용한다.
같은 source와 single-valued 관계의 literal/F·int64/float64 산술·CASE를 projection·비교·정렬·그룹 키와 집계 operand에 연결한다.
계산식의 원본 field metadata와 결과 kind/nullability를 구분하며 비교의 NOT는 SQL 3값 의미를 유지한다.
계산된 값의 COUNT/MIN/MAX와 int64/float64 SUM/AVG를 지원한다. GDJ-0126은 exact Decimal 산술·계산식 SUM/AVG와
최종 target 정밀도를 검사하는 UPDATE를 구현하고 source `b66a5aad`의 양 DB·세 mode·전체 플랫폼 통합과 원본 증거 대조를 완료했다.
PostgreSQL native NUMERIC와 SQLite exact BLOB의
division scale·zero division 차이는 [Decimal 의미](adr/0069-exact-decimal-values-and-storage.md)를 따른다.
GDJ-0128은 Duration ± Duration·부호 반전, DateTime ± Duration·Duration + DateTime·DateTime 차이와 computed Duration
SUM/AVG를 구현했다. SQLite의 fractional 평균과 시각을 합친 뒤 최종 경계에서 반올림하고 PostgreSQL은 UTC 이동과
원본/중간/최종 범위를 검사한다. 현재 source `012191bf`의 양 DB·세 mode native
소비자·관측과 전체 플랫폼 통합 검증·원본 증거 대조를 완료했다. [실행 기록](status/TEST_EVIDENCE.md)을 따르고 고정 Django의
평균 이동·범위 차이는 [DEV-0022](DEVIATIONS.md#dev-0022--temporal-계산의-정확한-범위와-평균-이동)에 기록한다.
GDJ-0129는 UTC Date/Time 추출과 달력/시계 part의 함수 AST·typed/dynamic·양 backend 및 생성/HTTP 소비자를
구현했다. SQLite의 canonical storage class와 PostgreSQL의 finite Date/DateTime·24:00 제외 Time 입력을 추출 전에
검사한다. Source `153cf765`의 생성 ORM·독립 Django 비교·Helpdesk 양 DB 실행은 세 mode에서 확인했으며,
같은 source의 전체 플랫폼 통합도 완료했다. 환경별 범위는 [실행 기록](status/TEST_EVIDENCE.md)을 따른다.
GDJ-0130은 타입을 유지하는 TruncYear/Quarter/Month/Week/Day/Hour/Minute/Second를 같은 AST에 연결한다.
PostgreSQL은 Date의 timestamp·Time의 interval 입력 타입과 DateTime의 UTC 변환을 명시하고,
SQLite는 원본 전체를 검사한 뒤 Gregorian 구성요소를 절삭한다. 월요일 주 시작과 작은 구성요소의 제거를 따르며
기존 Date()/Time() cast와 구분한다. Source `0ce12980`의 양 DB·독립 관측·생성/HTTP 소비자·전체 플랫폼 통합을 완료했다.
GDJ-0131의 Duration 배율·나눗셈은 Integer/Float/Decimal의 원 숫자 domain과 정확한 분수를 유지하고,
최종 Duration 읽기/쓰기에서 half-even으로 반올림한다. Duration 사이의 비율은 정확한 나눗셈 결과를 finite Float으로 변환한다.
SQLite는 독립 계산 값과 canonical query key, PostgreSQL은 NUMERIC pair와 BYTEA query key로 같은 AST를 실행한다.
기존 native AVG 출처·SQLite 모델 저장 범위와 계산 결과의 전체 모델 범위를 구분한다.
GDJ-0132의 Date ± Duration은 UTC 자정에서 이동한 DateTime, Date/DateTime 사이의 차이는 Duration이다.
Time ± Duration은 최종 반올림 뒤 하루 안으로 정규화하고 Time 차이는 같은 날짜에 놓은 부호 있는 Duration이다.
양 DB 모두 계산/NULL 전파 전에 실제 operand의 물리 타입과 전체 모델 범위를 검사하며 PostgreSQL session timezone을 따르지 않는다.
같은 행 UPDATE·집계·명시 결과 stage와 실패/rollback을 포함한 두 확장은 source `c12b5c0f`의 양 DB·세 mode·
독립 Django 비교·생성/HTTP 소비자·전체 플랫폼 통합을 완료했다. 계약과 차이는
[ADR-0090](adr/0090-query-update-and-scalar-expressions.md), [DEV-0024/0025](DEVIATIONS.md)를 따른다.
GDJ-0133은 명시적 IANA 시간대의 지역 Date/Time·구성요소 추출과 절삭을 같은 AST에 연결했다.
SQLite는 고정 전환표의 binary search, PostgreSQL은 같은 전환표를 bound 배열과 `width_bucket`으로 조회한다.
서버·session timezone에 의존하지 않으며 원본 UTC·지역 civil value·최종 UTC 결과의 전체 모델 범위를 검사한다.
Overlap/gap의 절삭은 전환 전 offset을 사용하고, 양 DB의 SELECT와 UPDATE는 같은 UTC instant를 유지한다.
Source `55928651`의 독립 Django 비교·생성 소비자·Helpdesk 양 DB 세 mode와 전체 플랫폼 통합 검증을 완료했다.
환경별 실행은 [TEST_EVIDENCE](status/TEST_EVIDENCE.md), 고정 Django와의 차이는 [DEV-0023](DEVIATIONS.md#명시적-시간대의-변환-범위와-update)을 따른다.
Locale·localized naive 입력·일반 wall-time 산술·사용자 설정 저장과 named annotation·나머지 function/subquery/window는
별도 미완료 범위다.
GDJ-0127은 collection 숫자/Decimal 계산·CASE·computed FILTER를 완료된 집계에 연결했다. 조건부 COUNT 소비자와
runserver 준비·진단, macOS ARM relation 소비자 분할을 보완했으며 source `012191bf`의 양 DB·세 mode·전체 플랫폼에서
필수 실행과 원본 증거 대조를 완료했다. 이전 실패와 보완의 실행 상세는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)가 소유한다.
일반 행 projection·computed WHERE·정렬·UPDATE의 single-valued 경계는 유지한다.
Forward FK/OneToOne·reverse OneToOne 혼합 operand와 양쪽 scalar 비교는 GDJ-0124에서 구현했고,
source `7afe56f7`의 양 DB·세 모드·전체 Hosted 통합과 원본 증거 대조를 완료했다. [실행 기록](status/TEST_EVIDENCE.md)을 따른다.
SQLite의 각 integer 노드와 Decimal physical operand 검사, PostgreSQL native 오류/constant folding 차이를 유지한다.
명시적 결과 stage는 선택한 열의 kind·NULL과 원본 plan의 필터·정렬·DISTINCT·slice를 보존하며,
결과 열의 계산·필터·정렬·그룹·재집계와 단일 statement Page를 지원한다. 원 모델 FieldRef와 결과 scope를
구분하고, 같은 단계의 중첩 집계나 다른 scope/선택되지 않은 열은 거부한다. 빈 projection의 0행과
terminal COUNT의 0 한 행, Duration AVG의 native 비교와 마지막 decode도 구별한다.
구현 경계는 [Scalar 표현식](adr/0090-query-update-and-scalar-expressions.md)과
[결과 단계](adr/0091-grouped-results-and-having.md), 실제 실행은 Evidence를 따른다.
Scalar COUNT/MIN/MAX/SUM/AVG와 현재 관계 filter를 연결한다. Related/filtered aggregate는 unsliced·non-distinct 원본을 요구한다. 관계 COUNT는 원래 JOIN·Distinct·정렬·
슬라이스의 결과 행 수를 센다. Eager Count는 selected projection을 먼저 제외한다.
별도 그룹 결과는 scalar/finite single-valued 키, COUNT(*)와 root/related field의 COUNT/MIN/MAX,
정수·Float·Decimal·Duration의 SUM/AVG, 명시적 DISTINCT·조건부 집계·선택 결과의 HAVING·정렬을 구현한다.
GDJ-0125는 reverse FK·M2M을 포함한 collection 필드와 FILTER 경로도 같은 AST에 연결했다.
NULL 키·빈 관계를 보존하고 원본 collection Filter의 마지막 materialized JOIN과 행 곱·부정 EXISTS를 유지한다.
Grouped source의 Distinct는 집계 전 JOIN 행을 줄이지 않는다. Group Count는 현재 group slice를 세며
Page의 전체 그룹 수와 행은 한 statement snapshot에서 읽는다. GDJ-0127의 collection 계산식도 같은 JOIN 행에서
계산한 뒤 집계하며 source/stage·NULL·입력 검증을 유지한다. 일반 named annotation·JSON/collection 그룹 키는 미지원이다.
원본 slice/eager/lock와 비키 ordering 등의 제한은
[그룹 의미](adr/0091-grouped-results-and-having.md)를 따른다. GDJ-0125 source `fceff454`의 양 DB·세 mode·전체 플랫폼 통합 검증을 완료했다.
SUM/AVG의 빈 원본/모두 NULL 결과는 NULL이다. 정수 AVG는 Float이며 결과 종류를 원본 field metadata와 구분한다.
SQLite 정수 SUM은 중간 int64 overflow도 거부하고 PostgreSQL은 넓은 native 결과를 마지막 bigint cast에서 검사한다.
SQLite Decimal은 exact BLOB operand와 독립 aggregate 상태로 계산하고 PostgreSQL native NUMERIC와 같은 division scale을
사용한다. 원본 precision과 전역 Decimal 결과 한도를 구분한다. Duration AVG의 SQLite binary64 계산/결과 half-even과
PostgreSQL native INTERVAL/HAVING 차이를 유지한다. 각 backend의 잘못된 저장값·numeric failure를 조용히 NULL이나 float로
바꾸지 않는다. Decimal MIN/MAX도 각 기여 입력의 physical 값과 선언 precision을 검사하고 FILTER로 제외한 행은 검사하지 않는다. 상세 범위는 [숫자 집계](adr/0091-grouped-results-and-having.md#숫자-합계와-평균), 현재 실행 범위는 Evidence를 따른다.
유한한 여러 단계의 forward FK는 required/nullable source의 scalar comparison·icontains·isnull·IN과 AND/OR/NOT을 같은 AST로 처리한다.
Nullable JOIN은 필터가 대상 존재를 요구하면 INNER, 나머지는 LEFT OUTER이며 부정 조건은 joined 대상 column의 NULL을 보정한다.
선언상 nullable과 optional JOIN 뒤 nullable을 같은 operand 판단에 반영한다. Source-key isnull은 마지막 target JOIN만 생략하며 상위 경로와 optional NULL을 보존한다.
Typed/dynamic 대상은 Integer·Float·Decimal·UUID·Char/Text·Date·DateTime·Time·Duration의 nullable/non-null과 Boolean이다.
Forward 대상의 11종 scalar와 JSON 문서/경로를 root field와 함께 typed DTO로 선택하며, 관련 값은 항상 nullable pointer로 반환한다. 같은 forward scalar에 ASC/DESC를 제공하고 정렬에만 등장하는 optional 경로도 행을 보존한다.
원본 field metadata는 유지하고 target 부재·SQL NULL을 표현한다. Single reverse OneToOne의 값 선택/정렬과 혼합 경로를
같은 AST로 연결한다. Related 숫자의 MIN/MAX는 Numeric operand로, dynamic ordered 값은 DynamicScalar로 연결한다.
여러 selected direct·nested forward relation과 다른 forward/reverse filter JOIN의 All/First·중복·Distinct·슬라이스를 지원한다.
선택한 경로의 모든 prefix를 한 SQL로 읽고 하위 관계 접근에 cache를 넘긴다. 입력 tree는 깊이 64·중복 포함 1024 node로 제한하며
Count는 구조·binding 검사 뒤 projection을 제외한다. 실행 환경별 근거는 [테스트 증거](status/TEST_EVIDENCE.md)가 소유한다.
Forward/reverse/ManyToMany의 mixed scalar 조건·AND/OR/NOT·isnull·IN을 같은 keyed AST로 처리한다.
한 Filter와 연속 Filter의 collection scope를 구분하고 중복·Distinct·Count와 부정 EXISTS를 유지한다.
ManyToMany direct/nested/filtered prefetch는 양방향·nullable/nonunique through·self와 여러 selection을 같은 runtime에서 처리한다.
기본 조회는 기존 through query와 target eager projection으로 999 owner key씩 읽은 전체 결과를 함께 반환한다.
Custom target filter를 위한 `ResultPrefetch`의 owner projection·join 재사용·batch 소속 검사를 양 DB compiler에 연결했다.
Nested typed/path API는 기본 collection query와 공통 materialization으로 연결했다.
Custom target Filter·OrderBy·Distinct와 하위 prefetch 설정을 generated API에 연결했다.
Held query의 조건·설정과 manager 변경 뒤 기본 조회를 구분한다. 설정된 target query의 eager·추가 prefetch에 하위 설정을 전달한다.
Owner별 slice를 Query AST·양 DB window compiler와 runtime/generated named snapshot에 연결했다.
Snapshot·Limit/Offset·Read는 일반 manager와 별도 결과를 유지하며 nested/eager graph와 session lifetime을 보존한다.
Custom ManyToMany는 grouping/membership에 같은 전체 owner 집합을 사용한다. 큰 integer IN은 SQLite JSON array parameter와
PostgreSQL bigint array parameter로 조회해 owner 집합을 나누거나 정수 정밀도를 낮추지 않는다.
Native `BatchQueryer`는 ordinary/relation/coordinated session과 root backend의 pinned executor를 지원한다.
공통 `MaterializeBatches`·`IterateBatches`와 generated plain/eager/prefetch `Iterate(ctx, size, callback)`를 연결했다.
양수 배치 크기와 comparable backend identity(일반적으로 pointer)가 필요하다. Callback context로 ORM 읽기·쓰기를 실행하며
root 모델은 종료 뒤에도 사용할 수 있고 borrowed 모델은 session과 함께 만료된다. 원본 full cache는 읽거나 채우지 않는다.
한 배치의 graph·generated wrapper가 완성된 뒤에만 해당 배치를 공개한다. Reverse OneToOne eager는 배치 사이의 cardinality
검사를 위해 고유 owner별 관계 키를 유지한다. Decoded 모델 buffer는 현재 배치 범위이며 key ledger는 고유 owner 수에 비례한다.
Raw QuerySet.Iterate의 graph 없는 callback은 configured prefetch를 계속 명시 오류로 거부한다.
단일 FK/역방향 OneToOne prefetch와 하위 컬렉션을 같은 graph로 연결하며 root eager와 직접 조합해 이미 읽은 부모를 재사용한다.
Reverse FK collection과 ManyToMany의 target eager·하위 prefetch를 같은 graph에 연결하고 파생 query의 설정을 유지한다.
단일 관계 target의 Filter·OrderBy·Distinct·eager 구성을 지원한다. 이미 읽은 부모는 custom query를 건너뛰며 명시적 하위 경로는 유지한다.
필터로 제외된 required target은 해당 관계 접근에서 missing 오류를 반환하며 부모 목록 조회는 성공한다. Nullable/reverse 부재는 bool로 구분한다.
Collection value projection/ordering·collection 계산식은 미지원이다. Collection field aggregate는 위 GDJ-0125 구현·검증 상태를 따른다. 관련 값의 UPDATE assignment는 CASE 안에서도 거부한다.
OneToOne reverse/mixed materialization과 facade selector·문자열 경로는 같은 JOIN/행 검증 경로에서 지원한다.
Incoming 정책을 가진 target의 outgoing FK는 보존하며 PROTECT·SET_NULL·삭제는 기존 AtomicRelation과 native FK 제약을 따른다.
[관계 lookup 의미](adr/0040-composable-typed-boolean-predicates-and-article-search.md#직접-forward-대상의-scalar-lookup)를 따른다.
유한한 self/cyclic forward 조회는 위 범위에 포함한다. 일반 순환 관계의 migration·mutation이나 object identity 공유까지 지원한다는 뜻은 아니다.
지원하지 않는 표현은 silent fallback이나 client-side full scan으로 바꾸지 않는다.

## 모델 이름 변경

`RenameModel`은 같은 앱 안에서 이전·이후 모델의 논리 이름, Go 이름, 물리 테이블을 명시한다. 정규화한 선언에 이름에서 유래한 기본 reverse 이름이 있으면 목적 선언에서 새 이름을 쓰거나 기존 이름을 유지할 수 있다. 다른 필드·제약 변경은 각각의 연산으로 기록한다. [선언 규칙](../schema/ir/model_rename.go)

SQLite와 PostgreSQL은 테이블 이름이 바뀔 때 모델과 소유한 자동 중간 테이블을 제자리에서 변경한다. SQLite는 관리하는 인덱스를, PostgreSQL은 identity sequence와 PK·FK·고유 제약 및 인덱스의 이름을 새 테이블에 맞춘다. 이름을 고정한 테이블은 양방향 SQL이 비어 있고 논리 상태와 적용 기록이 바뀐다. 실제 테이블명 변경과 충돌하는 외부 FK·뷰 또는 이미 사용 중인 목적 테이블은 적용을 막는다. [SQLite 실행](../db/sqlite/migration_model_rename.go) · [PostgreSQL 실행](../db/postgres/migration_model_rename.go) · [검증 범위](status/TEST_EVIDENCE.md#m1-모델-이름-변경과-관계-보존)

## 모델 삭제와 역적용

SQLite와 PostgreSQL에서 `DeleteModel`은 대상의 자동 다대다 중간 테이블을 먼저 삭제하고 모델 테이블을 삭제한다. 역적용은 모델, 제약, 소유한 중간 테이블을 당시 선언으로 다시 만든다. 복원한 테이블은 비어 있다. 남아 있는 대상 모델과 별도로 선언한 through 모델은 각각의 migration에서 관리한다. 적용 기록은 삭제 정의와 선행 정의의 해시를 DDL과 같은 트랜잭션에 저장한다. [모델 연산](../migrations/delete_model.go) · [양 DB 비교 범위](status/TEST_EVIDENCE.md#m1-모델-삭제와-빈-테이블-복원)

## 기존 열의 필드 이름 변경

프로젝트가 기존 필드의 이름을 바꾸면 작성한 migration에 `RenameField`와 정규화된 이전·이후 필드를 기록한다. `Name`, `GoName`, `Column`으로 논리 이름, 생성 식별자, 물리 열을 지정한다. 이전·이후 `Column`이 같으면 행과 열을 그대로 두고 역사 상태와 적용 이력을 갱신한다. 필드 종류·기본값·NULL 허용 여부 등의 변경은 다음 연산에 기록한다. `makemigrations`는 작성한 이름 변경을 재구성한다. 삭제와 추가만으로 같은 필드인지 결정할 수 없는 선언은 명시적 migration을 요구한다. [연산](../migrations/rename_field.go) · [작성 후 감지 검사](../internal/migrationautodetect/detect_test.go)

이름 변경은 필드 순서, 이름 있는 고유 제약의 열 순서, ImageField의 크기 필드, 명시적 중간 모델의 관계 필드를 보존한다. 기본 키의 열을 바꿀 때는 다른 앱에서 참조하는 외래 키도 적용 시점의 모델로 대조한다. 두 DB는 열 이름을 제자리에서 바꾼다. SQLite는 열 이름에서 파생한 인덱스를 같은 트랜잭션에서 교체하고, PostgreSQL은 연결된 인덱스·제약·identity sequence의 이름을 바꾼다. 역적용은 같은 정의의 반대 방향을 사용한다. [Schema IR](../schema/ir/field_rename.go) · [SQLite](../db/sqlite/migration_rename.go) · [PostgreSQL](../db/postgres/migration_rename.go)

## 적용 당시 모델의 데이터 변환

프로젝트는 migration JSON의 `run_data`에 앱, 함수 이름, 양의 정수 버전, 정방향·역방향 동작과 접근할 모델을 선언한다. `migrations.NewDataRegistry`로 같은 키에 Go 함수를 등록하고 `project.Config.DataMigrations`에 전달한다. 각 방향은 함수 호출(`call`) 또는 명시적 무동작(`noop`)을 선택한다. 역함수를 제공할 수 없으면 `irreversible`로 기록한다. 선언한 호출에 함수가 빠지면 계획과 실행 모두 오류를 반환한다. [선언과 등록](../migrations/data.go) · [프로젝트 사용 예제](../examples/article/cmd/projectrunner/main_test.go)

함수는 선행 migration과 같은 파일에서 앞서 실행한 연산으로 복원한 모델을 받는다. `models.Model(ctx, app, name)`으로 선언한 모델과 그 모델이 참조하는 관계 대상에 접근한다. `Get`은 키 하나를, `Page`는 마지막 키 다음의 행을 키 순서로 읽는다. `Update`는 키 하나의 지정 필드만 갱신하고 영향받은 행 수를 반환한다. 필드는 당시 모델의 논리 이름을 사용한다. 행·스키마·적용 기록은 같은 DB 연결과 트랜잭션에서 커밋된다. 함수가 반환되면 행 접근 권한은 끝난다. 함수에서 수행하는 외부 서비스 호출은 DB 롤백 범위를 벗어난다. [모델 복원](../migrations/data_scope.go) · [행 접근](../orm/record_set.go)

함수의 의미를 바꿀 때는 새 버전과 새 migration을 선언하고 이전 버전의 함수를 보존한다. 저장한 해시는 선언된 버전·동작·모델과 선행 정의를 식별한다. Go 함수 본문의 버전 관리는 프로젝트가 맡는다. 역계획의 `irreversible_operation`은 해당 migration 안에서 역순으로 처음 만나는 비가역 연산의 0부터 시작하는 인덱스다. 실행은 그 migration을 시작하기 전에 종료하고, 앞에서 커밋한 역적용은 유지한다. SQL 미리보기는 Go 콜백 위치에 주석을 출력한다. [이력 해시](../migrations/definition/digest.go) · [실행기](../migrations/lifecycle.go)

## SQLite 경계

Backend가 생성하는 모든 physical connection은 외래키 검사를 ON으로 설정하고 readback 1을 확인한 뒤 pool에 게시한다.
파일 reopen과 pool 증가/교체에도 적용한다. Driver-level OFF 옵션은 이 무결성 조건을 낮추지 않는다. Migration remake의
제한된 FK suspension은 별도의 admission/terminal 복원·폐기 경로가 계속 소유한다.

경로 최대 길이는 공통 AST의 64 hop이다. SQLite는 [물리 JOIN 제한](https://www.sqlite.org/limits.html#max_join)에 따라
root를 포함해 64 table까지만 허용한다. Outer SELECT와 각 collection EXISTS의 JOIN 수를 compiler가 각각 계산하여 초과를 빈 조회의 생략 전에 거부한다.

FK enforcement는 connection별 설정이다. GoDj가 사용하는 raw relation/migration path는 필요한 FK 상태와 physical schema를
확인한다. FK-off 또는 out-of-band writer를 포함한 모든 process가 자동 보호된다고 주장하지 않는다.

Migration remake는 허용된 schema에서 row/null/default/PK/sequence 의미를 보존해야 한다. Preflight가 확인하지 않은
index/trigger/물리 shape는 mutation 전에 거부한다. Closed historical self/cyclic graph와 검증한 inbound FK는 지원하며,
필요한 remake/self Delete의 FK suspension·복원·quarantine은 [ADR-0064](adr/0064-historical-relation-graphs-and-sqlite-remakes.md)를 따른다. Migration revision metadata는 cooperating writer 사이의
freshness를 검증하며 임의 schema drift나 cutover 이전 non-cooperating ABA를 복원하지 않는다.

Raw transaction의 rollback/discard를 확인하지 못하면 Backend는 connection 하나를 보관하고 새 I/O를 terminal quarantine으로
닫는다. 이미 admitted된 작업, Close 순서와 outcome unknown은 [CONCURRENCY](CONCURRENCY.md)를 따른다.
In-memory DB의 Close 이후 복구 가능성을 durable file과 동일하게 주장하지 않는다.

## PostgreSQL 경계

현재 conformance의 서비스 이미지는 workflow에 고정한 PostgreSQL 17.10 profile을 사용한다. DB URL과 schema는 caller가
명시적으로 제공한다. Tests는 scope별 schema를 사용하고 credential-bearing 설정을 로그나 oracle에 넣지 않는다.

Physical session의 필수 설정을 거부할 때에는 backend `invalid_plan`과 위반한 설정의 이름·요구값을 보존한다.
진단은 프레임워크가 소유한 고정 요구만 표현하며 실제 서버 설정값·URL·credential-bearing driver Config는 보관하지 않는다.
임의 query 오류는 같은 redaction 예외로 취급하지 않는다. 이 후속 보완은 source `012191bf`의 고정 Hosted PostgreSQL 17.10에서
normal·race·CGO0의 필수 진단·native 접속 검사와 전체 CI 원본 증거까지 대조했다. 상세는 [TEST_EVIDENCE](status/TEST_EVIDENCE.md)를 따른다.

PostgreSQL source-bound actual은 해당 source·observer·환경에서 실제 실행한 증거다. SQLite local PASS나 옛 checked-in actual을
현재 PostgreSQL 실행으로 대체하지 않는다. 테스트 실행과 증거 생성·소비 경계는 [TESTING](TESTING.md)를 따른다.

## 다른 환경

MySQL/MariaDB/Oracle와 GIS는 장기 범위이며 현재 backend 지원이 아니다. Windows용 CLI·파일 publication·signal/PTY 동작도
Linux/macOS 결과만으로 검증됐다고 표현하지 않는다. OS/architecture/mode별 지원 주장은 실제 Hosted 결과에만 연결한다.
새 backend나 환경을 추가할 때는 전부를 한 번에 구현하지 않고 같은 external flow와 실패 의미를 수직으로 검증한다.
