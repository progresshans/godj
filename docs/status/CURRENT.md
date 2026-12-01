# 현재 상태

main `1ad13760`에서 Article 생성 요청 제한 작업의 전체 검증을 마쳤다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-article-생성-요청-제한의-main-통합)

이 PR에서 다루는 작업은 Article API 경로 버전이다. 기존 경로와 v1·v2의 경로 선택, 페이지 응답, 생성 결과의 위치와 OpenAPI 문서를 같은 등록에서 구성한다. 두 서버 인스턴스와 외부 Go 소비자가 버전 사이에서 동일한 데이터와 계정별 요청 제한을 관찰하는지 검증한다. [개발자 경로](../DEVELOPER_EXPERIENCE.md#article-api의-경로-버전-선택) · [로컬 검증](TEST_EVIDENCE.md#a2의-article-경로-버전)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. 버전별 문서 화면, 브라우저 SDK와 설치한 생성기의 검증이 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
