package linkedin

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// InstallSkills refuses to overwrite any differing file or follow symlinks.
func InstallSkills(directory string) ([]string, error) {
	absolute, e := filepath.Abs(directory)
	if e != nil {
		return nil, errors.New("invalid skills destination")
	}
	type entry struct {
		path string
		data []byte
	}
	var pending []entry
	e = fs.WalkDir(assets, "skills", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative := strings.TrimPrefix(path, "skills")
		target := filepath.Join(absolute, relative)
		if info, err := os.Lstat(target); err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return errors.New("skills destination contains a symlink")
			}
			if d.IsDir() {
				if !info.IsDir() {
					return errors.New("skills directory conflicts with a file")
				}
				return nil
			}
			existing, err := os.ReadFile(target)
			if err != nil {
				return errors.New("could not read existing skill")
			}
			data, err := assets.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.Equal(existing, data) {
				return errors.New("existing skill differs; review local edits before replacing it")
			}
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return errors.New("could not inspect skills destination")
		}
		if d.IsDir() {
			return nil
		}
		data, err := assets.ReadFile(path)
		if err != nil {
			return err
		}
		pending = append(pending, entry{target, data})
		return nil
	})
	if e != nil {
		return nil, e
	}
	for _, item := range pending {
		if e = os.MkdirAll(filepath.Dir(item.path), 0755); e != nil {
			return nil, errors.New("could not create skills directory")
		}
		f, err := os.OpenFile(item.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return nil, errors.New("could not install skill without overwriting existing file")
		}
		_, err = f.Write(item.data)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			return nil, errors.New("could not write skill file")
		}
	}
	return []string{"linkedin-connect", "linkedin-assistant"}, nil
}
