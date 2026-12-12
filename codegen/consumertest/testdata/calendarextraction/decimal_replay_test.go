package consumer

import (
	"encoding/json"
	"math/big"
	"testing"
)

// PostgreSQL EXTRACT returns a Decimal, including trailing fractional zeros
// on whole seconds. Never round it or compare the converted integer via float64.
func calendarDecimalInteger(raw json.RawMessage) (json.RawMessage, bool) {
	var text string
	if json.Unmarshal(raw, &text) != nil || !json.Valid([]byte(text)) {
		return nil, false
	}
	value, ok := new(big.Rat).SetString(text)
	if !ok || !value.IsInt() || !value.Num().IsInt64() {
		return nil, false
	}
	return json.RawMessage(value.Num().String()), true
}

func TestCalendarDecimalReplay(t *testing.T) {
	for _, tc := range []struct{ native, want string }{
		{"59.000000", "59"}, {"0.000000", "0"}, {"-1", "-1"},
		{"58.000000", "58"}, {"9007199254740993", "9007199254740993"},
		{"-9223372036854775808", "-9223372036854775808"},
	} {
		raw, err := json.Marshal(tc.native)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := calendarDecimalInteger(raw); !ok || string(got) != tc.want {
			t.Errorf("native %s: got %s (integer=%v), want %s", raw, got, ok, tc.want)
		}
	}
	for _, raw := range []string{`"59.000001"`, `"9223372036854775808"`, `"Infinity"`, `"59/1"`, `59`, `null`} {
		if got, ok := calendarDecimalInteger(json.RawMessage(raw)); ok {
			t.Errorf("invalid native Decimal %s was accepted as %s", raw, got)
		}
	}
}
