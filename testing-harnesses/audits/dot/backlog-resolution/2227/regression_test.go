package main

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"reflect"
	"strings"
	"testing"
)

type ociFile2227 struct {
	kind byte
	sum  string
	link string
}

func safeOCIName2227(n string) (string, error) {
	if strings.HasPrefix(n, "/") {
		return "", fmt.Errorf("absolute path")
	}
	n = path.Clean(n)
	if n == ".." || strings.HasPrefix(n, "../") {
		return "", fmt.Errorf("parent escape")
	}
	return n, nil
}
func applyLayer2227(view map[string]ociFile2227, r io.Reader) error {
	tr := tar.NewReader(r)
	type entry struct {
		n string
		q ociFile2227
	}
	var entries []entry
	remove := map[string]bool{}
	opaque := map[string]bool{}
	seen := map[string]bool{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		n, e := safeOCIName2227(h.Name)
		if e != nil {
			return e
		}
		if n == "." {
			continue
		}
		if seen[n] {
			return fmt.Errorf("duplicate %s", n)
		}
		seen[n] = true
		base := path.Base(n)
		if base == ".wh..wh..opq" {
			if h.Typeflag != tar.TypeReg || h.Size != 0 {
				return fmt.Errorf("opaque marker type")
			}
			opaque[path.Dir(n)] = true
			continue
		}
		if strings.HasPrefix(base, ".wh.") {
			if h.Typeflag != tar.TypeReg || h.Size != 0 || len(base) == 4 {
				return fmt.Errorf("whiteout type")
			}
			remove[path.Join(path.Dir(n), base[4:])] = true
			continue
		}
		q := ociFile2227{kind: h.Typeflag, link: h.Linkname}
		switch h.Typeflag {
		case tar.TypeReg:
			z := sha256.New()
			m, e := io.Copy(z, tr)
			if e != nil || m != h.Size {
				return fmt.Errorf("regular data")
			}
			q.sum = fmt.Sprintf("%x", z.Sum(nil))
		case tar.TypeDir, tar.TypeSymlink, tar.TypeLink:
		default:
			return fmt.Errorf("unqualified type %d", h.Typeflag)
		}
		entries = append(entries, entry{n, q})
	}
	// Whiteouts affect lower layers only, regardless of their ordering inside the new tar.
	below := func(k, d string) bool { return d == "." && k != "." || strings.HasPrefix(k, d+"/") }
	for k := range view {
		for d := range remove {
			if k == d || below(k, d) {
				delete(view, k)
				break
			}
		}
		for d := range opaque {
			if below(k, d) {
				delete(view, k)
				break
			}
		}
	}
	for _, e := range entries {
		n, q := e.n, e.q
		for a := path.Dir(n); a != "."; a = path.Dir(a) {
			if old, ok := view[a]; ok && old.kind != tar.TypeDir {
				return fmt.Errorf("non-directory ancestor %s", a)
			}
		}
		if q.kind == tar.TypeLink {
			link, e := safeOCIName2227(q.link)
			if e != nil {
				return e
			}
			target, ok := view[link]
			if !ok || target.kind != tar.TypeReg {
				return fmt.Errorf("unqualified hardlink %s", link)
			}
			q = target
		}
		if q.kind != tar.TypeDir {
			for k := range view {
				if below(k, n) {
					delete(view, k)
				}
			}
		}
		view[n] = q
	}
	return nil
}
func TestBacklogOCIVisiblePaths2227(t *testing.T) {
	var f struct {
		Base, One, Two map[string]string
		Source         string
		Layers         map[string]string
	}
	root := "/tmp/zs-resume/studies/2227"
	b, e := os.ReadFile(root + "/fixture.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	view := map[string]ociFile2227{}
	historical := map[string]bool{}
	for i, x := range []struct {
		p    string
		want map[string]string
	}{{f.Source, f.Base}, {root + "/overlay1.tar", f.One}, {root + "/overlay2.tar", f.Two}} {
		r, e := os.Open(x.p)
		if e != nil {
			t.Fatal(e)
		}
		e = applyLayer2227(view, r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		actual := map[string]string{}
		for k, q := range view {
			if q.kind == tar.TypeReg {
				actual[k] = q.sum
				historical[q.sum] = true
			}
		}
		if !reflect.DeepEqual(actual, x.want) {
			for k, h := range x.want {
				if actual[k] != h {
					t.Errorf("missing/different %s", k)
				}
			}
			for k := range actual {
				if _, ok := x.want[k]; !ok {
					t.Errorf("unexpected %s", k)
				}
			}
			t.Fatal("visible mapping")
		}
		if i == 2 {
			if _, ok := actual["bin/busybox"]; ok || !historical[f.Base["bin/busybox"]] {
				t.Fatal("historical union vs final")
			}
			if _, ok := actual["etc/apk/new-arch"]; ok {
				t.Fatal("descendant of replaced directory")
			}
			if actual["etc/original-release"] != f.One["etc/alpine-release"] || actual["etc/original-release"] == actual["etc/alpine-release"] {
				t.Fatal("hardlink old inode semantics")
			}
		}
		t.Logf("actual phase=%d visible regular=%d total entries=%d historical regular digests=%d", i, len(actual), len(view), len(historical))
	}
}
