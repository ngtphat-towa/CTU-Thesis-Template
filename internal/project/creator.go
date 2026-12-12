// Package project generates and initializes thesis projects from the
// embedded canonical template. Generation is all-or-nothing: files are
// written to a temporary sibling directory and moved into place only on
// success; existing student files are never silently overwritten.
package project

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/version"
)

// CreateOptions controls Create.
type CreateOptions struct {
	Dir    string
	Config *config.Thesis
	DryRun bool
	Force  bool
	// FS is the template source; nil uses the embedded canonical template.
	FS fs.FS
}

// Result reports what Create/Init did.
type Result struct {
	Dir      string
	Created  []string // paths relative to Dir
	Existing []string // Init only: paths already present, left untouched
	DryRun   bool
}

func dirNonEmpty(dir string) bool {
	entries, err := os.ReadDir(dir)
	return err == nil && len(entries) > 0
}

// copyTree copies the whole source FS into dst (which must exist).
func copyTree(dst string, src fs.FS) ([]string, error) {
	var written []string
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, p)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := src.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		cerr := out.Close()
		if err != nil {
			return err
		}
		if cerr != nil {
			return cerr
		}
		written = append(written, filepath.ToSlash(p))
		return nil
	})
	sort.Strings(written)
	return written, err
}

func validateOrErr(cfg *config.Thesis) error {
	if cfg == nil {
		return fmt.Errorf("no configuration provided")
	}
	issues := cfg.Validate()
	if config.HasErrors(issues) {
		var codes []string
		for _, i := range issues {
			if i.Severity == config.SeverityError {
				codes = append(codes, i.Code+": "+i.Message)
			}
		}
		return fmt.Errorf("invalid configuration: %s", strings.Join(codes, "; "))
	}
	return nil
}

// templateFS resolves the source FS for opts.
func (o CreateOptions) templateFS() fs.FS {
	if o.FS != nil {
		return o.FS
	}
	return embeddedFS()
}

// Create generates a new thesis project at opts.Dir.
func Create(opts CreateOptions) (Result, error) {
	if err := validateOrErr(opts.Config); err != nil {
		return Result{}, err
	}
	src := opts.templateFS()
	plan, err := copyTreePlan(src)
	if err != nil {
		return Result{}, err
	}
	plan = append(plan, ".ctu-thesis/template-version")
	sort.Strings(plan)

	if st, err := os.Stat(opts.Dir); err == nil && st.IsDir() && dirNonEmpty(opts.Dir) && !opts.Force {
		return Result{}, fmt.Errorf("%s already exists and is not empty (use --force to overwrite)", opts.Dir)
	}
	if opts.DryRun {
		return Result{Dir: opts.Dir, Created: plan, DryRun: true}, nil
	}

	parent := filepath.Dir(opts.Dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return Result{}, err
	}
	tmp, err := os.MkdirTemp(parent, ".ctu-thesis-tmp-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmp) // no-op after successful rename

	written, err := copyTree(tmp, src)
	if err != nil {
		return Result{}, fmt.Errorf("generate project: %w", err)
	}
	if err := config.Save(filepath.Join(tmp, "thesis.toml"), opts.Config); err != nil {
		return Result{}, err
	}
	markerDir := filepath.Join(tmp, ".ctu-thesis")
	if err := os.MkdirAll(markerDir, 0o755); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(filepath.Join(markerDir, "template-version"), []byte(version.Template+"\n"), 0o644); err != nil {
		return Result{}, err
	}
	written = append(written, ".ctu-thesis/template-version")
	sort.Strings(written)

	if opts.Force {
		if err := os.RemoveAll(opts.Dir); err != nil {
			return Result{}, err
		}
	} else if _, err := os.Stat(opts.Dir); err == nil {
		// Empty existing dir: remove so rename can take its place.
		if err := os.Remove(opts.Dir); err != nil {
			return Result{}, err
		}
	}
	if err := os.Rename(tmp, opts.Dir); err != nil {
		return Result{}, fmt.Errorf("install generated project: %w", err)
	}
	return Result{Dir: opts.Dir, Created: written}, nil
}

func copyTreePlan(src fs.FS) ([]string, error) {
	var out []string
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			out = append(out, filepath.ToSlash(p))
		}
		return nil
	})
	return out, err
}
