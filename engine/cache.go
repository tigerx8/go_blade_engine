package engine

import (
    "os"
    "path/filepath"
)

func (b *Blade) saveCache(name, compiled string) error {
    if b.cacheDir == "" {
        return nil
    }
    path := filepath.Join(b.cacheDir, name+".gohtml")
    os.MkdirAll(filepath.Dir(path), 0755)
    return os.WriteFile(path, []byte(compiled), 0644)
}
