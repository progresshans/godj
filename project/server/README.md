# 프로젝트 서버의 수명

`server.Run(ctx, Config)`는 한 번의 앱 준비·listener 생성·준비 상태 출력·HTTP 실행·정리를 소유한다.
프로젝트가 환경 설정과 앱 구성을 만들고, `Start`가 `Runtime{Application, Stop}`을 반환한다.
`Listen`은 context를 받아 `net.Listener`를 연다. 설정·migration·초기 사용자·background worker를 암묵적으로 만들지 않는다.
실제 조립은 [Article 진입점](../../examples/article/cmd/site/main.go)과
[독립 generated 앱 소비자](../../codegen/consumertest/testdata/startup/server_test.go)를 따른다.

```go
err := server.Run(ctx, server.Config{
    Start: openApplication,
    Listen: func(ctx context.Context) (net.Listener, error) {
        var listen net.ListenConfig
        return listen.Listen(ctx, "tcp", "127.0.0.1:8000")
    },
    Ready: reportListener,
    HTTP: web.ServerOptions{ShutdownTimeout: 5 * time.Second},
    CleanupTimeout: 10 * time.Second,
})
```

`openApplication`은 프로젝트의 DB/앱 resource를 열고 application과 cleanup을 반환하는 함수다.
`apps.Start`를 사용했다면 `Runtime.Stop`에 해당 lifecycle의 `Shutdown`을 연결할 수 있다.
DB가 dependency 앱 소유라면 handler와 다른 앱의 정리가 끝난 뒤 그 앱이 DB를 닫는다.
`reportListener`는 `ListenerInfo{Network, Address}`를 받아 출력 등 명시적 I/O를 수행한다.
이 callback 동안에는 HTTP serving이 아직 시작하지 않았으므로 같은 서버의 HTTP 응답을 동기적으로 기다리지 않는다.

## 시작과 실패

- Config와 HTTP 옵션을 먼저 검사한다. `Start`가 끝난 뒤에만 `Listen`을 호출하므로 인증·공개 범위 등의 정책을 network 공개 전에 거부할 수 있다.
- `Start`는 반환 전까지 resource를 소유한다. Panic/Goexit 때도 그 함수의 defer가 새 resource를 정리해야 한다.
  `Runtime.Stop`과 error를 함께 반환하면 Run이 그 부분 획득의 정리도 맡는다.
- `Listen`이 listener와 error를 함께 반환하면 그 listener도 닫는다. nil/typed-nil listener는 시작 실패다.
  전달한 listener는 `net.Listener`의 Close/Accept 계약을 따르며, 소유권 이전 뒤 다른 owner가 닫지 않는다.
- `Start`, `Listen`, `Ready`, `Stop`은 callback 종료까지 기다린다. Panic 값은 버리고 Goexit도 명시적인 callback 오류로 보고한다.
- `Ready`의 성공은 bound address의 게시를 뜻한다. 외부 접근성이나 deployment 검증이 아니다. 이후 취소는 정상 종료이며 serving/cleanup 오류가 있으면 실패로 반환한다.

## 전역 개발 서버와 연결

`server.Serve(ctx, os.Args[1:], Config{Start: openApplication, Ready: reportListener})`는
`serve --listen ADDRESS`를 처리한다. `Listen`은 지정하지 않으며 주소는 literal loopback이어야 한다.
인자가 `serve`뿐이면 `127.0.0.1:8000`을 사용한다. Starter와 Article은 이 공개 진입점을 사용한다.

전역 `godj runserver`는 listener를 소유하고 각 후보에게 복제한 descriptor와 별도 제어 socket을 전달한다.
Serve는 상속된 두 resource와 주소를 앱 시작 전에 검사한다. `Start`·`Ready`가 성공하고 HTTP 서버가
accept를 준비한 다음에도 전역 도구의 활성화 전에는 요청을 받지 않는다. 이 모드의 `Ready`는 앱 준비 관측이며,
실제 요청 게시 확인은 별도 제어 채널이 맡는다. stdout·stderr는 제어 메시지로 해석하지 않는다.

교체할 때 기존 listener의 닫힘을 먼저 확인하고 새 후보의 요청 수신을 허용한다. 기존 앱은 이미 받은 요청을
처리한 뒤 Stop을 호출한다. 제어 채널 종료·잘못된 순서·operator 취소도 같은 HTTP drain과 resource 정리를 거친다.
전역 도구가 관리하는 process 종료·강제 회수는 [ADR-0042](../../docs/adr/0042-project-linked-runserver-and-article-development-loop.md)를 따른다.

## 취소와 종료

Startup의 application context는 caller의 값과 취소 cause를 전달한다. Context deadline 자체를 영구 앱 수명에 복사하지 않고
startup 동안 caller 취소를 연결한다. Ready 뒤에는 이 연결을 해제하고 caller 취소로 HTTP drain을 시작한다.
진행 중인 요청을 처리하는 동안 앱 worker나 DB resource를 먼저 멈추지 않는다.

HTTP drain 기한이 지나면 연결을 강제로 닫지만, `web.Server`가 handler와 stream Close의 반환을 기다린다.
그다음 application context를 취소하고 `Stop`을 한 번 호출한다. Stop에는 caller의 취소에서 분리한 cleanup context를 주며
값은 유지한다. `CleanupTimeout`의 기본값은 10초이고 HTTP의 graceful drain 기한과 별개다.
취소에 협력하지 않는 callback을 강제로 종료할 수는 없으며, 동작 중인 callback을 버리고 resource를 닫지 않는다.

Listener close는 net/http와 최종 owner 사이에서 한 번만 실행한다. Listener 정리가 실패해도 Stop을 시도한다.
시작/serving 오류와 cleanup 오류를 함께 보존하고, 이미 확정된 application 결과를 자동으로 재시도하지 않는다.
기본 오류·fmt·JSON은 callback 원문과 resource 내부를 출력하지 않는다. 상세 cause는 명시적인 `errors.Is/As`로 검사한다.

`Config.Logger`는 caller가 선택한 `*slog.Logger`다. Start·ready·HTTP drain·Stop·전체 Run의 닫힌 결과와 context의
취소 여부를 기록하며 주소·요청·credential·callback 원문은 넣지 않는다. `Logger.With`로 프로젝트/실행 ID를 붙인다.
로그는 별도 goroutine에 맡겨두지 않고 handler 반환을 기다린다. Sink 오류·panic·Goexit는 원래 결과를 바꾸지 않으며
nil은 아무 로그도 만들지 않는다. Handler의 추가 정보·concurrency·출력 resource의 수명은 caller가 소유한다.

## 표준 HTTP 핸들러와 화면

`web.Route{Method: "GET", Path: "/items/<int64:id>", Name: "site:item", Handler: web.HTTPHandler(h)}`는 일반 `http.Handler` 또는 `http.HandlerFunc`를 등록한다. 표준 핸들러는 `r.PathValue("id")`로 검증된 경로 값을 읽는다. 먼저 GoDj 미들웨어와 해당 라우트를 감싼 접근 정책이 실행된다. 미들웨어는 위임 응답의 헤더를 설정하거나 응답을 교체할 수 있다. 실제 상태와 본문, flush는 허용된 표준 핸들러가 담당한다. 표준 미들웨어로 앱 전체를 감싸려면 `server.Runtime{Application: middleware(app)}`으로 전달한다.

표준 핸들러는 본문을 끝까지 읽은 뒤 요청의 `Trailer`에서 최종 값을 읽을 수 있다. 핸들러에서 처음 파싱한 multipart 임시 파일은 반환 또는 panic 시 정리한다. 외부 미들웨어에서 먼저 파싱한 폼은 해당 호출자가 관리한다.

GoDj 화면은 `request.RenderHTML(http.StatusOK, component.Render)`를 사용한다. 요청 context와 출력 한도를 적용하고 렌더 오류가 발생하면 부분 HTML을 폐기한다. 직접 쓰는 표준 핸들러는 연결의 실제 writer를 받으며, 전송 도중 panic이 발생하면 net/http가 연결을 중단한다. 공식 서버는 해당 호출이 반환한 뒤 앱 자원을 정리한다. [실제 리스너에서 두 경로 확인](http_composition_test.go)
