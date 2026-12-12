package project

import (
	"os"
	"path/filepath"
	"sort"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/config"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/version"
)

// Init initializes dir in place: missing template files are created,
// existing files (including thesis.toml) are left untouched and reported.
func Init(dir string, cfg *config.Thesis) (Result, error) {
	src := embeddedFS()
	res := Result{Dir: dir}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}
	err := walkFiles(src, func(p string) error {
		if p == "thesis.toml" {
			return nil // handled separately below (never overwritten)
		}
		dst := filepath.Join(dir, p)
		if _, err := os.Stat(dst); err == nil {
			res.Existing = append(res.Existing, p)
			return nil
		}
		if err := copyOne(src, p, dst); err != nil {
			return err
		}
		res.Created = append(res.Created, p)
		return nil
	})
	if err != nil {
		return res, err
	}
	// thesis.toml: never overwrite an existing student configuration.
	tomlPath := filepath.Join(dir, "thesis.toml")
	if _, err := os.Stat(tomlPath); err == nil {
		res.Existing = append(res.Existing, "thesis.toml")
	} else if cfg != nil {
		if err := validateOrErr(cfg); err != nil {
			return res, err
		}
		if err := config.Save(tomlPath, cfg); err != nil {
			return res, err
		}
		res.Created = append(res.Created, "thesis.toml")
	} else if err := copyOne(src, "thesis.toml", tomlPath); err == nil {
		res.Created = append(res.Created, "thesis.toml")
	} else {
		return res, err
	}
	marker := filepath.Join(dir, ".ctu-thesis", "template-version")
	if _, err := os.Stat(marker); err == nil {
		res.Existing = append(res.Existing, ".ctu-thesis/template-version")
	} else {
		if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
			return res, err
		}
		if err := os.WriteFile(marker, []byte(version.Template+"\n"), 0o644); err != nil {
			return res, err
		}
		res.Created = append(res.Created, ".ctu-thesis/template-version")
	}
	sort.Strings(res.Created)
	sort.Strings(res.Existing)
	return res, nil
}
