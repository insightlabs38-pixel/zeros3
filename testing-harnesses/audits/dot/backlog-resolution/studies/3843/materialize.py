import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();a=old.index('func (t *FileTree) removeBelow(dir uint64) error {');b=old.index('\n// Rename moves',a)
newfunc='''const ftRemovePageEntries = 256

type ftRemoveEnt struct {
	name string
	typ uint8
	ino uint64
}

// Read one ordered page without changing the working view. A cursor can discover
// a following-node error while advancing after its current row, so always check
// its error before giving the page to the mutator.
func (t *FileTree) removeEntriesPage(dir uint64, after string, ents []ftRemoveEnt) ([]ftRemoveEnt, error) {
	from := ftEntryKey(dir, after)
	if after != "" { from += "\\x00" }
	prefix := ftKey(dir, ftKindEntry)
	it := t.st.view.iter(from)
	for len(ents) < ftRemovePageEntries && it.next() && strings.HasPrefix(it.key, prefix) {
		typ, ino, err := ftDecodeEntry(it.val)
		if err != nil { return nil, err }
		ents = append(ents, ftRemoveEnt{it.key[9:], typ, ino})
	}
	if err := it.err(); err != nil { return nil, err }
	return ents, nil
}

func (t *FileTree) removeBelow(dir uint64) error {
	return t.removeBelowPaged(dir, t.removeEntriesPage)
}

func (t *FileTree) removeBelowPaged(dir uint64, page func(uint64, string, []ftRemoveEnt) ([]ftRemoveEnt, error)) (err error) {
	var ents []ftRemoveEnt
	after := ""
	changed := false
	defer func() {
		if changed && err != nil && t.broken == nil {
			// Even a normally benign path/errno failure is not safe to
			// commit after the preceding entries have been removed.
			t.broken = err
		}
	}()
	for {
		ents, err = page(dir, after, ents[:0])
		if err != nil { return err }
		for _, e := range ents {
			changed = true // recursion can itself have made a partial edit
			if e.typ == ftDir {
				if err := t.removeBelowPaged(e.ino, page); err != nil { return err }
			}
			t.st.view.delta.set(ftEntryKey(dir, e.name), nil)
			if err := t.drop(e.ino); err != nil { return err }
		}
		if len(ents) < ftRemovePageEntries { return nil }
		after = ents[len(ents)-1].name
	}
}
'''
newfunc=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n\n'+newfunc).encode()).decode().split('package main\n\n',1)[1]
new=old[:a]+newfunc+old[b:];needle='''\t\terr := t.remove(path, true)
\t\tif errors.Is(err, fs.ErrNotExist) {''';assert new.count(needle)==1
new=new.replace(needle,'''\t\terr := t.remove(path, true)
\t\tif t.broken == nil && errors.Is(err, fs.ErrNotExist) {''',1)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
