package engine

import (
    "github.com/fsnotify/fsnotify"
    "log"
)

type Watcher struct {
    watcher *fsnotify.Watcher
    root    string
    onChange func(path string)
}

func NewWatcher(root string, onChange func(path string)) (*Watcher, error) {
    w, err := fsnotify.NewWatcher()
    if err != nil {
        return nil, err
    }
    err = w.Add(root)
    if err != nil {
        return nil, err
    }
    return &Watcher{watcher: w, root: root, onChange: onChange}, nil
}

func (w *Watcher) Start() {
    for {
        select {
        case ev := <-w.watcher.Events:
            if ev.Op&(fsnotify.Write|fsnotify.Create) != 0 {
                log.Println("File changed:", ev.Name)
                w.onChange(ev.Name)
            }
        case err := <-w.watcher.Errors:
            log.Println("Watcher error:", err)
        }
    }
}
