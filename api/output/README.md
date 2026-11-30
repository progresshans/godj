# Typed API 출력

`api/output`은 공개할 필드와 Go getter를 한 번 선언해 JSON 출력 검증과 OpenAPI schema에 함께 사용한다.
객체를 reflection으로 열지 않으며 getter의 DTO·반환 타입이 맞지 않으면 compile 단계에서 실패한다.
아래 선언은 초기화 때 준비하고 요청 사이에 공유한다.

```go
type Summary struct {
    Priority *int64
    Open     int64
}

shape := output.Named("Summary", output.Object(
    output.Field("priority", output.Nullable(output.Int64()),
        func(value Summary) *int64 { return value.Priority }),
    output.Field("open", output.Int64Range(0, math.MaxInt64),
        func(value Summary) int64 { return value.Open }),
))
response, err := output.New(output.Array(shape, 0, 20), serializers.Limits{})
if err != nil {
    return err
}
components, err := output.Components(response.Declaration())
if err != nil {
    return err
}
```

`response.Schema()`를 해당 `openapi.Response.Schema`에, `components`를 `openapi.Config.Schemas`에 넣는다.
인가·조회가 끝난 handler는 `response.JSON(request.Context(), http.StatusOK, rows)`를 반환한다.
완전한 조합은 [Helpdesk 출력 선언](../../examples/helpdesk/api_output.go)과
[operation 구성](../../examples/helpdesk/api.go)에 있다. `Encode(ctx, value)`는 응답 대신 완성된 JSON bytes를 반환한다.

`Field`가 선언한 속성은 필수다. `OptionalField`는 조건이 참인 속성만 JSON에 넣는다. `Nullable`은 속성이 있을 때 nil을 `null`로 표현한다.
`Array`의 nil slice는 `[]`다. 정수는 exact int64이고 범위는 양 끝을 포함한다. 배열 길이 범위도 같은 방식으로
실제 출력과 schema에 적용한다. String·Boolean은 입력 trimming·default·choices를 적용하지 않는다.
명시적인 `StringChoices("day", "week", ...)`는 허용 문자열을 소유하고 같은 OpenAPI enum과 실제 출력에 적용한다.
빈 목록·중복·잘못된 UTF-8 선언은 초기화에서, 선언에 없는 출력은 응답 게시 전에 거부한다. 선택값으로 명시한 빈 문자열은 허용한다.

예를 들어 요청이 상세 설명을 포함할 때만 `note`를 공개하는 DTO는 아래처럼 선언한다.

```go
type Detail struct {
    IncludeNote bool
    Note        *string
}

note := output.OptionalField("note", output.Nullable(output.String()),
    func(v Detail) bool { return v.IncludeNote },
    func(v Detail) *string { return v.Note },
)
shape := output.Object(note)
```

`IncludeNote`가 거짓이면 결과는 `{}`다. 참이면 nil은 `{"note":null}`, 빈 문자열은 `{"note":""}`로 출력한다. OpenAPI의 `properties`에는 같은 nullable 문자열이 들어가며 `required`에는 포함되지 않는다. 조건과 getter는 순수 함수다. 인코더는 객체마다 조건을 한 번씩 평가한 뒤 포함할 속성의 getter를 선언 순서로 호출한다. 생략한 속성은 JSON member·값·깊이 예산을 쓰지 않는다. 조건 검사 자체는 객체당 최대 16,384개 후보, 한 문서에서 최대 65,536개 후보로 제한한다. [실제 조건부 페이지 번호](../../examples/helpdesk/label_usage_output.go)

`Float()`는 finite binary64 JSON 숫자이며 ORM의 NaN/Infinity를 이 출력 경계에서 거부한다.
`Decimal()`은 원본 field precision과 독립된 전역 Decimal의 canonical 문자열을 출력한다. OpenAPI는
표기·길이와 significant digits/adjusted exponent의 명시적 정책을 기술하며 실제 값 범위는 같은 typed 출력에서 검사한다.
`Duration()`은 전체 모델 day 범위의 normalized 문자열이다. `DateTime()`은 UTC의 여섯 자리 microsecond 문자열이며
모델 serializer와 같은 연도 1..9999·sub-microsecond truncate 정책과 OpenAPI schema를 사용한다. Go zero time은 연도 1의
정상 instant이고 NULL이 아니다. 이 shape들은 모두 `Nullable`과 결합할 수 있고,
잘못된 값이 포함되면 prepared 응답 전체를 실패시켜 일부 필드만 게시하지 않는다.
`TimeZone()`은 `timezone.Zone`의 정확한 이름/alias를 출력한다. Zero Zone은 UTC나 null로 대체하지 않으며
응답 게시 전에 실패한다. 전체 pinned name enum과 IANA version/hash는 입력과 같은 OpenAPI 선언을 사용한다.
추가 primitive가 필요한 모델은 `output.Model(encoder)`로 기존 `serializers.ModelEncoder`를 연결한다.
이 연결은 encoder가 소유한 동일한 Spec에서 schema를 얻으므로 별도 Spec이나 임의 schema를 붙일 수 없다.
모델 필드 허용 목록·NULL·길이·Decimal/JSON 등 기존 codec·명시적 computed field의 의미를 보존한다.

`Named`가 반환한 Shape를 재사용하면 같은 component identity를 공유한다. 별도로 만든 두 Named 선언이 같은 이름을
사용하면 구조가 같아도 실패한다. 여러 응답의 component는 `output.Components(a.Declaration(), b.Declaration())`로
모아 중복된 공유 선언을 한 번만 넣는다. 기존 수동 schema와의 충돌은 최종 `openapi.New`가 확인한다.
Zero shape·property·output, nil getter, 중복/잘못된 이름, 잘못된 한도와 schema graph는 초기화 오류다.

JSON의 전체 bytes·깊이·값 개수와 개별 객체/배열/문자열/숫자 한도는 `serializers.Limits`를 따른다.
Zero 필드는 기본값을 쓰고 hard cap을 넘는 설정은 실패한다. Projection은 컨테이너의 길이와 남은 예산을 확인한 뒤
필드를 순서대로 읽으며, 모델과 중첩 JSON까지 같은 예산을 사용한다. Context가 없거나 취소됐거나 값/출력이 잘못됐으면
부분 bytes와 부분 HTTP 응답을 반환하지 않는다. 오류의 cause에는 선언 위치와 원인을 보존하지만 응답에는 그대로 노출하지 않는다.

선언 slice와 출력 bytes의 소유권은 분리한다. Getter는 순수하고 동시 호출에 안전해야 하며, 요청의 DTO·포인터·slice는
출력이 끝날 때까지 변경하지 않는다. Getter에서 I/O나 lazy relation 조회를 하지 않는다. 조회와 transaction은 handler가
소유하며 쓰기 작업의 출력 검증을 commit 뒤로 미루면 안 된다. `serializers.Projection`은 이 실행을 위한 요청별 lazy view이며
응답 cache나 immutable model snapshot으로 사용하지 않는다.

Typed endpoint에서는 `Prepare(ctx, status, value)`로 같은 검증·encode를 마친 `Prepared[T]`를 반환한다.
이는 DTO 대신 완성된 응답을 보관하므로 transaction 안에서 준비하고 commit 뒤에 반환할 수 있다.
`Response(prepared)`는 그 Output 또는 복사본의 결과만 받아 getter를 다시 실행하지 않는다. 독립적으로 준비한
같은 schema/타입/한도라도 다른 Output의 응답은 거부한다. Zero 또는 실패한 준비 결과도 사용할 수 없다.
`Prepared.WithHeaders`는 body를 유지하며 완전한 header 집합을 교체·복사한다.
[Endpoint](../endpoint/README.md)가 성공 상태와 출력 표현을 실제 문서 선언에 연결한다.

`output.NoContent()`는 `Output[struct{}]`로 본문 없는 204를 선언한다.
`empty.Prepare(ctx, http.StatusNoContent, struct{}{})`로 준비하고 같은 Output의 `Response` 또는 typed endpoint에서 반환한다.
JSON shape/schema와 기본 Content-Type을 만들지 않으며 `Components`에 추가할 정의도 없다. `Schema`는 유효한 JSON
schema가 아닌 zero 값이다. `Encode`/`JSON`으로 사용하거나 204 외 상태로 준비하면 명시적인 오류다.
소유권·zero 거부·context 확인은 JSON 출력과 같다. `WithHeaders`는 ETag 같은 resource metadata를 복사하며,
204의 framing에 맞지 않는 Content-Length·Transfer-Encoding·Trailer는 대소문자와 관계없이 거부한다.
고정 응답은 쓰기 전에 준비할 수 있다. 성공한 삭제/commit을 확인한 뒤에만 반환하고 오류에는 준비 결과를 버린다.
실제 사용은 [Article 삭제](../../examples/article/apiapp/typed_delete.go)와 [Label 삭제](../../examples/helpdesk/label_delete_endpoint.go)에 있다.

출력에는 비순환 shape와 그 shape가 소유한 encoder를 사용한다. 입력의 생략·null·값 바인딩은 [typed 입력](../input/README.md)에서 다룬다.
기존의 명시적 `api.JSON`, `serializers.Value`와 수동 OpenAPI 선언도 사용할 수 있다.
