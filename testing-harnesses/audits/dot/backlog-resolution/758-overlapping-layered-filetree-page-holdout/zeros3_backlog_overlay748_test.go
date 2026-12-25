package main

import (
	"fmt"
	"io/fs"
	"strings"
)

// A point projection uses native metadata row lookups by selected layer directory
// inode. It reads only the requested name, its local whiteout, and opacity marker.
type ov748Dir struct {
	layer int
	ino   uint64
}
type ov748Point struct {
	rs     []*FileTreeReader
	probes int
}

func (v *ov748Point) entry(d ov748Dir, n, p string) (FileTreeInfo, bool, error) {
	v.probes++
	r := v.rs[d.layer]
	_, ino, ok, e := r.st.entry(d.ino, n)
	if e != nil || !ok {
		return FileTreeInfo{}, ok, e
	}
	in, e := r.st.inode(ino)
	if e != nil {
		return FileTreeInfo{}, false, e
	}
	return ftInfo(p, ino, &in), true, nil
}
func (v *ov748Point) marker(d ov748Dir, n string) (bool, error) {
	i, ok, e := v.entry(d, n, n)
	if e != nil || !ok {
		return ok, e
	}
	_, _, e = ov747Marker(i)
	return true, e
}
func (v *ov748Point) lookup(p string) (ov747Entry, error) {
	if len(v.rs) == 0 {
		return ov747Entry{}, fmt.Errorf("no source layers")
	}
	// A read guard for each participating store covers the internal row API.
	// These fixture readers all belong to one Store.
	done := v.rs[0].st.s.beginRead()
	defer done()
	l := len(v.rs) - 1
	root, e := v.rs[l].st.stat("")
	if e != nil {
		return ov747Entry{}, e
	}
	x := ov747Entry{info: root, layer: l}
	ds := make([]ov748Dir, 0, len(v.rs))
	for j := l; j >= 0; j-- {
		if v.rs[j].st.s != v.rs[0].st.s {
			return x, fmt.Errorf("cross-store reference not supported")
		}
		ds = append(ds, ov748Dir{j, ftRootIno})
	}
	if p == "" {
		return x, nil
	}
	names, e := ftSplit("overlay", p)
	if e != nil {
		return x, e
	}
	prefix := ""
	for _, n := range names {
		if x.info.Type != fs.ModeDir || strings.HasPrefix(n, ".wh.") {
			return x, fs.ErrNotExist
		}
		prefix = ov747Join(prefix, n)
		var next []ov748Dir
		found := false
		for _, d := range ds {
			i, ok, e := v.entry(d, n, prefix)
			if e != nil {
				return x, e
			}
			white, e := v.marker(d, ".wh."+n)
			if e != nil {
				return x, e
			}
			opaque, e := v.marker(d, ".wh..wh..opq")
			if e != nil {
				return x, e
			}
			if ok {
				if !found {
					x = ov747Entry{info: i, layer: d.layer}
					found = true
				}
				if i.Type != fs.ModeDir || x.info.Type != fs.ModeDir {
					break
				}
				next = append(next, ov748Dir{d.layer, i.Ino})
			}
			if white || opaque {
				break
			}
		}
		if !found {
			return x, fs.ErrNotExist
		}
		ds = next
	}
	return x, nil
}
