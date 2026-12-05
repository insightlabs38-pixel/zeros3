from pathlib import Path
import difflib,sys
src=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
patches=Path(sys.argv[3])
for mode in ("scan","writer","buffer","encode-both","reserve","memo-exe","memo-meta","memo-both"):
    s=src
    def one(a,b):
        global s
        assert s.count(a)==1,(mode,a[:75],s.count(a))
        s=s.replace(a,b)
    if mode=="scan":
        one("""	ents, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}
	for _, e := range ents {""","""	dir, err := os.Open(c.dir)
	if err != nil {
		return
	}
	ents, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return
	}
	// ReadDir sorts by name; only the explicit LRU order below is used.
	for _, e := range ents {""")
    if mode in ("writer","encode-both"):
        one("""// put writes an entry without fsync: a lost or torn entry is a miss.""","""// Keep at most two idle encoders. Each writer is checked out exclusively
// and detached from the per-entry buffer before returning to the cache.
var rgPlanCacheWriters = make(chan *flate.Writer, 2)

func rgPlanCacheDeflate(dst io.Writer, raw []byte) {
	var zw *flate.Writer
	select {
	case zw = <-rgPlanCacheWriters:
		zw.Reset(dst)
	default:
		zw, _ = flate.NewWriter(dst, flate.BestSpeed)
	}
	zw.Write(raw)
	zw.Close()
	zw.Reset(io.Discard)
	select {
	case rgPlanCacheWriters <- zw:
	default:
	}
}

// put writes an entry without fsync: a lost or torn entry is a miss.""")
        one("""	zw, _ := flate.NewWriter(&z, flate.BestSpeed)
	zw.Write(raw)
	zw.Close()
	payload := z.Bytes()
	if len(payload) > rgPlanCacheEntry-64""","""	rgPlanCacheDeflate(&z, raw)
	payload := z.Bytes()
	if len(payload) > rgPlanCacheEntry-64""")
    if mode in ("buffer","encode-both"):
        comp="""	rgPlanCacheDeflate(&z, raw)
""" if mode=="encode-both" else """	zw, _ := flate.NewWriter(&z, flate.BestSpeed)
	zw.Write(raw)
	zw.Close()
"""
        one("""	var z bytes.Buffer
"""+comp+"""	payload := z.Bytes()
	if len(payload) > rgPlanCacheEntry-64 || !c.room(int64(len(payload)+45)) {
		return
	}
	b := make([]byte, 0, len(payload)+45)
	b = append(b, rgPlanCacheMagic...)
	b = append(b, kind)
	b = append(b, k[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(payload)))
	b = append(b, payload...)
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable))""","""	const header = 41
	var z bytes.Buffer
	var prefix [header]byte
	copy(prefix[:4], rgPlanCacheMagic)
	prefix[4] = kind
	copy(prefix[5:37], k[:])
	z.Write(prefix[:])
"""+comp+"""	b := z.Bytes()
	n := len(b) - header
	if n > rgPlanCacheEntry-64 || !c.room(int64(len(b)+4)) {
		return
	}
	binary.LittleEndian.PutUint32(b[37:41], uint32(n))
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable))""")
    if mode=="reserve":
        one("""	skipped int64 // bytes room refused this pass
""","""	skipped int64 // bytes room refused this pass
	charged map[string]int64 // accounted bytes by entry; only allocated on the first write
""")
        one("""	if len(payload) > rgPlanCacheEntry-64 || !c.room(int64(len(payload)+45)) {
		return
	}""","""	if len(payload) > rgPlanCacheEntry-64 {
		return
	}
	path := c.path(k)
	name := filepath.Base(path)
	n := (int64(len(payload)+45) + 4095) &^ 4095
	delta, ok := c.room(name, n)
	if !ok {
		return
	}""")
        one("""		err = os.Rename(f.Name(), c.path(k))
	}
	if err != nil {
		os.Remove(f.Name())
		return
	}
	c.use(c.path(k))""","""		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
		return
	}
	c.total += delta
	c.charged[name] = n
	c.use(path)""")
        one("""	c.scanned, c.old, c.total = true, nil, 0
	ents, err := os.ReadDir(c.dir)""","""	c.scanned, c.old, c.total, c.charged = true, nil, 0, nil
	ents, err := os.ReadDir(c.dir)""")
        start=s.index("// room charges a new entry against the budget.")
        end=s.index("// finish evicts",start)
        s=s[:start]+"""// room checks the final retained charge, and reserves enough filesystem
// spare bytes for the entire temporary file. Only successful writes charge.
func (c *rgPlanCache) room(name string, n int64) (delta int64, ok bool) {
	c.scan()
	if c.charged == nil {
		c.charged = make(map[string]int64, len(c.old))
		for _, e := range c.old {
			c.charged[e.name] = e.size
		}
	}
	remaining := c.total - c.charged[name]
	if c.budget < remaining || n > c.budget-remaining || !cacheSpare(filepath.Dir(c.dir), n) {
		c.st.Skipped++
		c.skipped += n
		return 0, false
	}
	return n - c.charged[name], true
}

"""+s[end:]
    if mode.startswith("memo-"):
        i=s.index("func (s *Store) authorityMemoKey(")
        j=s.index("\nfunc (s *Store) optimizeWithMemo",i)
        original,m=s[i:j],s[i:j]
        def mm(a,b):
            global m
            assert m.count(a)==1,(mode,a[:40],m.count(a))
            m=m.replace(a,b)
        mm("\th := sha256.New()\n",f'\th := sha256.New()\n\th.Write([]byte("zeros3 authority analysis {mode} v2\\x00"))\n')
        if mode in ("memo-exe","memo-both"):
            mm("""	path, err := os.Executable()
	if err != nil {
		return key, err
	}
	f, err := os.Open(path)
	if err != nil {
		return key, err
	}
	_, err = io.Copy(h, f)
	f.Close()
	if err != nil {
		return key, err
	}""","""	exe, err := rgExecSum()
	if err != nil {
		return key, err
	}
	h.Write(exe[:])""")
        if mode in ("memo-meta","memo-both"):
            mm("""	var files int
	err = filepath.WalkDir""","""	var files int
	var word [8]byte
	u64 := func(x uint64) {
		binary.LittleEndian.PutUint64(word[:], x)
		h.Write(word[:])
	}
	item := func(kind byte, rel string) {
		h.Write([]byte{kind})
		u64(uint64(len(rel)))
		h.Write([]byte(rel))
	}
	err = filepath.WalkDir""")
            mm("""			if err := enc.Encode([]any{rel, st.Size}); err != nil {
				return err
			}""","""			item('J', rel)
			u64(uint64(st.Size))""")
            mm("""		return enc.Encode([]any{rel, st.Dev, st.Ino, st.Mode, st.Size, st.Blocks, st.Mtim, st.Ctim})""","""		item('M', rel)
		u64(uint64(st.Dev))
		u64(uint64(st.Ino))
		u64(uint64(st.Mode))
		u64(uint64(st.Size))
		u64(uint64(st.Blocks))
		u64(uint64(st.Mtim.Sec))
		u64(uint64(st.Mtim.Nsec))
		u64(uint64(st.Ctim.Sec))
		u64(uint64(st.Ctim.Nsec))
		return nil""")
        s=s[:i]+m+s[j:]
    d=out/mode
    d.mkdir(parents=True,exist_ok=True)
    (d/"zeros3.go").write_text(s)
