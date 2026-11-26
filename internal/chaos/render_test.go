package chaos

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderBodyReplacesCodePlaceholder(t *testing.T) {
	body := []byte(`{"coupon_code": "{{code}}", "order_id": "CHAOSORDER-{{code}}"}`)

	rendered := RenderBody(body, Selection{Code: "1234567"})

	if got, want := string(rendered), `{"coupon_code": "1234567", "order_id": "CHAOSORDER-1234567"}`; got != want {
		t.Fatalf("rendered body = %s, want %s", got, want)
	}
}

func TestRenderBodyReturnsOriginalWhenNoPlaceholder(t *testing.T) {
	body := []byte(`{"code": 10000}`)

	rendered := RenderBody(body, Selection{Code: "1234567"})

	if got, want := string(rendered), string(body); got != want {
		t.Fatalf("rendered body = %s, want %s", got, want)
	}
}

func TestRenderBodyKeepsJSONValidWhenCodeNeedsEscaping(t *testing.T) {
	code := "A\"B\\C\nD"
	body := []byte(`{"coupon_code": "{{code}}"}`)

	rendered := RenderBody(body, Selection{Code: code})

	var payload map[string]string
	if err := json.Unmarshal(rendered, &payload); err != nil {
		t.Fatalf("rendered body is not valid JSON: %v (body=%s)", err, rendered)
	}
	if got := payload["coupon_code"]; got != code {
		t.Fatalf("coupon_code = %q, want %q", got, code)
	}
}

func TestRenderBodyKeepsAmpersandUnescapedForLongCodes(t *testing.T) {
	body := []byte(`{"coupon_code": "{{code}}"}`)

	rendered := RenderBody(body, Selection{Code: "https://a.example/x?y=1&z=2"})

	if !strings.Contains(string(rendered), `&`) || strings.Contains(string(rendered), `\u0026`) {
		t.Fatalf("ampersand should stay literal: %s", rendered)
	}
}

func TestRenderBodyRendersEmptyCodeAsEmptyString(t *testing.T) {
	body := []byte(`{"coupon_code": "{{code}}"}`)

	rendered := RenderBody(body, Selection{Code: ""})

	if got, want := string(rendered), `{"coupon_code": ""}`; got != want {
		t.Fatalf("rendered body = %s, want %s", got, want)
	}
}

func TestRenderBodyReplacesEveryOccurrence(t *testing.T) {
	body := []byte(`{"a": "{{code}}", "b": "{{code}}", "c": "{{code}}"}`)

	rendered := RenderBody(body, Selection{Code: "777"})

	if got, want := string(rendered), `{"a": "777", "b": "777", "c": "777"}`; got != want {
		t.Fatalf("rendered body = %s, want %s", got, want)
	}
}
