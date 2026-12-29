package shared

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

const mostBackup = 1 << 30

var kept = []string{usersFile, historyFile, CountsFile}

// Backup writes everything the folder keeps. It can run while the page is open.
func (d *Desk) Backup(w io.Writer, now time.Time) error {
	z := gzip.NewWriter(w)
	t := tar.NewWriter(z)
	n := 0
	for _, name := range kept {
		raw, err := os.ReadFile(d.Path(name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return errors.New("the --data folder cannot be read")
		}
		if name == historyFile { // a line still being written waits for the next backup
			raw = raw[:bytes.LastIndexByte(raw, '\n')+1]
		}
		if err := check(name, raw); err != nil {
			return err // a backup of damaged files would fail on the day it is needed
		}
		n++
		if err := t.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(raw)), ModTime: now, Format: tar.FormatPAX}); err != nil {
			return err
		}
		if _, err := t.Write(raw); err != nil {
			return err
		}
	}
	if n == 0 {
		return errors.New("there is nothing to back up in that folder")
	}
	return errors.Join(t.Close(), z.Close())
}

func check(name string, raw []byte) error {
	var err error
	switch name {
	case usersFile:
		_, err = readUsers(raw)
	case historyFile:
		_, _, err = readHistory(bytes.NewReader(raw), 1) // half-written lines are kept as they are
	default:
		if !json.Valid(raw) {
			err = errors.New("the counts are damaged")
		}
	}
	return err
}

// Restore fills an empty folder from a backup. Everything is checked before anything is written.
func Restore(r io.Reader, dir string) error {
	bad := errors.New("that is not a whole Harmattan backup")
	z, err := gzip.NewReader(r)
	if err != nil {
		return bad
	}
	t := tar.NewReader(io.LimitReader(z, mostBackup))
	files := map[string][]byte{}
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return bad
		}
		known := false
		for _, name := range kept { // the name comes from our own list, so nothing can be written elsewhere
			if h.Name == name && h.Typeflag == tar.TypeReg && files[name] == nil {
				raw, err := io.ReadAll(t)
				if err != nil {
					return bad
				}
				if err := check(name, raw); err != nil {
					return err
				}
				files[name], known = append([]byte{}, raw...), true
			}
		}
		if !known {
			return bad
		}
	}
	if _, err := io.Copy(io.Discard, z); err != nil || len(files) == 0 { // read to the end, where the checksum is
		return bad
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errors.New("the --data folder cannot be made")
	}
	there, err := os.ReadDir(dir)
	if err != nil {
		return errors.New("the --data folder cannot be read")
	}
	if len(there) > 0 {
		return errors.New("the --data folder is not empty; restore into a new one")
	}
	for _, name := range kept {
		if raw, ok := files[name]; ok {
			if err := replace(filepath.Join(dir, name), raw); err != nil {
				return err
			}
		}
	}
	return nil
}
