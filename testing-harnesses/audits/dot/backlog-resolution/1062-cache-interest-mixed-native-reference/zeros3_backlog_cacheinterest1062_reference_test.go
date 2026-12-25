package main

import (
	"bytes"
	"encoding/hex"
	"maps"
	"slices"
	"strings"
)

// Interest prepass identifies eligible named regular files without retaining
// ordinary file extents. The full pass still decodes every inode/entry and
// each extent of a regular inode exactly as the owner scan does.
func (v *ftView) buildScanInterest1062() (*buildView, error) {
	type named struct {
		dir  uint64
		name string
		ino  uint64
	}
	b := &buildView{map[string]uint64{}, map[[32]byte]buildFile{}, map[[32]byte]buildFile{}, map[string]buildFile{}}
	names := map[uint64]string{}
	prefix := ftKey(ftRootIno, ftKindEntry)
	it := v.iter(prefix)
	for it.next() {
		if !strings.HasPrefix(it.key, prefix) {
			break
		}
		typ, child, e := ftDecodeEntry(it.val)
		if e != nil {
			return nil, e
		}
		name := it.key[9:]
		if typ == ftDir && (len(name) == 2 || name == buildOrderDir) {
			names[child], b.dirs[name] = name, child
		}
	}
	if e := it.err(); e != nil {
		return nil, e
	}
	targets := map[uint64]bool{}
	var entries []named
	for _, ino := range slices.Sorted(maps.Keys(names)) {
		dir := names[ino]
		prefix = ftKey(ino, ftKindEntry)
		it = v.iter(prefix)
		for it.next() {
			if !strings.HasPrefix(it.key, prefix) {
				break
			}
			typ, child, e := ftDecodeEntry(it.val)
			if e != nil {
				return nil, e
			}
			if typ != ftFile {
				continue
			}
			name := it.key[9:]
			if dir != buildOrderDir {
				var id [32]byte
				if len(name) != 66 || name[:2] != dir || name[64] != '-' || strings.ToLower(name) != name {
					continue
				}
				if _, e = hex.Decode(id[:], []byte(name[:64])); e != nil || name[65] != 'a' && name[65] != 'd' {
					continue
				}
			}
			targets[child] = true
			entries = append(entries, named{ino, name, child})
		}
		if e := it.err(); e != nil {
			return nil, e
		}
	}
	files := map[uint64]*buildFile{}
	var active uint64
	var regular bool
	it = v.iter("")
	for it.next() {
		ino := ftKeyIno(it.key)
		switch it.key[8] {
		case ftKindInode:
			in, e := ftDecodeInode(it.val)
			if e != nil {
				return nil, e
			}
			active, regular = ino, in.typ == ftFile
			if regular && targets[ino] {
				files[ino] = &buildFile{size: in.size, used: in.sec}
			}
		case ftKindEntry:
			if _, _, e := ftDecodeEntry(it.val); e != nil {
				return nil, e
			}
		case ftKindExtent:
			if ino == active && regular {
				e, err := ftDecodeExtent(it.key, it.val)
				if err != nil {
					return nil, err
				}
				if f := files[ino]; f != nil {
					f.ext = append(f.ext, e)
				}
			}
		}
	}
	if e := it.err(); e != nil {
		return nil, e
	}
	for _, e := range entries {
		dir, f := names[e.dir], files[e.ino]
		if f == nil || dir == "" {
			continue
		}
		if dir == buildOrderDir {
			b.orders[e.name] = *f
			continue
		}
		var id [32]byte
		if _, err := hex.Decode(id[:], []byte(e.name[:64])); err != nil {
			continue
		}
		switch e.name[65] {
		case 'a':
			b.actions[id] = *f
		case 'd':
			b.outputs[id] = *f
		}
	}
	return b, nil
}
func (s *Store) buildIndexInterest1062(r *FileTreeReader, job string) (*buildSet, error) {
	defer s.beginRead()()
	b, err := r.st.view.buildScanInterest1062()
	if err != nil {
		return nil, err
	}
	set := &buildSet{gen: r.root.Gen, commit: r.root.commit}
	outs := map[[32]byte]int{} // -1: not deliverable
	add := func(id [32]byte) {
		out, at, ok := b.entry(id)
		if !ok {
			return
		}
		i, have := outs[out]
		if !have {
			f := b.outputs[out]
			i = -1
			if o, ok := f.output(out); ok {
				i = len(set.outputs)
				set.outputs = append(set.outputs, o)
			}
			outs[out] = i
		}
		if i >= 0 {
			set.actions = append(set.actions, buildAction{id, i, at})
		}
	}
	ids := slices.SortedFunc(maps.Keys(b.actions), func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })
	order, have := b.orders[job]
	if !have { // a new job: the last build of any
		name := ""
		for n, f := range b.orders {
			if !have || f.used > order.used || f.used == order.used && n < name {
				name, order, have = n, f, true
			}
		}
	}
	first := map[[32]byte]bool{}
	if have {
		raw, err := s.buildRead(&order)
		if err != nil {
			return nil, err
		}
		for ; len(raw) >= 8; raw = raw[8:] {
			i, _ := slices.BinarySearchFunc(ids, raw[:8], func(x [32]byte, p []byte) int { return bytes.Compare(x[:8], p) })
			if i < len(ids) && bytes.Equal(ids[i][:8], raw[:8]) && !first[ids[i]] {
				first[ids[i]] = true
				add(ids[i])
			}
		}
	}
	set.used = len(set.actions)
	for _, id := range ids {
		if !first[id] {
			add(id)
		}
	}
	return set, nil
}
