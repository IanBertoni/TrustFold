package validator

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Fake credentials are assembled at run time so this file holds no secret-shaped literals
// (gitleaks audits, D-048).
func fake(prefix string, n int) string {
	const alnum = "Ab3Cd5Ef7Gh9Jk2Lm4Np6Qr8St0Uv1Wx"
	var b strings.Builder
	b.WriteString(prefix)
	for i := range n {
		b.WriteByte(alnum[i%len(alnum)])
	}
	return b.String()
}

func TestR7DetectsEachKind(t *testing.T) {
	cases := map[string]string{
		"github-token":    fake("gh"+"p_", 36),
		"github-pat":      fake("github"+"_pat_", 40),
		"aws-access-key":  "AK" + "IA" + strings.ToUpper(fake("", 16)),
		"anthropic-key":   fake("sk-"+"ant-", 40),
		"openai-key":      fake("s"+"k-", 40),
		"slack-token":     fake("xo"+"xb-", 30),
		"google-api-key":  fake("AI"+"za", 35),
		"gitlab-pat":      fake("gl"+"pat-", 20),
		"npm-token":       fake("np"+"m_", 36),
		"private-key":     "-----BEGIN RSA " + "PRIVATE KEY-----",
		"jwt":             fake("ey"+"J", 20) + "." + fake("ey"+"J", 20) + "." + fake("", 20),
		"url-credentials": "https://" + "deploy:" + fake("", 12) + "@registry.internal/x",
	}
	for _, k := range secretKinds {
		if _, ok := cases[k.name]; !ok {
			t.Errorf("no test case for kind %q", k.name)
		}
	}
	for kind, secret := range cases {
		doc := map[string]any{"verdict": map[string]any{"notes": "see " + secret + " here"}}
		err := r7("", doc)
		if err == nil {
			t.Errorf("%s: not detected", kind)
			continue
		}
		if !strings.Contains(err.Error(), "("+kind+")") || !strings.Contains(err.Error(), "verdict.notes") {
			t.Errorf("%s: wrong error %q", kind, err)
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("%s: error repeats the secret", kind)
		}
	}
}

func TestR7AllowsProse(t *testing.T) {
	for _, s := range []string{
		"GitHub tokens start with gh" + "p_ or github" + "_pat_",
		"a task-runner-configuration-value-that-is-long",
		"git@github.com:owner/repo and https://github.com/owner/repo",
		"https://example.org/path?q=a:b@c", // ':' and '@' only after the path starts
		"desk-" + fake("", 30),             // 'sk-' inside a word
	} {
		if err := r7("", map[string]any{"promise": s, "tags": []any{s}}); err != nil {
			t.Errorf("false positive on %q: %v", s, err)
		}
	}
}

// The R7 kinds listed in schema.md (backticked names before '(') match secretKinds (ADR-0011).
func TestR7KindsMatchSchemaMd(t *testing.T) {
	m := anchor(t, regexp.MustCompile(`(?m)^\d+\. \*\*R7:\*\*(.*)$`), schemaMd(t), "rule '7. **R7:**'")
	var doc []string
	for _, k := range regexp.MustCompile("`([a-z0-9-]+)` \\(").FindAllStringSubmatch(m[0][1], -1) {
		doc = append(doc, k[1])
	}
	var code []string
	for _, k := range secretKinds {
		code = append(code, k.name)
	}
	slices.Sort(doc)
	slices.Sort(code)
	if !slices.Equal(doc, code) {
		t.Errorf("R7 kinds: schema.md %v, validator %v", doc, code)
	}
}
