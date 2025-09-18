package engine

import (
    "html/template"
    "io"
    "sync"

    "github.com/gofiber/fiber/v2"
)

type Blade struct {
    viewsDir  string
    ext       string
    cacheDir  string
    templates map[string]*template.Template
    mu        sync.RWMutex
    watcher   *Watcher
}

func NewBlade(viewsDir, ext, cacheDir string) *Blade {
    return &Blade{
        viewsDir:  viewsDir,
        ext:       ext,
        cacheDir:  cacheDir,
        templates: make(map[string]*template.Template),
    }
}

func (b *Blade) Load() error {
    if err := b.compileAll(); err != nil {
        return err
    }
    if b.watcher == nil {
        w, err := NewWatcher(b.viewsDir, func(path string) {
            b.mu.Lock()
            defer b.mu.Unlock()
            b.compileFile(path)
        })
        if err != nil {
            return err
        }
        b.watcher = w
        go b.watcher.Start()
    }
    return nil
}

func (b *Blade) Render(w io.Writer, name string, binding interface{}, layout ...string) error {
    b.mu.RLock()
    tmpl, ok := b.templates[name]
    b.mu.RUnlock()
    if !ok {
        return fiber.NewError(fiber.StatusInternalServerError, "template not found: "+name)
    }
    return tmpl.Execute(w, binding)
}
