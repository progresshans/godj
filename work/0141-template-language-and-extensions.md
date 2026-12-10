# 공식 화면의 typed 컴포넌트 전환

계정, Admin과 예제 화면은 Go에서 준비한 표시 데이터를 templ 컴포넌트에 전달한다. 제목과 개별 입력 컨트롤을 교체하는 경로, 관계 선택·인라인 폼셋·파일 수명·CSRF를 실제 앱에서 검사한다. [위젯 API](../admin/widgets.md) · [개발 서버와 배포](../docs/DEVELOPER_EXPERIENCE.md#templ-화면-개발과-배포)

DTL 런타임과 전용 값 타입은 종료했다. 검토자는 기존 혼합 관측 중 FRM-001~005가 실제 Go 폼을 계속 실행하는지, WEB-021~027이 역사적 Django 관측으로만 집계되는지 확인한다. Darwin의 프로젝트 파일 교체 검사는 runserver가 게시한 새 문구와 이미 열린 파일 핸들의 수명을 대조한다. [제품 범위](../conformance/runners/godj/product_scope.go) · [네이티브 파일 교체](../internal/projectcheck/runserver_templ_unix_test.go)

기존 태그·필터·상속의 요구와 당시 검증 자료는 전환 직전 main의 작업 문서에 보존했다. [이전 작업 원본](https://github.com/progresshans/godj/blob/a39b71d94240ba49a884ecaff978d9a189d17422/work/0141-template-language-and-extensions.md)
