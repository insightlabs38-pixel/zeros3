# extends sections 15l/15m to file trees; runs after DF150 is merged
p='zeros3.go'; s=open(p).read()
def rep(a,b,n=1):
    global s
    assert s.count(a)==n,(s.count(a),a[:90]); s=s.replace(a,b)
rep('		return s.bundles.volumeRoot(vol, gen)\n','''		if r := s.bundles.root(volumeKind, vol, gen); r != nil {
			return r.vol, nil
		}
		return nil, errNoSuchVolume
''')
rep('''	b, err := os.ReadFile(s.rootPath(fileTreeKind, id, gen))
''','''	if s.bundles != nil {
		if r := s.bundles.root(fileTreeKind, id, gen); r != nil {
			return r.tree, nil
		}
		return nil, errNoSuchFileTree
	}
	b, err := os.ReadFile(s.rootPath(fileTreeKind, id, gen))
''')
rep('''	vols    map[string][]*VolumeRoot
	last    any // the *bundleSnap or *VolumeRoot of the last file named
''','''	roots   map[*rootKind]map[string][]*bundleRoot // volume and file tree generations by ID, ascending
	last    any                                    // the *bundleSnap or *bundleRoot of the last file named
''')
rep('''// bundleView is the content of an open set''','''// bundleRoot is one generation of a volume or a file tree.
type bundleRoot struct {
	kind   *rootKind
	id     string
	gen    uint64
	commit [32]byte
	vol    *VolumeRoot
	tree   *FileTreeRoot
}

// bundleView is the content of an open set''')
a=s.index('func (v *bundleView) generations('); b=s.index('func (v *bundleView) close()')
s=s[:a]+'''func (v *bundleView) generations(k *rootKind, id string) (out []uint64, err error) {
	for _, r := range v.roots[k][id] {
		out = append(out, r.gen)
	}
	if out == nil {
		return nil, k.none
	}
	return out, nil
}

func (v *bundleView) root(k *rootKind, id string, gen uint64) *bundleRoot {
	for _, r := range v.roots[k][id] {
		if r.gen == gen {
			return r
		}
	}
	return nil
}

func newBundleView() *bundleView {
	return &bundleView{snaps: map[string]*bundleSnap{}, mans: map[string]bundleSpan{}, nodes: map[[32]byte][]byte{},
		roots: map[*rootKind]map[string][]*bundleRoot{volumeKind: {}, fileTreeKind: {}}}
}

'''+s[b:]
rep('''	v := &bundleView{snaps: map[string]*bundleSnap{}, mans: map[string]bundleSpan{}, nodes: map[[32]byte][]byte{}, vols: map[string][]*VolumeRoot{}}
''','''	v := newBundleView()
''')
rep('''	case volBundleMagic:
		return v.addVolume(b, cr)
	}
''','''	case volBundleMagic, ftBundleMagic:
		return v.addRoot(b, magic)
	}
''')
a=s.index('type volBundleHdr struct {'); b=s.index('// index walks the chunk records')
s=s[:a]+'''func (v *bundleView) addRoot(b *bundleFile, magic string) (any, error) {
	h, raw, err := openRootBundle(io.NewSectionReader(b.f, 0, math.MaxInt64), magic)
	if err != nil {
		return nil, err
	}
	r := &bundleRoot{}
	if magic == volBundleMagic {
		if r.vol, err = parseVolumeRoot(raw); err == nil {
			r.kind, r.id, r.gen, r.commit = volumeKind, r.vol.Volume, r.vol.Gen, r.vol.commit
		}
	} else if r.tree, err = parseFileTreeRoot(raw); err == nil {
		r.kind, r.id, r.gen, r.commit = fileTreeKind, r.tree.Tree, r.tree.Gen, r.tree.commit
	}
	if err != nil {
		return nil, bundleErr("%v", err)
	}
	if h.baseGen != 0 {
		if h.baseGen >= r.gen {
			return nil, bundleErr("the base is not older than the generation")
		}
		if base := v.root(r.kind, r.id, h.baseGen); base == nil || base.commit != h.baseCommit {
			return nil, fmt.Errorf("%w: %s generation %d", errBundleBase, r.id, h.baseGen)
		}
	}
	if old := v.root(r.kind, r.id, r.gen); old != nil && old.commit != r.commit {
		return nil, bundleErr("generation %s is in two bundles with different content", volKey(r.id, r.gen))
	} else if old != nil {
		r = old
	} else {
		all := append(v.roots[r.kind][r.id], r)
		slices.SortFunc(all, func(a, b *bundleRoot) int { return cmp.Compare(a.gen, b.gen) })
		v.roots[r.kind][r.id] = all
	}
	return r, b.index(h.hr.n, h.chunks, false, bundleFooterMagic, bundleFooterSize)
}

'''+s[b:]
rep('''//   - Files are given in any order: full bundles, deltas and volume bundles. A
''','''//   - Files are given in any order: full bundles, deltas, volume and file tree bundles. A
''')
rep('''//     delta opens when its exact base (snapshot ID and descriptor digest, or volume
//     generation and commitment) is among them,''','''//     delta opens when its exact base (snapshot ID and descriptor digest, or
//     generation number and commitment) is among them,''')
rep('''// VolumeOpenReader, VolumeExportRaw) run on it unchanged, because a chunk, a
// manifest, a descriptor or a volume root is looked up in the bundles where a
''','''// VolumeOpenReader, VolumeExportRaw, FileTreeOpenReader) run on it unchanged, because a
// chunk, a manifest, a descriptor or a typed root is looked up in the bundles where a
''')
rep('''// .zeros3/catalog.json. A volume generation is one member in the GNU sparse 1.0
''','''// .zeros3/catalog.json. A file tree keeps its raw names, links, modes, owners and times,
// and needs no catalog. A volume generation is one member in the GNU sparse 1.0
''')
# tarSparse with a header
rep('func tarSparse(tw *tar.Writer, w io.Writer, name string, size int64, mod time.Time, pax map[string]string, extents','func tarSparse(tw *tar.Writer, w io.Writer, h *tar.Header, extents')
rep('''	line := func(b []byte, v int64) []byte { return append(strconv.AppendInt(b, v, 10), '\\n') }
''','''	name, size, mod := h.Name, h.Size, h.ModTime
	line := func(b []byte, v int64) []byte { return append(strconv.AppendInt(b, v, 10), '\\n') }
''')
rep('''	maps.Copy(recs, pax)
	if stored''','''	for k, id := range map[string]int{"uid": h.Uid, "gid": h.Gid} {
		if id > 0o7777777 {
			recs[k] = strconv.Itoa(id)
		}
	}
	if stored''')
rep('''		copy(b[100:], "0000644\\x000000000\\x000000000\\x00")
''','''		copy(b[100:], fmt.Sprintf("%07o\\x00%07o\\x00%07o\\x00", h.Mode&0o7777, min(h.Uid, 0o7777777), min(h.Gid, 0o7777777)))
''')
rep('tarSparse(tw, w, name, f.Size, man.CreatedAt, nil, func(','tarSparse(tw, w, &tar.Header{Name: name, Size: f.Size, Mode: 0o644, ModTime: man.CreatedAt}, func(')
rep('tarSparse(tw, w, name, size, rd.root.Created, nil, func(','tarSparse(tw, w, &tar.Header{Name: name, Size: size, Mode: 0o644, ModTime: rd.root.Created}, func(')
rep('''// extractTar streams an archive''','''// Tar writes the directory path of the generation to w as a tar stream: directories before what they hold, further
// names of a file as hard links, holes as holes. Names are written as the bytes they are.
func (r *FileTreeReader) Tar(path string, w io.Writer) (res FileTreeExportResult, err error) {
	top, err := r.Stat(path)
	if err != nil {
		return res, err
	}
	if !top.IsDir() {
		return res, ftErr("tar", path, syscall.ENOTDIR)
	}
	tw := tar.NewWriter(w)
	first := map[uint64]string{}
	err = r.Walk(path, func(i FileTreeInfo) error {
		h := &tar.Header{Name: cmp.Or(i.Path, "."), Mode: int64(i.Mode), Uid: int(i.UID), Gid: int(i.GID), ModTime: i.Mtime, Format: tar.FormatPAX}
		switch i.Type {
		case fs.ModeDir:
			res.Dirs++
			h.Typeflag, h.Name = tar.TypeDir, h.Name+"/"
			return tw.WriteHeader(h)
		case fs.ModeSymlink:
			res.Links++
			h.Typeflag, h.Linkname = tar.TypeSymlink, i.Target
			return tw.WriteHeader(h)
		}
		res.Files++
		if i.Nlink > 1 {
			if name, ok := first[i.Ino]; ok {
				h.Typeflag, h.Linkname = tar.TypeLink, name
				return tw.WriteHeader(h)
			}
			first[i.Ino] = i.Path
		}
		h.Typeflag, h.Size = tar.TypeReg, i.Size
		f, err := r.openInfo(i)
		if err != nil {
			return err
		}
		n, err := f.tar(tw, w, h)
		res.Written += n
		if err != nil {
			return fmt.Errorf("%s: %w", i.Path, err)
		}
		return nil
	})
	if err != nil {
		return res, err
	}
	return res, tw.Close()
}

// tar writes one file: a sparse member when it has a hole worth one.
func (f *FileTreeFileReader) tar(tw *tar.Writer, w io.Writer, h *tar.Header) (written int64, err error) {
	const page = int64(len(exportZeros))
	size := h.Size
	extents := func(fn func(viewExtent) error) error { // widened to pages and joined
		var cur viewExtent
		if err := f.Extents(func(e FileTreeExtent) error {
			from, to := e.Off&^(page-1), min(size, (e.Off+e.Len+page-1)&^(page-1))
			if stop := cur.off + cur.n; cur.n > 0 && from <= stop {
				cur.n = max(stop, to) - cur.off
				return nil
			}
			old := cur
			if cur = (viewExtent{from, to - from}); old.n > 0 {
				return fn(old)
			}
			return nil
		}); err != nil || cur.n == 0 {
			return err
		}
		return fn(cur)
	}
	if err := extents(func(e viewExtent) error { written += e.n; return nil }); err != nil {
		return 0, err
	}
	read := func(p []byte, off int64) error {
		n, err := f.ReadAt(p, off)
		if n == len(p) {
			return nil
		}
		return cmpErr(err, io.ErrUnexpectedEOF)
	}
	if size-written >= 2*page {
		return written, tarSparse(tw, w, h, extents, read)
	}
	if err := tw.WriteHeader(h); err != nil {
		return 0, err
	}
	buf := make([]byte, min(size, exportWindow))
	for off := int64(0); off < size; {
		p := buf[:min(int64(len(buf)), size-off)]
		if err := read(p, off); err != nil {
			return off, err
		}
		if _, err := tw.Write(p); err != nil {
			return off, err
		}
		off += int64(len(p))
	}
	return size, nil
}

// extractTar streams an archive''')
# list / CLI
rep('''	Kind       string    `json:"kind"` // snapshot or volume
''','''	Kind       string    `json:"kind"` // snapshot, volume or tree
''')
a=s.index('	for _, id := range slices.Sorted(maps.Keys(v.vols)) {'); b=s.index('	return out\n}\n',a)
s=s[:a]+'''	for _, k := range []*rootKind{volumeKind, fileTreeKind} {
		for _, id := range slices.Sorted(maps.Keys(v.roots[k])) {
			for _, r := range v.roots[k][id] {
				row := bundleListRow{Kind: "volume", ID: id, Generation: r.gen, Default: v.last == any(r)}
				if r.tree != nil {
					row.Kind, row.Created, row.Bytes, row.Objects = "tree", r.tree.Created, int64(r.tree.Counts.Bytes), int(r.tree.Counts.Files)
				} else {
					row.Created, row.Bytes = r.vol.Created, r.vol.Size
				}
				out = append(out, row)
			}
		}
	}
'''+s[b:]
rep('	var snapshot, volume, out, tarOut, key *string\n','	var snapshot, volume, tree, out, tarOut, key *string\n	var owners bool\n')
rep('''		gen = f.Uint64("gen", 0, "volume generation (0: the newest in the files)")
''','''		tree = f.String("tree", "", "file tree UUID, instead of a snapshot")
		gen = f.Uint64("gen", 0, "volume or tree generation (0: the newest in the files)")
''')
rep('"new destination: a directory for a snapshot, a sparse raw image for a volume"','"new destination: a directory for a snapshot or a tree, a sparse raw image for a volume"')
rep('f.StringVar(&opt.Prefix, "prefix", "", "only keys under this prefix")','f.StringVar(&opt.Prefix, "prefix", "", "only keys under this prefix, or this directory of a tree")\n		f.BoolVar(&owners, "owners", false, "tree: set owners (needs the privilege)")')
rep('key = f.String("key", "", "key to write to stdout")','key = f.String("key", "", "key, or path in a tree, to write to stdout")')
rep('(a full bundle, its deltas in any order, volume bundles; no store is needed)','(full bundles and their deltas in any order: of snapshots, volumes and trees; no store is needed)')
rep('''	id, vol := *snapshot, *volume
	if id == "" && vol == "" {
		switch x := s.bundles.last.(type) {
		case *bundleSnap:
			id = x.d.SnapshotID
		case *VolumeRoot:
			vol, *gen = x.Volume, x.Gen
		}
	}
	var res any
	switch {
''','''	id, vol, tid := *snapshot, *volume, *tree
	if id == "" && vol == "" && tid == "" {
		switch x := s.bundles.last.(type) {
		case *bundleSnap:
			id = x.d.SnapshotID
		case *bundleRoot:
			if *gen = x.gen; x.tree != nil {
				tid = x.id
			} else {
				vol = x.id
			}
		}
	}
	var res any
	var tr *FileTreeReader
	if tid != "" {
		if tr, err = s.FileTreeOpenReader(tid, *gen); err != nil {
			closeBundles(s)
			fail(err)
		}
	}
	switch {
''')
rep('''			if r, err = s.VolumeOpenReader(vol, *gen); err == nil {
				rd, size = r, r.Size()
			}
		} else {
''','''			if r, err = s.VolumeOpenReader(vol, *gen); err == nil {
				rd, size = r, r.Size()
			}
		} else if tr != nil {
			var r *FileTreeFileReader
			if r, err = tr.Open(*key); err == nil {
				rd, size = r, r.Info.Size
			}
		} else {
''')
rep('''	case vol != "" && *out != "":
''','''	case tr != nil && *out != "":
		var x FileTreeExportResult
		if x, err = tr.Export(opt.Prefix, *out, owners); err == nil {
			res = x
		}
	case tr != nil:
		err = writeStream(*tarOut, func(w io.Writer) error { _, err := tr.Tar(opt.Prefix, w); return err })
	case vol != "" && *out != "":
''')
rep('cmd == "cat" && (*key == "") == (*volume == "")','cmd == "cat" && *key == "" && *volume == ""')
# tree CLI
rep('  export -out NEWDIR TREE [PATH]          PATH as a host directory (-owners)\n','  export -out NEWDIR TREE [PATH]          PATH as a host directory (-owners), or -tar FILE|- as a tar stream\n')
rep('	f.StringVar(&a.out, "out", "", "new output file or directory")\n','	f.StringVar(&a.out, "out", "", "new output file or directory")\n	f.StringVar(&a.tar, "tar", "", "export: new tar file, or - for stdout")\n')
rep('''	keep              int
	out               string
	all, asNew''','''	keep              int
	out, tar          string
	all, asNew''')
rep('''		if a.out == "" {
			return errors.New("export needs -out")
		}
		return reader(''','''		if a.tar != "" {
			return reader(func(r *FileTreeReader) error {
				return writeStream(a.tar, func(w io.Writer) error { _, err := r.Tar(arg(1), w); return err })
			})
		}
		if a.out == "" {
			return errors.New("export needs -out or -tar")
		}
		return reader(''')
# tree export: one syncfs before the fsyncs
rep('''	return written, f.Sync()
}

func cmpErr''','''	return written, nil // Export syncs all of them together
}

func cmpErr''')
rep('''		res.Written += written[k]
	}
	for _, i := range again {
''','''		res.Written += written[k]
	}
	if len(files) >= exportSyncTogether {
		syncFS(stage)
	}
	parallelFor(len(files), exportMaxWorkers, 1, func(k int) {
		if files[k].Mode&0o400 != 0 {
			errs[k] = syncDir(filepath.Join(stage, files[k].Path)) // opens, fsyncs and closes
		}
	})
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	for _, i := range again {
''')
rep('''filepath.Join(stage, files[k].Path), buf); errs[k] == nil {
			errs[k] = attrs(&files[k])
		}
''','''filepath.Join(stage, files[k].Path), buf); errs[k] == nil {
			if files[k].Mode&0o400 != 0 {
				errs[k] = attrs(&files[k])
			} else if f, err := os.Open(filepath.Join(stage, files[k].Path)); err != nil {
				errs[k] = err
			} else { // its own mode will not let it be opened again
				errs[k] = errors.Join(attrs(&files[k]), f.Sync(), f.Close())
			}
		}
''')
open(p,'w').write(s)
