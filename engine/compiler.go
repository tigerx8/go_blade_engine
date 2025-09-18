package engine

import (
    "html/template"
    "os"
    "path/filepath"
    "regexp"
    "strings"
)

func (b *Blade) compile(content string) string {
    rules := map[*regexp.Regexp]string{
        regexp.MustCompile(`@if\((.*?)\)`):         "{{ if $1 }}",
        regexp.MustCompile(`@else`):                  "{{ else }}",
        regexp.MustCompile(`@endif`):                 "{{ end }}",
        regexp.MustCompile(`@foreach\((.*?)\)`):    "{{ range $1 }}",
        regexp.MustCompile(`@endforeach`):            "{{ end }}",
        regexp.MustCompile(`\{\{\s*\$(.*?)\s*\}\}`): "{{ .$1 }}",
    }
    for r, repl := range rules {
        content = r.ReplaceAllString(content, repl)
    }
    return content
}

func (b *Blade) compileFile(path string) error {
    if !strings.HasSuffix(path, b.ext) {
        return nil
    }
    data, err := os.ReadFile(path)
    if err != nil {
        return err
    }
    compiled := b.compile(string(data))
    name := strings.TrimPrefix(path, b.viewsDir+string(filepath.Separator))
    tmpl, err := template.New(name).Funcs(template.FuncMap{
        "eq": func(a, b interface{}) bool { return a == b },
        "ne": func(a, b interface{}) bool { return a != b },
        "gt": func(a, b int) bool { return a > b },
        "lt": func(a, b int) bool { return a < b },
        "ge": func(a, b int) bool { return a >= b },
        "le": func(a, b int) bool { return a <= b },
    }).Parse(compiled)
    if err != nil {
        return err
    }
    b.templates[name] = tmpl
    return b.saveCache(name, compiled)
}

func (b *Blade) compileAll() error {
    return filepath.Walk(b.viewsDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() && strings.HasSuffix(path, b.ext) {
            return b.compileFile(path)
        }
        return nil
    })
}
