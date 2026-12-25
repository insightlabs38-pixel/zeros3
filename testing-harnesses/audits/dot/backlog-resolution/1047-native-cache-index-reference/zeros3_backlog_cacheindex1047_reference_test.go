package main

import ("bytes"; "encoding/hex"; "maps"; "slices"; "strings")
func (v *ftView) buildScanArena1047() (*buildView, error) {
	files := map[uint64]*buildFile{}
	var block []buildFile
	type named struct {
		dir  uint64
		name string
		ino  uint64
	}
	b := &buildView{map[string]uint64{}, map[[32]byte]buildFile{}, map[[32]byte]buildFile{}, map[string]buildFile{}}
	names := map[uint64]string{}
	var entries []named
	it := v.iter("")
	for it.next() {
		ino := ftKeyIno(it.key)
		switch it.key[8] {
		case ftKindInode:
			in, err := ftDecodeInode(it.val)
			if err != nil {
				return nil, err
			}
			if in.typ == ftFile {
				if len(block)==0 { block=make([]buildFile,256) }
                block[0]=buildFile{size: in.size, used: in.sec}
                files[ino]=&block[0]
                block=block[1:]
			}
		case ftKindEntry:
			typ, child, err := ftDecodeEntry(it.val)
			if err != nil {
				return nil, err
			}
			name := it.key[9:]
			if ino == ftRootIno && typ == ftDir && (len(name) == 2 || name == buildOrderDir) {
				names[child], b.dirs[name] = name, child
			} else if ino != ftRootIno && typ == ftFile {
				entries = append(entries, named{ino, name, child})
			}
		case ftKindExtent:
			if f := files[ino]; f != nil {
				e, err := ftDecodeExtent(it.key, it.val)
				if err != nil {
					return nil, err
				}
				f.ext = append(f.ext, e)
			}
		}
	}
	if err := it.err(); err != nil {
		return nil, err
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
		if len(e.name) != 66 || e.name[:2] != dir || e.name[64] != '-' || strings.ToLower(e.name) != e.name {
			continue
		}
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

func (s *Store) buildIndex1047(r *FileTreeReader, job string, arena, dense bool) (*buildSet, error) {
	defer s.beginRead()()
	var b *buildView
    var err error
    if arena { b,err=r.st.view.buildScanArena1047() } else { b,err=r.st.view.buildScan() }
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
	var first map[[32]byte]bool
    var firstDense []bool
    if dense {if have {firstDense=make([]bool,len(ids))}} else {first=map[[32]byte]bool{}}
    seen:=func(i int) bool {if dense {return firstDense!=nil && firstDense[i]}; return first[ids[i]]}
    mark:=func(i int) {if dense {firstDense[i]=true} else {first[ids[i]]=true}}
	if have {
		raw, err := s.buildRead(&order)
		if err != nil {
			return nil, err
		}
		for ; len(raw) >= 8; raw = raw[8:] {
			i, _ := slices.BinarySearchFunc(ids, raw[:8], func(x [32]byte, p []byte) int { return bytes.Compare(x[:8], p) })
			if i < len(ids) && bytes.Equal(ids[i][:8], raw[:8]) && !seen(i) {
				mark(i)
				add(ids[i])
			}
		}
	}
	set.used = len(set.actions)
	for i, id := range ids {
		if !seen(i) {
			add(id)
		}
	}
	return set, nil
}

