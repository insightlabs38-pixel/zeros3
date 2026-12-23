# zeros3ExportPath for volumes and file trees; after tree.py
p='zeros3.go'; s=open(p).read()
def rep(a,b,n=1):
    global s
    assert s.count(a)==n,(s.count(a),a[:90]); s=s.replace(a,b)
rep('// Online export. GET /_zeros3/v1/export streams a pinned snapshot as a\n','// Online export. GET /_zeros3/v1/export streams a pinned snapshot, volume or file tree as a\n')
rep('// once the snapshot is pinned and registers','// once the root is pinned and registers')
rep('''// zeros3ExportPath (DF151): GET with snapshot (its ID), format (bundle or tar), for a bundle base, changes_only
// and compression=off, for a tar prefix, catalog and portable.
''','''// zeros3ExportPath (DF151): GET with format (bundle or tar) and one of snapshot, volume and tree (the ID). A
// snapshot's bundle takes base, changes_only and compression=off, its tar prefix, catalog and portable. A volume or
// a tree takes gen (absent: the head), its bundle base (a generation), a tree's tar path.
''')
rep('var exportKinds = []string{"snapshot"}','var exportKinds = []string{"snapshot", "volume", "tree"}')
rep('''	var err error
	switch format {
	case "tar":
		opt := Snap''','''	var err error
	if kind := map[bool]*rootKind{q.Has("volume"): volumeKind, q.Has("tree"): fileTreeKind}[true]; kind != nil {
		err = s.exportRoot(kind, q, format, bw, release)
		if err == nil {
			err = bw.Flush()
		}
		if err != nil && out.begun {
			panic(http.ErrAbortHandler)
		}
		if err != nil {
			writeVolumeError(w, err)
		}
		return
	}
	switch format {
	case "tar":
		opt := Snap''')
rep('''// openExport asks a server for an export; the''','''// exportRoot streams one generation of a volume or a file tree. Its reader keeps it from being deleted.
func (s *Store) exportRoot(k *rootKind, q url.Values, format string, w io.Writer, release func()) error {
	var gen, base uint64
	for name, to := range map[string]*uint64{"gen": &gen, "base": &base} {
		if v := q.Get(name); v != "" {
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return fmt.Errorf("%w: %s=%q", errVolumeArgument, name, v)
			}
			*to = n
		}
	}
	if format != "tar" && format != "bundle" {
		return fmt.Errorf("%w: format must be bundle or tar", errVolumeArgument)
	}
	if k == volumeKind {
		rd, err := s.VolumeOpenReader(q.Get("volume"), gen)
		if err != nil {
			return err
		}
		defer rd.Close()
		release()
		if gen = rd.root.Gen; format == "tar" {
			return s.volumeTarNamed(rd.root.Volume, gen, w)
		}
		_, err = s.VolumeBundleExport(rd.root.Volume, gen, base, w, 1)
		return err
	}
	rd, err := s.FileTreeOpenReader(q.Get("tree"), gen)
	if err != nil {
		return err
	}
	defer rd.Close()
	release()
	if format == "tar" {
		_, err = rd.Tar(q.Get("path"), w)
	} else {
		_, err = s.FileTreeBundleExport(rd.root.Tree, rd.root.Gen, base, w, 1)
	}
	return err
}

// fetchRoot saves one generation's export from a server: a bundle or a tar.
func fetchRoot(cfg syncClientConfig, kind, id string, gen, base uint64, path, format, out string) error {
	q := url.Values{kind: {id}, "format": {format}, "gen": {fmt.Sprint(gen)}}
	if base != 0 {
		q.Set("base", fmt.Sprint(base))
	}
	if path != "" {
		q.Set("path", path)
	}
	if out == "" {
		return errors.New("needs an output file")
	}
	if format == "bundle" {
		n, err := fetchBundle(cfg, q, out)
		if err == nil {
			volPrint(map[string]any{kind: id, "status": "exported", "bundle_bytes": n, "out": out})
		}
		return err
	}
	body, err := openExport(cfg, q)
	if err != nil {
		return err
	}
	defer body.Close()
	return writeStream(out, func(w io.Writer) error { _, err := io.Copy(w, body); return err })
}

// openExport asks a server for an export; the''')
rep('func (s *Store) writeRootBundle(w io.Writer, magic string, root []byte, base uint64, baseCommit [32]byte, plan []bundleChunkDesc) (','func (s *Store) writeRootBundle(w io.Writer, magic string, root []byte, base uint64, baseCommit [32]byte, plan []bundleChunkDesc, limit ...int) (')
i=s.index('func (s *Store) writeRootBundle('); j=s.index('\n}\n',i); b=s[i:j]
a='		return writeBundleChunkRecord(hw, rec, plan[i], c.payload, c.codec)\n	})\n'; assert b.count(a)==1
s=s[:i]+b.replace(a,a.replace('	})\n','	}, limit...)\n'))+s[j:]
for f in ('func (s *Store) VolumeBundleExport(vol string, gen, base uint64, w io.Writer','func (s *Store) FileTreeBundleExport(id string, gen, base uint64, w io.Writer'):
    rep(f,f+', limit ...int')
for f,n in (('VolumeBundleExport','volNeeds(r, br)'),('FileTreeBundleExport','ftNeeds(rd.root, br)')):
    i=s.index('func (s *Store) '+f+'('); j=s.index('\n}\n',i); b=s[i:j]
    x='	defer s.beginRead()()\n	plan, err := s.'+n+'\n'; assert b.count(x)==1,f
    b=b.replace(x,'	done := s.beginRead() // the chunks register one by one as they are read\n	plan, err := s.'+n+'\n	done()\n')
    assert b.count(', plan)\n')==1; b=b.replace(', plan)\n',', plan, limit...)\n')
    s=s[:i]+b+s[j:]
rep('''		{errNoSuchVolume, http.StatusNotFound, "NoSuchVolume"},
''','''		{errNoSuchVolume, http.StatusNotFound, "NoSuchVolume"},
		{errNoSuchFileTree, http.StatusNotFound, "NoSuchTree"},
		{fs.ErrNotExist, http.StatusNotFound, "NoSuchPath"},
		{syscall.ENOTDIR, http.StatusBadRequest, "NotADirectory"},
''')
# CLI: volumes
rep('''	case "read", "extents", "export":
		h, err := c.open(arg, "read", a.gen)''','''	case "bundle-export":
		return fetchRoot(c.cfg, "volume", arg, a.gen, a.base, "", "bundle", a.out)
	case "read", "extents", "export":
		if a.tar != "" {
			return fetchRoot(c.cfg, "volume", arg, a.gen, 0, "", "tar", a.tar)
		}
		h, err := c.open(arg, "read", a.gen)''')
rep('(-endpoint URL; not import, digest and the bundles)','(-endpoint URL; not import, digest and bundle-import)')
# CLI: trees
rep('''Native file trees with immutable generations, on an offline store (-store DIR). Trees''','''Native file trees with immutable generations, on an offline store (-store DIR); bundle-export and export -tar also
from a running server (-endpoint URL). Trees''')
rep('''	uid, gid := f.Int64("uid", -1, "owner"), f.Int64("gid", -1, "group")
	f.Parse(args[1:])
	if f.NArg() < c.min || f.NArg() > c.max {
		usage()
	}
''','''	uid, gid := f.Int64("uid", -1, "owner"), f.Int64("gid", -1, "group")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	if f.NArg() < c.min || f.NArg() > c.max {
		usage()
	}
	if cfg, ok := online(); ok {
		switch {
		case cmd == "bundle-export":
			treeFail(fetchRoot(cfg, "tree", f.Arg(0), a.gen, a.base, "", "bundle", a.out))
		case cmd == "export" && a.tar != "":
			treeFail(fetchRoot(cfg, "tree", f.Arg(0), a.gen, 0, f.Arg(1), "tar", a.tar))
		default:
			treeFail(errors.New("a server gives trees only as bundle-export and export -tar"))
		}
		return
	}
''')
open(p,'w').write(s)
