# 현재 상태

[M1의 데이터 마이그레이션](../../work/0139-authored-migrations.md#수용-결과), [A2의 선택적 응답 필드](TEST_EVIDENCE.md#a2-선택적-응답의-main-통합)와 Helpdesk 브라우저 SDK를 main에 통합했다. SDK는 `57d75ad2`의 Chromium에서 tarball 설치, 레이블 읽기·쓰기, SQLite 행과 감사 기록을 확인했다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-브라우저-typescript-sdk의-main-통합)

현재는 Article과 Helpdesk의 모델 viewset·라우터를 제출한다. 같은 모델 등록에서 CRUD와 업무 연산을 연결하고 권한·객체 범위·필터·페이지·HTTP 메서드를 검증한다. [개발자 경로](../DEVELOPER_EXPERIENCE.md#모델의-api-경로-등록) · [두 DB와 클라이언트의 로컬 근거](TEST_EVIDENCE.md#a2의-모델-api-경로-등록)

## 재개 지점

이번 PR과 병합 커밋에서 실제 라우터·쿼리·두 DB·Django·SDK 원본을 대조한다. 뒤이어 Article의 계정별 생성 요청 제한과 경로 버전을 통합한다. [A2 수용 범위](../../work/0140-api-clients-and-routing.md#a2-수용-범위)
