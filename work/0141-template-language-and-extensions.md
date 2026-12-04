# GoDj 화면과 표준 라이브러리 전환

시작점은 main [a39b71d9](https://github.com/progresshans/godj/commit/a39b71d94240ba49a884ecaff978d9a189d17422)다. 지시서와 같은 소스였고 열린 PR은 없었다. 프로젝트의 공식 HTML은 Go 타입을 사용하는 templ 컴포넌트로 작성한다. Django식 언어의 태그·필터·부모 블록 추가 개발을 종료한다. 기존 화면의 인가·CSRF·DB 쓰기·파일 수명은 이관할 때마다 실제 요청에서 대조한다. [이전 작업과 관찰 기록](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/work/0141-template-language-and-extensions.md)

| 현재 기능 | 새 구현 담당 | 검토자가 실행할 사용자 경로 | 상태 |
|---|---|---|---|
| 프로젝트 설정의 줄 단위 해석 | projectcheck와 go-toml/v2 | 생성 프로젝트에서 주석·키 순서를 바꾼 뒤 generate --check | 이 변경 |
| GoDj Handler와 서버 | web 라우트와 project/server | 보호 경로, 표준 미들웨어·flush·취소, SSR 실패, 정리 순서 | 예정 |
| 파일 이름으로 고르는 Admin·계정·예제 화면 | 고정 templ과 타입을 갖는 화면 컴포넌트 | 기본 화면과 제목 교체, 브라우저에서 오류·이스케이프·URL 확인, 생성물 재생성 | 예정 |
| 모델별 CRUD 연결 | Schema IR의 생성 정보와 typed persistence, Admin 등록 | 독립 앱의 DB CRUD와 Article의 권한 있는 액션·CSRF 거부 | 예정 |
| runserver 소스 교체 | GoDj 프로세스 관리와 templ 개발 생성물 | 외부 앱의 정적 문구 변경, Go 변경, 오류 복구와 종료 | 예정 |
| ImageField 내 포맷 해석 | 표준·전문 디코더와 uploads 정책 | Form·Admin 업로드, DB·저장소 원본 및 실패 확인 | 예정 |
| URL 매칭과 파일 응답 | web과 net/http의 실측 비교 | prefix 변경, 405·reverse, 같은 파일 핸들의 조건·범위 응답 | 예정 |

일반 FileField와 이미지 정책, 프로젝트 생성에 쓰는 Go text/template와 HTTP 화면 렌더링은 각각 독립된 경로다. ORM의 Decimal·Query AST 의미는 각 모델 계약을 따른다. 이전 Django 관측 원본은 해당 시점의 비교 근거로 보관한다.
