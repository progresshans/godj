# GoDj

GoDj는 Django의 모델 중심 개발 경험을 Go의 정적 타입·코드 생성·명시적 I/O에 맞게 구현하는 풀스택 웹 프레임워크다.
Schema에서 ORM·Migration·Form·Admin·API를 연결한다. 현재는 개발 중이며 내부 API와 생성 형식은 변경될 수 있다.
구현 범위와 제한은 [구현 현황](docs/status/IMPLEMENTATION_MATRIX.md#기능)에 있다.

[Article 실행](#article-실행) → [브라우저에서 글 작성과 조회](#sdk-없이-글-쓰고-읽기) → [새 프로젝트 만들기](docs/DEVELOPER_EXPERIENCE.md#새-프로젝트) → [모델 선언과 조회](docs/DEVELOPER_EXPERIENCE.md#모델에서-query까지)

## Article 실행

Go 버전은 [go.mod](go.mod)를 따른다. 현재 CLI는 Linux/macOS용이다. 저장소 root에서 다음을 실행한다.
임시 디렉터리에 실행 파일과 새 SQLite DB를 만들기 때문에 기존 프로젝트 DB를 수정하지 않는다.

```sh
godj_demo_dir="$(mktemp -d)"
go build -trimpath -o "$godj_demo_dir/godj" ./cmd/godj
export GODJ_ARTICLE_SQLITE_DATABASE="$godj_demo_dir/article.sqlite3"
"$godj_demo_dir/godj" migrate --project examples/article/godj.toml
"$godj_demo_dir/godj" createsuperuser --project examples/article/godj.toml
"$godj_demo_dir/godj" runserver --project examples/article/godj.toml
```

`createsuperuser`는 선택 계정의 실제 필드 선언으로 username·email·password를 묻고, 명시적으로 설치한 빈 계정 domain에 첫 active/staff/superuser를 만든다.
비밀번호를 명령 인자에 넣지 않는다. User·Group·Permission 관리 화면과 JSON API를 제공하며, 일반 계정은
[계정 로그인](http://127.0.0.1:8000/account/login/)과 [본인 비밀번호 변경](http://127.0.0.1:8000/account/password/)을 사용한다.
일반 계정의 접근에는 staff나 모델 관리 권한이 필요하지 않다. [계정 API와 구성](identity/account/README.md)을 참고한다.
[Article](http://127.0.0.1:8000/)과 [Admin](http://127.0.0.1:8000/admin/)을 열고, 종료는 Ctrl-C를 사용한다.
같은 DB로 다시 실행할 때는 `runserver`만 실행한다. Startup은 저장된 User와 현재 권한을 읽으며 계정을 자동 생성하거나 이전하지 않는다.
결과 JSON은 operation ID·생성 상태·오류 코드·정리 실패를 구분한다. 결과 유실이나 정리 실패 뒤 같은 입력을 자동 재시도하지 않는다.
기존 `godj_system` 계정이 있는 DB는 명시적으로 이행해야 한다. 기동 시 첫 선택 계정 domain의 이행 기록과 역사 저장소의 퇴역 표시를 확인한다. [채운 DB의 계정 전환](docs/DEVELOPER_EXPERIENCE.md#기존-operator-이전)

Admin에 로그인한 브라우저에서 모델의 요청·응답과 인증 조건을 확인하고 일반 HTTP로 API를 호출할 수 있다. [Article OpenAPI](http://127.0.0.1:8000/api/v2/openapi.json) · [SDK 없이 글 쓰고 읽기](#sdk-없이-글-쓰고-읽기) · [생성 클라이언트 사용법](docs/DEVELOPER_EXPERIENCE.md#openapi와-client)

SQLite 선택과 PostgreSQL 환경변수를 동시에 설정하지 않는다. PostgreSQL 사용법과 명령별 흐름은
[개발 흐름](docs/DEVELOPER_EXPERIENCE.md)에 있다. 예제는 loopback 개발 서버이며 배포 설정을 대신하지 않는다.

### SDK 없이 글 쓰고 읽기

위에서 만든 계정으로 Article의 `/admin/`에 로그인하고 같은 탭의 개발자 콘솔에서 실행한다. Article 조회·추가 권한이 필요하며 실행할 때마다 SQLite에 초안 한 건을 만든다.

```js
async function createArticle(title) {
  const articles = "/api/v2/articles/";
  const head = await fetch(articles, { method: "HEAD" });
  if (!head.ok) throw new Error(`Article 조회 실패 (${head.status})`);
  const csrf = head.headers.get("X-GoDj-CSRFToken");
  if (!csrf) throw new Error("현재 세션의 CSRF 토큰이 없습니다.");

  const created = await fetch(articles, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-GoDj-CSRFToken": csrf },
    body: JSON.stringify({ title }),
  });
  if (created.status !== 201) throw new Error(`Article 작성 실패 (${created.status})`);
  const location = created.headers.get("Location");
  if (!location) throw new Error("생성된 글의 URL이 없습니다.");

  const detail = await fetch(location, { mode: "same-origin" });
  if (!detail.ok) throw new Error(`작성한 글 조회 실패 (${detail.status})`);
  return detail.text();
}

console.log(await createArticle("HTTP로 만든 초안"));
```

브라우저가 같은 사이트의 세션 쿠키를 보낸다. `HEAD` 응답에서 받은 CSRF 토큰을 쓰기 요청에 전달하고, `201 Created`의 `Location`으로 저장된 글을 읽는다. 콘솔에 표시되는 JSON 원문에는 제목과 `"published":false`가 들어 있다.

HTTP 403이 나오면 로그인 상태와 조회·추가 권한을 먼저 확인한다. `csrf_rejected` 응답은 같은 세션의 `HEAD`에서 받은 토큰을 보냈는지 확인한다. 작성 응답을 받지 못했다면 요청을 다시 보내기 전에 [Admin](http://127.0.0.1:8000/admin/)에서 글이 이미 저장됐는지 확인한다.

## 코드 탐색

- [Schema 선언](examples/article/modeldef/schema.go)과 [프로젝트 설정](examples/article/cmd/projectrunner/main.go)
- [생성 model](examples/article/models/), [관계 binding](examples/article/project/), [선택 계정 정책](examples/article/internal/accounts/policy.go)
- [Helpdesk 소비자](examples/helpdesk/app_test.go): 구조가 다른 관계 모델과 선택형 Admin·API·권한 변경
- [Article Web](examples/article/webapp/), [Admin](examples/article/adminapp/), [API](examples/article/apiapp/)
- [Typed API 출력](api/output/README.md): 같은 필드 선언에서 JSON 검증과 OpenAPI 연결
- [Typed query 입력](api/parameters/README.md): 변환·기본값·부재와 OpenAPI parameter 연결
- [Typed JSON 입력](api/input/README.md): 같은 모델 Serializer에서 모델 입력 또는 DTO·full/partial·null과 OpenAPI 연결
- [모델 CRUD 조립](crud/README.md): 명시적 쓰기 목록·현재 scope·Form/API 입력·선택 열 저장과 확정 transaction 결과
- [Typed endpoint](api/endpoint/README.md): 경로·query/body의 명시적 순서, 준비 응답·권한·상태에서 HTTP handler와 OpenAPI 구성
- [아키텍처](docs/ARCHITECTURE.md), [동시성과 실패](docs/CONCURRENCY.md), [테스트 실행](docs/TESTING.md)

이미지 업로드는 [공통 ImageField](uploads/README.md#이미지-내용-검증)의 context 기반 내용 검증과 자원 한도를 사용한다.
모델 [ImageField](forms/model/README.md#모델-이미지와-크기-필드)는 검증한 크기를 typed 저장에 반영한다. 저장된 이미지의 명시적 재검사·추가 codec/provider는 다음 범위다.

Django는 고정된 버전의 외부 동작을 비교하는 기준이다. Python source나 서드파티 Python app의 실행 호환은 목표가 아니다.
[호환성](docs/COMPATIBILITY.md)과 [라이선스·출처](docs/LICENSING.md)를 참고한다.

## 개발 재개

[AGENTS.md](AGENTS.md)와 [CURRENT](docs/status/CURRENT.md)가 활성 작업과 다음 행동을 안내한다.
과거 작업 전체를 먼저 읽을 필요는 없다. 현재 작업의 검증 결과는 [TEST_EVIDENCE](docs/status/TEST_EVIDENCE.md)에만 기록한다.
