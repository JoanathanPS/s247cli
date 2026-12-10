// Package useragent builds the one User-Agent string every s247cli HTTP
// request carries. It holds the version, OS, architecture and, when known,
// the name of the AI agent driving the CLI. It never holds a profile name,
// account, email, hostname or any other user data.
package useragent

import (
	"runtime"
	"strings"
)

// EnvName is the environment variable that overrides the detected agent name.
const EnvName = "S247_AGENT_NAME"

// MaxAgentLen caps the agent token length.
const MaxAgentLen = 32

// Sanitize turns s into a lowercase-hyphen token of [a-z0-9-], at most
// MaxAgentLen characters. Any other character becomes a hyphen; runs of
// hyphens collapse and the ends are trimmed. It returns "" when nothing is left.
func Sanitize(s string) string {
	var b strings.Builder
	prevHyphen := true // drops leading hyphens
	for _, r := range strings.ToLower(s) {
		if b.Len() >= MaxAgentLen {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevHyphen = false
		default:
			if !prevHyphen {
				b.WriteByte('-')
				prevHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// AgentName picks the agent token: S247_AGENT_NAME when it sanitizes to
// something, else the detected name sanitized. "" means no agent.
func AgentName(env func(string) string, detected string) string {
	if env != nil {
		if n := Sanitize(env(EnvName)); n != "" {
			return n
		}
	}
	return Sanitize(detected)
}

// Build returns "s247cli/<version> (<os>/<arch>)", plus " ai-agent <name>"
// when agent is not empty. version and agent are sanitized for header safety.
func Build(version, agent string) string {
	return build(version, runtime.GOOS, runtime.GOARCH, agent)
}

func build(version, goos, goarch, agent string) string {
	ua := "s247cli/" + token(version) + " (" + goos + "/" + goarch + ")"
	if a := Sanitize(agent); a != "" {
		ua += " ai-agent " + a
	}
	return ua
}

// token keeps a version to header-safe characters: letters, digits, . - + _
func token(v string) string {
	var b strings.Builder
	for _, r := range v {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '+', r == '_':
			b.WriteRune(r)
		}
		if b.Len() >= 40 {
			break
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}
