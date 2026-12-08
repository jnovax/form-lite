package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDigitsRules(t *testing.T) {
	dir := t.TempDir()
	yaml := `title: Test
fields:
  - name: phone
    type: tel
    label: Phone
    rules:
      - {kind: required, message: required}
      - {kind: digits, message: digits}
      - {kind: min_length, value: 3, message: short}
      - {kind: max_length, value: 4, message: long}
`
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(yaml), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ value, want string }{{"", "required"}, {"12-3", "digits"}, {"12", "short"}, {"12345", "long"}, {"0123", ""}} {
		if got := c.Fields[0].validate(tc.value); got != tc.want {
			t.Errorf("validate(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
	optional := Field{Rules: []Rule{{Kind: "digits"}}}
	if got := optional.validate(""); got != "" {
		t.Errorf("optional empty: %q", got)
	}
}

func TestRenderDigitsMetadata(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "static"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "static", "index.html"), []byte(`<html><body>{{field "phone"}}</body></html>`), 0600); err != nil {
		t.Fatal(err)
	}
	max := 10
	p := page{Config: Config{Fields: []Field{{Name: "phone", Type: "tel", Label: "Phone", Rules: []Rule{{Kind: "digits"}, {Kind: "max_length", limit: max}}}}}}
	w := httptest.NewRecorder()
	if err := render(w, dir, p, 200); err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	for _, want := range []string{`type="tel"`, `inputmode="numeric"`, `maxlength="10"`, `"name":"phone"`, `"max":10`, `</script></body>`} {
		if !strings.Contains(body, want) {
			t.Errorf("render missing %q", want)
		}
	}
}
