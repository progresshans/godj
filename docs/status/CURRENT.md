# 현재 상태

모델 라우터를 main `3afc06c5`에서 전체 검증했다. [PR과 main의 원본](TEST_EVIDENCE.md#a2-모델-라우터의-main-통합)

현재는 Article 계정별 생성 요청 제한를 제출한다. Article의 단건·일괄 생성은 같은 계정의 시간 창을 공유한다. 인증·권한·CSRF 확인 뒤 할당량을 집행하고 초과 응답에 429와 Retry-After를 제공한다. 고정 DRF의 관측, 두 네이티브 DB의 동시 요청, 세션과 Bearer를 바꾸는 실제 외부 Go 소비자를 대조한다. [개발자 경로](../DEVELOPER_EXPERIENCE.md#단건-생성과-일괄-생성의-계정별-요청-한도) · [로컬 검증](TEST_EVIDENCE.md#a2의-article-생성-요청-제한)

## 재개 지점

이 PR과 병합 커밋에서 해당 환경의 실제 원본을 대조한다. Article 경로 버전, 두 앱의 문서 화면과 클라이언트 배포 검증이 뒤를 잇는다. [A2 범위](../../work/0140-api-clients-and-routing.md)
