package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed field.html
var fieldHTML string

//go:embed digits.js
var digitsJS string
var control = template.Must(template.New("control").Parse(fieldHTML))

type page struct {
	Config
	Values, Errors map[string]string
	Sent           bool
}
type controlData struct {
	Field
	Value, Error string
}

func render(w http.ResponseWriter, dir string, p page, status int) error {
	field := func(name string) (template.HTML, error) {
		for _, f := range p.Fields {
			if f.Name == name {
				var b bytes.Buffer
				err := control.Execute(&b, controlData{f, p.Values[name], p.Errors[name]})
				return template.HTML(b.String()), err
			}
		}
		return "", fmt.Errorf("trường %q chưa được khai báo", name)
	}
	t, err := template.New("index.html").Funcs(template.FuncMap{"field": field}).ParseFiles(filepath.Join(dir, "static", "index.html"))
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err = t.Execute(&b, p); err != nil {
		return err
	}
	type digitField struct {
		Name  string `json:"name"`
		Phone bool   `json:"phone"`
		Max   *int   `json:"max"`
	}
	var fields []digitField
	for _, f := range p.Fields {
		if !f.Digits() {
			continue
		}
		fields = append(fields, digitField{Name: f.Name, Phone: f.Type == "tel", Max: f.MaxLength()})
	}
	if len(fields) > 0 {
		metadata, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		script := "<script>const digitFields = " + string(metadata) + ";\n" + digitsJS + "</script>"
		page := b.String()
		if strings.Contains(page, "</body>") {
			page = strings.Replace(page, "</body>", script+"</body>", 1)
		} else {
			page += script
		}
		b.Reset()
		b.WriteString(page)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err = w.Write(b.Bytes())
	return err
}

type app struct{ forms, data string }

func (a app) store(slug string, values map[string]string) error {
	dir := filepath.Join(a.data, slug)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	row := struct {
		SubmittedAt time.Time         `json:"submitted_at"`
		Values      map[string]string `json:"values"`
	}{time.Now().UTC(), values}
	err = json.NewEncoder(tmp).Encode(row)
	closed := tmp.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, hex.EncodeToString(id[:])+".json"))
}
func internal(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Không thể xử lý biểu mẫu.", 500)
}
func (a app) form(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if !slugName.MatchString(slug) {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(a.forms, slug)
	c, err := loadConfig(dir)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	p := page{Config: c, Sent: r.Method != "POST" && r.URL.Query().Get("sent") == "1"}
	status := 200
	w.Header().Set("Cache-Control", "no-store")
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				http.Error(w, "Dữ liệu vượt quá 1 MB.", 413)
			} else {
				http.Error(w, "Dữ liệu không hợp lệ.", 400)
			}
			return
		}
		p.Values = map[string]string{}
		p.Errors = map[string]string{}
		for _, f := range c.Fields {
			v := strings.TrimSpace(r.PostForm.Get(f.Name))
			p.Values[f.Name] = v
			if msg := f.validate(v); msg != "" {
				p.Errors[f.Name] = msg
			}
		}
		if len(p.Errors) == 0 {
			if err := a.store(slug, p.Values); err != nil {
				internal(w, err)
				return
			}
			http.Redirect(w, r, "/"+slug+"/?sent=1", http.StatusSeeOther)
			return
		}
		status = 422
	}
	if err := render(w, dir, p, status); err != nil {
		internal(w, err)
	}
}
func (a app) asset(w http.ResponseWriter, r *http.Request) {
	slug, name := r.PathValue("slug"), r.PathValue("asset")
	if !slugName.MatchString(slug) || !fs.ValidPath(name) || name == "index.html" {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(filepath.Join(a.forms, slug, "static"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	s, err := f.Stat()
	if err != nil || !s.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, s.ModTime(), f)
}
func main() {
	a := app{env("FORMS_DIR", "forms"), env("DATA_DIR", "submissions")}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/"+env("HOME_FORM", "dang-ky")+"/", 302)
	})
	mux.HandleFunc("GET /{slug}/{$}", a.form)
	mux.HandleFunc("POST /{slug}/{$}", a.form)
	mux.HandleFunc("GET /{slug}/static/{asset...}", a.asset)
	addr := env("ADDR", ":3000")
	log.Printf("Form server %s", addr)
	log.Fatal((&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}).ListenAndServe())
}
