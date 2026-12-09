package site24x7

// secretKeys are the field names Redact blanks at any depth. "key" is only
// blanked inside domain_verification (a status page's DNS verification key).
var secretKeys = map[string]bool{
	"password": true, "client_secret": true, "access_token": true, "refresh_token": true,
	"webtoken": true, "service_key": true, "application_key": true, "license_key": true,
	"rumAppKey": true, "rum_config": true, "mobile_number": true, "username": true,
}

// Redact returns a deep copy of rec with secret values replaced by
// "REDACTED". It is applied to --full output of commands whose records can
// carry credentials (IT automations, RUM, APM, status pages).
func Redact(rec map[string]any) map[string]any {
	out, _ := redact(rec, "").(map[string]any)
	return out
}

func redact(v any, parent string) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			if secretKeys[k] || (k == "key" && parent == "domain_verification") {
				m[k] = "REDACTED"
				continue
			}
			m[k] = redact(val, k)
		}
		return m
	case []any:
		s := make([]any, len(x))
		for i, val := range x {
			s[i] = redact(val, parent)
		}
		return s
	default:
		return v
	}
}

// RedactAll applies Redact to every record.
func RedactAll(recs []map[string]any) []map[string]any {
	out := make([]map[string]any, len(recs))
	for i, r := range recs {
		out[i] = Redact(r)
	}
	return out
}
