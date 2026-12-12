package assets

import (
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedTemplateComplete(t *testing.T) {
	fsys := FS()
	for _, p := range RequiredFiles() {
		fi, err := fs.Stat(fsys, p)
		if err != nil {
			t.Errorf("required embedded file %q: %v", p, err)
			continue
		}
		if fi.IsDir() {
			t.Errorf("required file %q is a directory", p)
		}
	}

	main, err := fs.ReadFile(fsys, "main.typ")
	if err != nil {
		t.Fatalf("read main.typ: %v", err)
	}
	if !strings.Contains(string(main), "ctu-styles") {
		t.Error("main.typ must wire ctu-styles")
	}
}
