package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

const globalLogLimit = 1 << 20
const globalLogFiles = 5

var globalLogName = regexp.MustCompile(`^\d{8}-\d{6}\.\d{3}-\d+-\d{6}-global\.jsonl$`)

type rotatingLog struct {
	dir, prefix, path string
	segment, maxFiles int
	maxBytes          int64
}

func (l *rotatingLog) pathForSegment() string {
	return filepath.Join(l.dir, fmt.Sprintf("%s-%06d-global.jsonl", l.prefix, l.segment))
}

func (l *rotatingLog) append(line []byte) error {
	if int64(len(line)) > l.maxBytes {
		return fmt.Errorf("событие превышает предел сегмента журнала")
	}
	path := l.pathForSegment()
	info, err := os.Stat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && info.Size()+int64(len(line)) > l.maxBytes {
		l.segment++
		path = l.pathForSegment()
	}
	newSegment := l.path != path || os.IsNotExist(err)
	if newSegment {
		if err := os.MkdirAll(l.dir, 0700); err != nil {
			return err
		}
		if err := l.prune(path); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(line)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	l.path = path
	return nil
}

func (l *rotatingLog) prune(nextPath string) error {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return err
	}
	files := []string{}
	for _, e := range entries {
		if e.Type().IsRegular() && globalLogName.MatchString(e.Name()) && e.Name() != filepath.Base(nextPath) {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	for len(files) >= l.maxFiles {
		if err := os.Remove(filepath.Join(l.dir, files[0])); err != nil && !os.IsNotExist(err) {
			return err
		}
		files = files[1:]
	}
	return nil
}

func (l *rotatingLog) export() ([]byte, error) {
	entries, err := os.ReadDir(l.dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() && globalLogName.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	if len(names) > l.maxFiles {
		names = names[len(names)-l.maxFiles:]
	}
	var out bytes.Buffer
	for _, name := range names {
		f, err := os.Open(filepath.Join(l.dir, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(&out, io.LimitReader(f, l.maxBytes))
		closeErr := f.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
	}
	return out.Bytes(), nil
}
