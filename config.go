package main

import (
	"fmt"
	"io"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Title       string
	Description string
	Submit      string
	Success     string
	Fields      []Field
}
type Field struct {
	Name        string
	Label       string
	Type        string
	Placeholder string
	Options     []string
	Wide        bool
	Rules       []Rule
}
type Rule struct {
	Kind    string
	Value   string
	Message string
	pattern *regexp.Regexp
	limit   int
}

var fieldName = regexp.MustCompile("^[a-z][a-z0-9_]*$")
var slugName = regexp.MustCompile("^[a-z0-9][a-z0-9_-]*$")

func loadConfig(dir string) (Config, error) {
	var c Config
	file, err := os.Open(filepath.Join(dir, "config.yml"))
	if err != nil {
		return c, err
	}
	defer file.Close()
	dec := yaml.NewDecoder(file)
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return c, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return c, fmt.Errorf("config.yml chỉ nhận một tài liệu YAML")
	}
	if c.Title == "" || len(c.Fields) == 0 {
		return c, fmt.Errorf("thiếu title hoặc fields")
	}
	if c.Submit == "" {
		c.Submit = "Gửi biểu mẫu"
	}
	if c.Success == "" {
		c.Success = "Đã nhận thông tin của bạn."
	}
	seen := map[string]bool{}
	for i := range c.Fields {
		f := &c.Fields[i]
		if !fieldName.MatchString(f.Name) || seen[f.Name] || f.Label == "" {
			return c, fmt.Errorf("trường không hợp lệ: %s", f.Name)
		}
		seen[f.Name] = true
		if f.Type == "" {
			f.Type = "text"
		}
		switch f.Type {
		case "text", "textarea", "tel", "email", "number", "date":
		case "select", "radio":
			if len(f.Options) == 0 || slices.Contains(f.Options, "") {
				return c, fmt.Errorf("%s thiếu lựa chọn", f.Name)
			}
		default:
			return c, fmt.Errorf("%s: kiểu %q chưa hỗ trợ", f.Name, f.Type)
		}
		for j := range f.Rules {
			r := &f.Rules[j]
			switch r.Kind {
			case "required", "email", "digits":
			case "min_length", "max_length":
				r.limit, err = strconv.Atoi(r.Value)
				if err != nil || r.limit < 0 {
					return c, fmt.Errorf("%s: giới hạn độ dài không hợp lệ", f.Name)
				}
			case "pattern":
				if r.Value == "" {
					return c, fmt.Errorf("%s: thiếu biểu thức pattern", f.Name)
				}
				r.pattern, err = regexp.Compile(r.Value)
				if err != nil {
					return c, fmt.Errorf("%s: %w", f.Name, err)
				}
			default:
				return c, fmt.Errorf("%s: quy tắc %q chưa hỗ trợ", f.Name, r.Kind)
			}
		}
	}
	return c, nil
}

func (f Field) Required() bool {
	for _, r := range f.Rules {
		if r.Kind == "required" {
			return true
		}
	}
	return false
}
func validEmail(s string) bool { a, err := mail.ParseAddress(s); return err == nil && a.Address == s }
func (f Field) validate(s string) string {
	for _, r := range f.Rules {
		if s == "" && r.Kind != "required" {
			continue
		}
		msg := ""
		switch r.Kind {
		case "required":
			if s == "" {
				msg = "Vui lòng điền trường này."
			}
		case "email":
			if !validEmail(s) {
				msg = "Địa chỉ email chưa hợp lệ."
			}
		case "digits":
			for _, ch := range s {
				if ch < '0' || ch > '9' {
					msg = "Vui lòng chỉ nhập chữ số."
					break
				}
			}
		case "min_length":
			if utf8.RuneCountInString(s) < r.limit {
				msg = fmt.Sprintf("Vui lòng nhập ít nhất %d ký tự.", r.limit)
			}
		case "max_length":
			if utf8.RuneCountInString(s) > r.limit {
				msg = fmt.Sprintf("Vui lòng nhập tối đa %d ký tự.", r.limit)
			}
		case "pattern":
			if !r.pattern.MatchString(s) {
				msg = "Giá trị chưa đúng định dạng."
			}
		}
		if msg != "" {
			if r.Message != "" {
				return r.Message
			}
			return msg
		}
	}
	if s == "" {
		return ""
	}
	switch f.Type {
	case "select", "radio":
		if !slices.Contains(f.Options, s) {
			return "Vui lòng chọn một mục trong danh sách."
		}
	case "email":
		if !validEmail(s) {
			return "Địa chỉ email chưa hợp lệ."
		}
	case "date":
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return "Ngày chưa hợp lệ."
		}
	case "number":
		if !number.MatchString(s) {
			return "Vui lòng nhập một số hợp lệ."
		}
	}
	return ""
}

var number = regexp.MustCompile("^-?([0-9]+([.][0-9]+)?|[.][0-9]+)([eE][+-]?[0-9]+)?$")

func env(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

// Digits reports whether the field accepts ASCII digits only.
func (f Field) Digits() bool {
	for _, r := range f.Rules {
		if r.Kind == "digits" {
			return true
		}
	}
	return false
}

// MaxLength returns the strictest configured character limit, if present.
func (f Field) MaxLength() *int {
	var max *int
	for _, r := range f.Rules {
		if r.Kind == "max_length" && (max == nil || r.limit < *max) {
			n := r.limit
			max = &n
		}
	}
	return max
}
