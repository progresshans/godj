# 현재 상태

[M1의 데이터 마이그레이션](../../work/0139-authored-migrations.md#수용-결과)은 main `1f3445f2`에서 수용 조건을 충족했다. [통합 검증](TEST_EVIDENCE.md#m1의-main-통합-검증)

현재 [A2](../../work/0140-api-clients-and-routing.md)는 Helpdesk의 레이블 사용량 API에서 이전·다음 페이지가 있을 때만 응답 필드를 보낸다. Go 출력 선언, OpenAPI와 생성된 Go 클라이언트에서 필드의 생략과 명시적 null을 구분한다. [사용 예](../../api/output/README.md) · [로컬 실행](TEST_EVIDENCE.md#a2의-선택적-응답-필드)

## 재개 지점

선택적 필드를 통합할 때 두 DB의 실제 조회, 세 모드의 외부 Go 클라이언트와 브라우저의 페이지 이동을 원격 CI에서 확인한다. 다음 PR은 게시된 OpenAPI로 만든 TypeScript 패키지를 독립 브라우저 앱에서 설치해 읽기·쓰기를 검증한다. [A2 수용 범위](../../work/0140-api-clients-and-routing.md#a2-수용-범위)
