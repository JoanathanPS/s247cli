package site24x7

import "testing"

func TestRedactNestedAndCopy(t *testing.T) {
	in := map[string]any{
		"name": "x", "password": "p",
		"application_info":    map[string]any{"rum_info": map[string]any{"rumAppKey": "k", "rumAppId": "1"}},
		"apps":                []any{map[string]any{"license_key": "l", "application_key": "a", "id": "2"}},
		"domain_verification": map[string]any{"key": "v", "status": true},
		"other":               map[string]any{"key": "keep"},
	}
	out := Redact(in)
	rum := out["application_info"].(map[string]any)["rum_info"].(map[string]any)
	app := out["apps"].([]any)[0].(map[string]any)
	dv := out["domain_verification"].(map[string]any)
	if out["password"] != "REDACTED" || rum["rumAppKey"] != "REDACTED" || rum["rumAppId"] != "1" ||
		app["license_key"] != "REDACTED" || app["application_key"] != "REDACTED" || app["id"] != "2" ||
		dv["key"] != "REDACTED" || dv["status"] != true || out["other"].(map[string]any)["key"] != "keep" || out["name"] != "x" {
		t.Errorf("redacted %v", out)
	}
	if in["password"] != "p" || in["apps"].([]any)[0].(map[string]any)["license_key"] != "l" {
		t.Error("Redact changed its input")
	}
}
