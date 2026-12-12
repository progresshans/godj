# GoDj의 서버 화면과 표준 Go 통합

시작한 main은 `a39b71d94240ba49a884ecaff978d9a189d17422`이고 당시 열린 PR은 0개였다. 미배포 단계의 화면 계약을 typed templ로 교체했다. 프로젝트 파일을 만드는 Go text/template와 이전 Django 관측 원본은 각각의 용도로 사용한다. [이전 언어 계획](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/work/0141-template-language-and-extensions.md)

| 검토 단위 | 구현 및 검증하는 경로 |
|---|---|
| [#44](https://github.com/progresshans/godj/pull/44) | go-toml/v2가 문법을 읽고 projectcheck가 버전·키·상대 패키지 경로·역할을 검사한다. 생성 프로젝트에서 주석·키 순서·개행을 바꾸고 실제 CLI를 실행한다. |
| [#45](https://github.com/progresshans/godj/pull/45), [#48](https://github.com/progresshans/godj/pull/48) | 표준 핸들러에 변환한 경로 값, 요청 context와 실제 writer를 전달한다. 공식 서버에서 미들웨어·권한·첫 flush·취소·종료·SSR 실패를 관찰한다. ServeMux와 ServeContent의 HEAD·Allow·redirect·range 차이는 [비교 테스트](../web/standard_http_test.go)로 재현한다. |
| [#46](https://github.com/progresshans/godj/pull/46), [#50](https://github.com/progresshans/godj/pull/50), [#53](https://github.com/progresshans/godj/pull/53) | 계정 인증·복구, Admin 홈·모델 CRUD·이력·파일·인라인과 관계 선택은 compiled templ을 사용한다. 제목과 입력 컨트롤을 Go 함수로 교체한다. Chromium, 독립 생성 모듈, SQLite에서 인가·CSRF·오류·URL·DB 결과를 검사한다. |
| [#49](https://github.com/progresshans/godj/pull/49) | 일반 스칼라 모델은 프로젝트의 DB와 권한 체계에 연결한 후 descriptor와 공개 필드 목록을 한 번 등록한다. 관계·파일·객체 범위·도메인 감사가 필요한 모델은 명시적인 모델 등록을 사용한다. [독립 Note 앱](../codegen/consumertest/testdata/modelresource/admin_test.go) · [Article 액션](../examples/article/adminapp/registration.go) |
| [#51](https://github.com/progresshans/godj/pull/51), [#52](https://github.com/progresshans/godj/pull/52) | Article, Helpdesk 예제와 새 프로젝트의 환영 화면은 자체 컴포넌트를 소유한다. runserver는 선택된 패키지의 .templ을 감시한다. 단일 파일에서 정적 문구만 바뀌면 기존 PID가 새 문구를 제공하고, Go 구조 변경은 정상 후보를 빌드한 후 게시한다. 새로 가져온 중첩 패키지를 Go 의존 그래프에서 찾아 반영하고, 실패 시 현재 화면과 세션을 보존한다. |
| [#47](https://github.com/progresshans/godj/pull/47) | ImageField는 JPEG·정적 PNG를 검증하고 원본을 보관한다. 판별기·전체 디코딩·한도·Form→Admin→스토리지 실행과 제외 형식의 쓰기 거부는 [지원표](../uploads/README.md)에 기록했다. |
| [#54](https://github.com/progresshans/godj/pull/54) | DTL 파서·값 타입·동적 파일 교체를 제거했다. Django 레퍼런스 311개의 원본을 보존하고 기존 혼합 suite의 실제 Go 폼 5개를 비교한다. 구문·동적 callable 등 7개는 과거 관측이다. 네이티브 파일 교체의 현재 책임은 runserver의 원자적 문구 게시와 열린 핸들 보존 검사다. |

TOML의 선언 runner는 독립 패키지이며 웹 서버와 관리 명령은 하나의 런타임 패키지를 공유할 수 있다. 새 프로젝트 준비 시 공식 렌더러의 런타임을 함께 해석한 다음 생성 후보를 읽기 전용으로 검사한다. Intel 설치 검사는 생성 앱의 welcome.templ에 Go 표현식을 넣어 새 후보를 실제 HTTP로 확인한다. [설치형 소비자](../conformance/runserverproduct/compatibility_darwin_amd64_test.go)

통합 PR #55에 #69가 포함된 main `de112f27a`를 반영했다. 두 변경을 함께 검증하고, 병합된 소스의 전체 결과를 확인한 뒤 지역화 PR #65로 이어간다. Linux의 두 아키텍처와 normal·race·CGO=0, Apple Silicon 네이티브, Intel 설치·CGO=0 호환, Darwin 교차 컴파일과 PostgreSQL·S3 증거는 각 실행의 담당 job이 게시한다. 실제 실행한 로컬 예제와 소스 식별자는 [검증 이력](../docs/status/TEST_EVIDENCE.md#typed-화면과-표준-go-통합)에 기록했다.
