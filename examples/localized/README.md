# 번역되는 도서관 창구

같은 `Open`을 동작과 상태로 나누고, 수량에 맞는 일반 도서와 예약 도서 문구를 표시한다. 화면은 GoDj 라우트와 typed templ로 만들고 번역 파일을 바이너리에 포함한다. 저장소 루트에서 실행한다.

```sh
go run ./cmd/godj makemessages --project examples/localized --domain library
go run ./cmd/godj makemessages --project examples/localized --domain library --locale pl
# locale/pl/LC_MESSAGES/library.po의 번역을 편집한 뒤 컴파일한다.
go run ./cmd/godj compilemessages --project examples/localized --domain library --locale pl
go tool templ generate
go run ./examples/localized -listen 127.0.0.1:8000
```

```sh
curl -s -H 'Accept-Language: pl' 'http://127.0.0.1:8000/?count=22'
curl -s -H 'Accept-Language: fr-CA' 'http://127.0.0.1:8000/?count=0&tz=America%2FNew_York'
```

폴란드어에서 22권은 `książki`, 5권은 `książek`이다. 프랑스어 캐나다의 제목은 `Comptoir de la bibliothèque`이고, 부모 프랑스어 파일에서 동작 `Ouvrir`, 상태 `Ouvert`, 0권의 단수형 `livre`를 가져온다. 스페인어의 도서관 제목과 도서 분류에는 영문 원문이 표시된다. [Go 표시 데이터](main.go) · [templ 화면](desk.templ) · [번역 작성법](../../i18n/README.md#프로젝트-번역-카탈로그)

반납 기한은 UTC `2026-12-12T04:30:05.123456Z`다. 위 프랑스어 캐나다 요청에서는 `11 décembre 2026, 23 h 30`과 뉴욕 오프셋 `-05:00`을 읽을 수 있다. 시간대를 `Asia/Seoul`로 바꾸면 `12 décembre 2026, 13 h 30`과 `+09:00`을 표시한다. 시간대를 생략하면 UTC, 알 수 없는 이름을 입력하면 HTTP 400을 반환한다. [Django 관측값](../../i18n/testdata/django61-display.json)

배포용으로는 `CGO_ENABLED=0 go build -mod=readonly -trimpath -o library ./examples/localized`를 실행한다. CI는 독립 모듈에 새 메시지를 추가해 번역하고, 원본 디렉터리를 지운 뒤 바이너리만 실행한다. [CLI·HTTP 검증](../../scripts/ci/project_messages.py) · [브라우저 관측](testdata/browser.js)

## 수량 입력과 오류 수정

다음 요청은 캐나다 프랑스어 수량 폼에 빈 값, 글자, 음수, 정상 수량을 제출한다. 서버 실행 중 저장소 루트의 다른 터미널에서 실행한다.

```sh
for count in '' book -1 22; do
  curl -sS -w '\nHTTP %{http_code}\n' -H 'Accept-Language: fr-CA' \
    "http://127.0.0.1:8000/?count=${count}&tz=Asia%2FSeoul"
done
```

빈 값은 부모 프랑스어의 `Indiquez le nombre de livres.`, 글자는 프로젝트의 캐나다 프랑스어 `Saisissez un nombre entier de livres.`와 HTTP 400을 반환한다. 정수 하한 오류에는 프레임워크 기본 번역을 사용한다. 입력칸에는 제출한 문자와 오류 설명의 ID가 남고, 22로 고치면 HTTP 200과 수량이 표시된다. [필드와 핸들러](main.go) · [네 언어의 Django 실측값](testdata/django61-validation.json)
