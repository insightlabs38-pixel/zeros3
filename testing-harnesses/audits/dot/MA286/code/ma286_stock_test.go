package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

func copySparse286Old(dst, src *os.File, size int64, h hash.Hash) error {
	buf := make([]byte, 1<<20)
	var off int64
	for off < size {
		data, err := src.Seek(off, seekData)
		hole := size
		switch {
		case errors.Is(err, syscall.ENXIO):
			data = size
		case err != nil:
			data = off
		default:
			if hole, err = src.Seek(data, seekHole); err != nil || hole > size {
				hole = size
			}
		}
		data = min(data, size)
		for z := data - off; z > 0; {
			n := min(z, int64(len(zeroPage)))
			h.Write(zeroPage[:n])
			z -= n
		}
		for p := data; p < hole; {
			n := int(min(int64(len(buf)), hole-p))
			k, err := src.ReadAt(buf[:n], p)
			if k < n {
				if err == nil || err == io.EOF {
					err = io.ErrUnexpectedEOF
				}
				return err
			}
			if _, err := dst.WriteAt(buf[:n], p); err != nil {
				return err
			}
			h.Write(buf[:n])
			p += int64(n)
		}
		off = hole
	}
	return dst.Truncate(size)
}

func captureStore286Old(src, dst string, inv io.Writer, managed []byte) (captureStats, error) {
	var st captureStats
	var walk func(srcDir, rel, dstDir string) error
	walk = func(srcDir, rel, dstDir string) error {
		ents, err := os.ReadDir(srcDir)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return err
		}
		if rel == "" && managed != nil && !slices.ContainsFunc(ents, func(e fs.DirEntry) bool { return e.Name() == remoteManagedName }) {
			// an adopted legacy copy has no managed state: its image gets one
			ents = append(ents, managedDirEntry{})
			slices.SortFunc(ents, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
		}
		for _, e := range ents {
			r := e.Name()
			if rel != "" {
				r = rel + "/" + e.Name()
			}
			sp, dp := filepath.Join(srcDir, e.Name()), filepath.Join(dstDir, e.Name())
			typ := e.Type()
			if typ&fs.ModeSymlink != 0 && strings.HasPrefix(r, "tiers/") && strings.Count(r, "/") == 1 {
				fi, err := os.Stat(sp)
				if err != nil || !fi.IsDir() {
					return fmt.Errorf("backup: tier root %s is a link to no directory", r)
				}
				typ = fs.ModeDir
			}
			if backupSkip(r, typ.IsDir()) {
				continue
			}
			if !backupPathOK(r) {
				return fmt.Errorf("backup: store path %q cannot be inventoried", r)
			}
			switch {
			case typ.IsDir():
				if _, err := fmt.Fprintf(inv, "dir 0 %s\n", r); err != nil {
					return err
				}
				if backupStagingDir(r) {
					if err := os.Mkdir(dp, 0o755); err != nil {
						return err
					}
					continue
				}
				if err := walk(sp, r, dp); err != nil {
					return err
				}
			case typ.IsRegular():
				h := sha256.New()
				var size int64
				if r == remoteManagedName && managed != nil {
					if err := writeFileDurable(dstDir, dp, managed); err != nil {
						return err
					}
					h.Write(managed)
					size = int64(len(managed))
				} else {
					var err error
					if size, err = copyFileSparse286Old(sp, dp, h); err != nil {
						return fmt.Errorf("backup: copying %s: %w", r, err)
					}
				}
				st.Files++
				st.Bytes += size
				st.Allocated += allocatedBytes(dp)
				if _, err := fmt.Fprintf(inv, "%x %d %s\n", h.Sum(nil), size, r); err != nil {
					return err
				}
			default:
				return fmt.Errorf("backup: %s is not a regular file or directory", r)
			}
		}
		return syncDir(dstDir)
	}
	err := walk(src, "", dst)
	return st, err
}

func copyFileSparse286Old(src, dst string, h hash.Hash) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return 0, err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fi.Mode().Perm()|0o600)
	if err != nil {
		return 0, err
	}
	err = copySparse286Old(out, in, fi.Size(), h)
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return fi.Size(), err
}
