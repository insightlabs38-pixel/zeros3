// OCDBTPlanOptions bounds a local read-only metadata inventory. HashValues
// additionally reads every selected value, without retaining value bodies.
type OCDBTPlanOptions struct {
	Generation                                       uint64
	MaxMetadataBytes, MaxDecodedBytes, MaxValueBytes int64
	MaxRows, MaxNodes                                int
	HashValues                                       bool
	IncludeExtents                                   bool
	MaxExtents                                       int
}
type OCDBTVersion struct {
	Generation                     uint64 `json:"generation"`
	Keys, TreeBytes, IndirectBytes uint64
	CommitTime                     uint64 `json:"commit_time_ns"`
}
type OCDBTRow struct {
	Key    []byte `json:"key_b64"`
	Size   uint64 `json:"size"`
	SHA256 string `json:"sha256,omitempty"`
	File   string `json:"file,omitempty"`
	Offset uint64 `json:"offset,omitempty"`
}
type OCDBTSelectedExtent struct {
	Kind     string `json:"kind"`
	Path     string `json:"path"`
	Offset   uint64 `json:"offset"`
	Length   uint64 `json:"length"`
	FileSize uint64 `json:"file_size"`
	SHA256   string `json:"sha256,omitempty"`
}
type OCDBTPlanReceipt struct {
	Tree                                    string         `json:"tree"`
	TreeGeneration                          uint64         `json:"tree_generation"`
	TreeCommitment                          string         `json:"tree_commitment"`
	Generation                              uint64         `json:"generation"`
	Versions                                []OCDBTVersion `json:"versions"`
	Rows                                    []OCDBTRow     `json:"rows"`
	Files                                   []string       `json:"selected_files"`
	MetadataBytes, DecodedBytes, ValueBytes int64
	Nodes                                   int
	ValuesHashed                            bool                  `json:"values_hashed"`
	Extents                                 []OCDBTSelectedExtent `json:"selected_extents,omitempty"`
	ExtentsHashed                           bool                  `json:"extents_hashed,omitempty"`
	ExtentBytes, AtomicExtentBytes          uint64
}

func ocPlanErr(s string) error { return fmt.Errorf("ocdbt: %s", s) }

type ocPlanCur struct {
	b   []byte
	err error
}

func (c *ocPlanCur) fail(s string) {
	if c.err == nil {
		c.err = ocPlanErr(s)
	}
}
func (c *ocPlanCur) take(n uint64) []byte {
	if c.err != nil {
		return nil
	}
	if n > uint64(len(c.b)) {
		c.fail("truncated metadata")
		return nil
	}
	p := c.b[:int(n)]
	c.b = c.b[int(n):]
	return p
}
func (c *ocPlanCur) byte() uint8 {
	p := c.take(1)
	if p == nil {
		return 0
	}
	return p[0]
}
func (c *ocPlanCur) u() uint64 {
	if c.err != nil {
		return 0
	}
	v, n := binary.Uvarint(c.b)
	if n <= 0 || n > 1 && c.b[n-1] == 0 {
		c.fail("invalid or noncanonical integer")
		return 0
	}
	c.b = c.b[n:]
	return v
}
func (c *ocPlanCur) count() int {
	n := c.u()
	if n > uint64(len(c.b)) || n > 1<<20 {
		c.fail("entry count")
		return 0
	}
	return int(n)
}
func (c *ocPlanCur) us(n int) []uint64 {
	if n < 0 || n > len(c.b) || c.err != nil {
		c.fail("entry column")
		return nil
	}
	a := make([]uint64, n)
	for i := range a {
		a[i] = c.u()
	}
	return a
}
func (c *ocPlanCur) bs(n int) []byte { p := c.take(uint64(n)); return p }
func (c *ocPlanCur) times(n int) []uint64 {
	if n < 0 || n > len(c.b)/8 || c.err != nil {
		c.fail("time column")
		return nil
	}
	a := make([]uint64, n)
	for i := range a {
		a[i] = binary.LittleEndian.Uint64(c.take(8))
	}
	return a
}
func (c *ocPlanCur) done() error {
	if c.err != nil {
		return c.err
	}
	if len(c.b) > 0 {
		return ocPlanErr("trailing metadata")
	}
	return nil
}

type ocPlanRef struct {
	file, base string
	off, n     uint64
}
type ocPlanFile struct{ file, base string }
type ocPlanVersion struct {
	v       OCDBTVersion
	h       uint8
	r       ocPlanRef
	parents []ocPlanRef
}
type ocPlanConfig struct {
	uuid                     [16]byte
	kind, inline, node, comp uint64
	arity                    uint8
	level                    int32
}
type ocPlanAccess struct {
	open func(string) (io.ReaderAt, int64, error)
	list func() ([]string, error)
}
type ocPlanDB struct {
	a         ocPlanAccess
	o         OCDBTPlanOptions
	p         OCDBTPlanReceipt
	versions  map[uint64]ocPlanVersion
	files     map[string]bool
	config    ocPlanConfig
	frameInfo map[ocPlanRef]OCDBTSelectedExtent
	extents   map[struct {
		kind, path string
		off, n     uint64
	}]OCDBTSelectedExtent
}

func ocPlanOptions(o OCDBTPlanOptions) (OCDBTPlanOptions, error) {
	if o.MaxMetadataBytes == 0 {
		o.MaxMetadataBytes = 64 << 20
	}
	if o.MaxDecodedBytes == 0 {
		o.MaxDecodedBytes = 64 << 20
	}
	if o.MaxValueBytes == 0 {
		o.MaxValueBytes = 256 << 20
	}
	if o.MaxRows == 0 {
		o.MaxRows = 1 << 20
	}
	if o.MaxNodes == 0 {
		o.MaxNodes = 1 << 16
	}
	if o.MaxRows < 1 || o.MaxNodes < 1 {
		return o, ocPlanErr("invalid budget")
	}
	if o.MaxExtents == 0 {
		if o.MaxRows > math.MaxInt-o.MaxNodes {
			return o, ocPlanErr("extent budget overflow")
		}
		o.MaxExtents = o.MaxRows + o.MaxNodes
	}
	if o.MaxExtents < 1 {
		return o, ocPlanErr("extent budget")
	}
	if o.MaxMetadataBytes < 18 || o.MaxDecodedBytes < 1 || o.MaxValueBytes < 1 || o.MaxRows < 1 || o.MaxNodes < 1 {
		return o, ocPlanErr("invalid budget")
	}
	return o, nil
}
func ocPlanPath(p string) bool {
	return p != "" && len(p) <= 65535 && utf8.ValidString(p) && !strings.ContainsAny(p, "\\\x00") && !path.IsAbs(p) && path.Clean(p) == p && p != "." && p != ".." && !strings.HasPrefix(p, "../")
}
func (d *ocPlanDB) open(r ocPlanRef) (io.ReaderAt, error) {
	if !ocPlanPath(r.file) {
		return nil, ocPlanErr("invalid physical path")
	}
	f, n, e := d.a.open(r.file)
	if e != nil {
		return nil, e
	}
	if n < 0 || r.off > uint64(n) || r.n > uint64(n)-r.off {
		return nil, ocPlanErr("physical extent outside file")
	}
	return f, nil
}
func (d *ocPlanDB) extent(r ocPlanRef, kind, digest string) (OCDBTSelectedExtent, error) {
	_, size, e := d.a.open(r.file)
	if e != nil {
		return OCDBTSelectedExtent{}, e
	}
	if size < 0 || r.off > uint64(size) || r.n > uint64(size)-r.off {
		return OCDBTSelectedExtent{}, ocPlanErr("extent exceeds file")
	}
	return OCDBTSelectedExtent{Kind: kind, Path: r.file, Offset: r.off, Length: r.n, FileSize: uint64(size), SHA256: digest}, nil
}
func (d *ocPlanDB) addExtent(x OCDBTSelectedExtent) error {
	if !d.o.IncludeExtents {
		return nil
	}
	k := struct {
		kind, path string
		off, n     uint64
	}{x.Kind, x.Path, x.Offset, x.Length}
	if old, ok := d.extents[k]; ok {
		if old != x {
			return ocPlanErr("extent identity mismatch")
		}
		return nil
	}
	if len(d.extents) >= d.o.MaxExtents {
		return ocPlanErr("selected extent budget")
	}
	d.extents[k] = x
	return nil
}
func (d *ocPlanDB) frame(r ocPlanRef, magic uint32) (*ocPlanCur, error) {
	if d.p.Nodes >= d.o.MaxNodes || r.n < 18 || r.n > uint64(d.o.MaxMetadataBytes-d.p.MetadataBytes) || r.n > uint64(math.MaxInt) {
		return nil, ocPlanErr("metadata node or byte budget")
	}
	f, e := d.open(r)
	if e != nil {
		return nil, e
	}
	raw := make([]byte, int(r.n))
	if n, e := f.ReadAt(raw, int64(r.off)); e != nil || n != len(raw) {
		return nil, errors.Join(e, ocPlanErr("short metadata read"))
	}
	d.p.MetadataBytes += int64(len(raw))
	d.p.Nodes++
	if binary.BigEndian.Uint32(raw) != magic || binary.LittleEndian.Uint64(raw[4:]) != r.n || crc32.Checksum(raw[:len(raw)-4], castagnoliTable) != binary.LittleEndian.Uint32(raw[len(raw)-4:]) {
		return nil, ocPlanErr("metadata frame identity or CRC")
	}
	c := &ocPlanCur{b: raw[12 : len(raw)-4]}
	version, codec := c.u(), c.u()
	if c.err != nil || version != 0 || codec > 1 {
		return nil, ocPlanErr("metadata version or codec")
	}
	b := c.b
	left := d.o.MaxDecodedBytes - d.p.DecodedBytes
	if codec == 1 {
		if len(b) < 6 {
			return nil, ocPlanErr("short zstd frame")
		}
		length, e := imgZstdFrame(b)
		if e != nil || length != len(b) {
			return nil, ocPlanErr("nonexact zstd frame")
		}
		fn := repZSfhdLen(b[4])
		if len(b) < 4+fn {
			return nil, ocPlanErr("short zstd header")
		}
		fh, e := repZSparseFrameHeader(b[4:4+fn], repZSDefaultLimits())
		if e != nil {
			return nil, e
		}
		// Native decoder accepts an output cap; use the genuine size when present.
		want := left
		if fh.hasFCS {
			if fh.fcs > uint64(left) {
				return nil, ocPlanErr("decoded metadata budget")
			}
			want = int64(fh.fcs)
		}
		if want < 0 || want > int64(math.MaxInt/2) {
			return nil, ocPlanErr("decoded metadata budget")
		}
		b, e = pqUnzstdCheck(b, int(want), nil, true)
		if e != nil {
			return nil, e
		}
		if fh.hasFCS && uint64(len(b)) != fh.fcs {
			return nil, ocPlanErr("zstd frame content size")
		}
	}
	if int64(len(b)) > left {
		return nil, ocPlanErr("decoded metadata budget")
	}
	d.p.DecodedBytes += int64(len(b))
	if d.o.IncludeExtents {
		kind := ""
		switch magic {
		case 0x0cdb3a2a:
			kind = "manifest"
		case 0x0cdb1234:
			kind = "versionnode"
		case 0x0cdb20de:
			kind = "btreenode"
		default:
			return nil, ocPlanErr("unknown extent kind")
		}
		x, e := d.extent(r, kind, fmt.Sprintf("%x", sha256.Sum256(raw)))
		if e != nil {
			return nil, e
		}
		if kind == "versionnode" {
			if old, ok := d.frameInfo[r]; ok && old != x {
				return nil, ocPlanErr("version extent mismatch")
			}
			d.frameInfo[r] = x
		} else {
			if e = d.addExtent(x); e != nil {
				return nil, e
			}
		}
	}
	return &ocPlanCur{b: b}, nil
}
func ocPlanTable(c *ocPlanCur, base string) []ocPlanFile {
	n := c.count()
	pre := c.us(max(0, n-1))
	suff := c.us(n)
	bases := c.us(n)
	if c.err != nil {
		return nil
	}
	a := make([]ocPlanFile, 0, n)
	prev := ""
	var old uint64
	for i := range n {
		var x uint64
		if i > 0 {
			x = pre[i-1]
		}
		if x > uint64(len(prev)) {
			c.fail("file table prefix")
			return nil
		}
		p := prev[:int(x)] + string(c.take(suff[i]))
		k := bases[i]
		if c.err != nil || k > uint64(len(p)) || len(base)+len(p) > 65535 || i > 0 && x > min(k, old) && p[:int(k)] != prev[:int(old)] {
			c.fail("file table base")
			return nil
		}
		a = append(a, ocPlanFile{base + p, base + p[:int(k)]})
		prev, old = p, k
	}
	return a
}
func ocPlanRefs(c *ocPlanCur, n int, f []ocPlanFile, empty bool, lens []uint64) []ocPlanRef {
	ids, offs := c.us(n), c.us(n)
	values := lens != nil
	if lens == nil {
		lens = c.us(n)
	}
	if c.err != nil || len(lens) != n {
		return nil
	}
	a := make([]ocPlanRef, n)
	for i, x := range ids {
		if x >= uint64(len(f)) {
			c.fail("file table index")
			return nil
		}
		p := f[x]
		if empty && p.file == "" && offs[i] == math.MaxUint64 && lens[i] == math.MaxUint64 {
			continue
		}
		if !ocPlanPath(p.file) || !values && lens[i] == 0 {
			c.fail("nonempty physical reference")
			return nil
		}
		a[i] = ocPlanRef{p.file, p.base, offs[i], lens[i]}
	}
	return a
}
func ocPlanKeys(c *ocPlanCur, n int, interior bool) ([]string, []uint64) {
	pre := c.us(max(0, n-1))
	suff := c.us(n)
	var common []uint64
	if interior {
		common = c.us(n)
	}
	if c.err != nil {
		return nil, nil
	}
	a := make([]string, 0, n)
	prev := ""
	for i := range n {
		var p uint64
		if i > 0 {
			p = pre[i-1]
		}
		if p > uint64(len(prev)) {
			c.fail("key prefix")
			return nil, nil
		}
		k := prev[:int(p)] + string(c.take(suff[i]))
		if c.err != nil || i > 0 && k <= prev {
			c.fail("key order")
			return nil, nil
		}
		a = append(a, k)
		prev = k
	}
	return a, common
}
func (d *ocPlanDB) leaves(c *ocPlanCur, f []ocPlanFile, parents []ocPlanRef) error {
	n := c.count()
	gens := c.us(n)
	heights := c.bs(n)
	refs := ocPlanRefs(c, n, f, true, nil)
	keys, tree, ind := c.us(n), c.us(n), c.us(n)
	times := c.times(n)
	if c.err != nil {
		return c.err
	}
	for i, g := range gens {
		if g == 0 || i > 0 && g <= gens[i-1] {
			return ocPlanErr("generation order")
		}
		if _, ok := d.versions[g]; ok {
			return ocPlanErr("duplicate generation")
		}
		d.versions[g] = ocPlanVersion{OCDBTVersion{g, keys[i], tree[i], ind[i], times[i]}, heights[i], refs[i], slices.Clone(parents)}
	}
	return nil
}
func (d *ocPlanDB) versionsIn(c *ocPlanCur, f []ocPlanFile, height int, parents []ocPlanRef) error {
	n := c.count()
	gens := c.us(n)
	refs := ocPlanRefs(c, n, f, false, nil)
	counts := c.us(n)
	_ = c.times(n)
	var heights []byte
	if height < 0 {
		heights = c.bs(n)
	}
	if c.err != nil {
		return c.err
	}
	for i, g := range gens {
		if g == 0 || i > 0 && g <= gens[i-1] || counts[i] == 0 {
			return ocPlanErr("version child order")
		}
		h := height - 1
		if height < 0 {
			h = int(heights[i])
			if i > 0 && heights[i] >= heights[i-1] {
				return ocPlanErr("version child height order")
			}
		}
		start := len(d.versions)
		if e := d.versionNode(refs[i], h, append(slices.Clone(parents), refs[i])); e != nil {
			return e
		}
		if uint64(len(d.versions)-start) != counts[i] {
			return ocPlanErr("version child count")
		}
		if _, ok := d.versions[g]; !ok {
			return ocPlanErr("version child end")
		}
	}
	return nil
}
func (d *ocPlanDB) versionNode(r ocPlanRef, h int, parents []ocPlanRef) error {
	c, e := d.frame(r, 0x0cdb1234)
	if e != nil {
		return e
	}
	a, height := c.byte(), c.byte()
	if a != d.config.arity || int(height) != h || (int(height)+1)*int(a) >= 64 {
		return ocPlanErr("version node height")
	}
	f := ocPlanTable(c, r.base)
	if h == 0 {
		e = d.leaves(c, f, parents)
	} else {
		e = d.versionsIn(c, f, h, parents)
	}
	if e != nil {
		return e
	}
	return c.done()
}
func (d *ocPlanDB) manifest(name string, expected *ocPlanConfig) (ocPlanConfig, error) {
	var conf ocPlanConfig
	_, size, e := d.a.open(name)
	if e != nil {
		return conf, e
	}
	if size < 0 {
		return conf, ocPlanErr("manifest size")
	}
	c, e := d.frame(ocPlanRef{name, "", 0, uint64(size)}, 0x0cdb3a2a)
	if e != nil {
		return conf, e
	}
	copy(conf.uuid[:], c.take(16))
	conf.kind, conf.inline, conf.node = c.u(), c.u(), c.u()
	conf.arity = c.byte()
	conf.comp = c.u()
	if conf.kind > 1 || conf.arity < 1 || conf.arity > 16 || conf.comp > 1 {
		return conf, ocPlanErr("manifest configuration")
	}
	if conf.comp == 1 {
		p := c.take(4)
		if len(p) != 4 {
			return conf, c.err
		}
		conf.level = int32(binary.LittleEndian.Uint32(p))
	}
	if expected != nil {
		want := *expected
		want.kind = 0
		if conf != want {
			return conf, ocPlanErr("numbered manifest configuration mismatch")
		}
	}
	if c.err != nil {
		return conf, c.err
	}
	d.config = conf
	if conf.kind == 0 {
		f := ocPlanTable(c, "")
		if e = d.leaves(c, f, nil); e != nil {
			return conf, e
		}
		if e = d.versionsIn(c, f, -1, nil); e != nil {
			return conf, e
		}
	}
	d.files[name] = true
	return conf, c.done()
}
func ocPlanAdd(a, b uint64) (uint64, error) {
	if math.MaxUint64-a < b {
		return 0, ocPlanErr("statistics overflow")
	}
	return a + b, nil
}

type ocPlanStats struct {
	keys, tree, ind uint64
	first, last     string
}

func (d *ocPlanDB) btree(r ocPlanRef, h uint8, prefix string) (ocPlanStats, error) {
	var s ocPlanStats
	c, e := d.frame(r, 0x0cdb20de)
	if e != nil {
		return s, e
	}
	if c.byte() != h {
		return s, ocPlanErr("B+tree height")
	}
	d.files[r.file] = true
	f := ocPlanTable(c, r.base)
	n := c.count()
	keys, common := ocPlanKeys(c, n, h > 0)
	if c.err != nil {
		return s, c.err
	}
	s.tree = r.n
	if n == 0 {
		return s, ocPlanErr("empty tree node")
	}
	if h > 0 {
		refs := ocPlanRefs(c, n, f, false, nil)
		counts, tree, ind := c.us(n), c.us(n), c.us(n)
		if e = c.done(); e != nil {
			return s, e
		}
		for i, k := range keys {
			z := common[i]
			if z > uint64(len(k)) || len(prefix)+int(z) > 65535 {
				return s, ocPlanErr("subtree key prefix")
			}
			x, e := d.btree(refs[i], h-1, prefix+k[:int(z)])
			if e != nil {
				return s, e
			}
			if x.keys == 0 || x.keys != counts[i] || x.tree != tree[i] || x.ind != ind[i] || x.first < prefix+k || i+1 < len(keys) && x.last >= prefix+keys[i+1] || i > 0 && s.last >= x.first {
				return s, ocPlanErr("child interval or statistics")
			}
			if i == 0 {
				s.first = x.first
			}
			s.last = x.last
			if s.keys, e = ocPlanAdd(s.keys, x.keys); e != nil {
				return s, e
			}
			if s.tree, e = ocPlanAdd(s.tree, x.tree); e != nil {
				return s, e
			}
			if s.ind, e = ocPlanAdd(s.ind, x.ind); e != nil {
				return s, e
			}
		}
		return s, nil
	}
	lens, kinds := c.us(n), c.us(n)
	if c.err != nil {
		return s, c.err
	}
	indlen := []uint64{}
	for i, k := range kinds {
		switch k {
		case 0:
		case 1:
			indlen = append(indlen, lens[i])
		default:
			return s, ocPlanErr("value kind")
		}
	}
	refs := ocPlanRefs(c, len(indlen), f, false, indlen)
	if c.err != nil {
		return s, c.err
	}
	at := 0
	buf := make([]byte, 128<<10)
	for i, k := range keys {
		if len(d.p.Rows) >= d.o.MaxRows || len(prefix)+len(k) > 65535 {
			return s, ocPlanErr("row or key budget")
		}
		full := prefix + k
		v := OCDBTRow{Key: []byte(full), Size: lens[i]}
		if len(d.p.Rows) > 0 && string(d.p.Rows[len(d.p.Rows)-1].Key) >= full {
			return s, ocPlanErr("global key order")
		}
		if kinds[i] == 0 {
			b := c.take(lens[i])
			if c.err != nil {
				return s, c.err
			}
			v.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
		} else {
			ref := refs[at]
			at++
			a, e := d.open(ref)
			if e != nil {
				return s, e
			}
			d.files[ref.file] = true
			v.File, v.Offset = ref.file, ref.off
			if s.ind, e = ocPlanAdd(s.ind, ref.n); e != nil {
				return s, e
			}
			if d.o.HashValues {
				if ref.n > uint64(d.o.MaxValueBytes-d.p.ValueBytes) {
					return s, ocPlanErr("value byte budget")
				}
				h := sha256.New()
				read, e := io.CopyBuffer(h, io.NewSectionReader(a, int64(ref.off), int64(ref.n)), buf)
				if e != nil || read != int64(ref.n) {
					return s, errors.Join(e, ocPlanErr("value read"))
				}
				d.p.ValueBytes += read
				v.SHA256 = fmt.Sprintf("%x", h.Sum(nil))
			}
			if d.o.IncludeExtents {
				x, e := d.extent(ref, "value", v.SHA256)
				if e != nil {
					return s, e
				}
				if e = d.addExtent(x); e != nil {
					return s, e
				}
			}
		}
		d.p.Rows = append(d.p.Rows, v)
		if i == 0 {
			s.first = full
		}
		s.last = full
		s.keys++
	}
	return s, c.done()
}
func ocPlanRun(a ocPlanAccess, opt OCDBTPlanOptions) (*OCDBTPlanReceipt, error) {
	o, e := ocPlanOptions(opt)
	if e != nil {
		return nil, e
	}
	d := &ocPlanDB{a: a, o: o, versions: map[uint64]ocPlanVersion{}, files: map[string]bool{}}
	if o.IncludeExtents {
		d.frameInfo = map[ocPlanRef]OCDBTSelectedExtent{}
		d.extents = map[struct {
			kind, path string
			off, n     uint64
		}]OCDBTSelectedExtent{}
	}
	conf, e := d.manifest("manifest.ocdbt", nil)
	if e != nil {
		return nil, e
	}
	if conf.kind == 1 {
		names, e := a.list()
		if e != nil {
			return nil, e
		}
		var latest uint64
		var name string
		for _, p := range names {
			if len(p) != 25 || !strings.HasPrefix(p, "manifest.") {
				continue
			}
			x, e := strconv.ParseUint(p[9:], 16, 64)
			if e == nil && x > latest && fmt.Sprintf("manifest.%016x", x) == p {
				latest, name = x, p
			}
		}
		if name == "" {
			return nil, ocPlanErr("no numbered manifest")
		}
		if _, e = d.manifest(name, &conf); e != nil {
			return nil, e
		}
		if _, ok := d.versions[latest]; !ok {
			return nil, ocPlanErr("numbered manifest generation")
		}
		for g := range d.versions {
			if g > latest {
				return nil, ocPlanErr("numbered manifest contains later generation")
			}
		}
	}
	d.p.Versions = []OCDBTVersion{}
	d.p.Rows = []OCDBTRow{}
	var latest uint64
	for g, v := range d.versions {
		latest = max(latest, g)
		d.p.Versions = append(d.p.Versions, v.v)
	}
	slices.SortFunc(d.p.Versions, func(a, b OCDBTVersion) int { return cmp.Compare(a.Generation, b.Generation) })
	g := o.Generation
	if g == 0 {
		g = latest
	}
	v, ok := d.versions[g]
	if !ok {
		return nil, ocPlanErr("unknown generation")
	}
	d.p.Generation = g
	for _, p := range v.parents {
		d.files[p.file] = true
		if o.IncludeExtents {
			x, ok := d.frameInfo[p]
			if !ok {
				return nil, ocPlanErr("selected version extent missing")
			}
			if e = d.addExtent(x); e != nil {
				return nil, e
			}
		}
	}
	if v.r.file == "" {
		if v.h != 0 || v.v.Keys != 0 || v.v.TreeBytes != 0 || v.v.IndirectBytes != 0 {
			return nil, ocPlanErr("empty root statistics")
		}
	} else {
		s, e := d.btree(v.r, v.h, "")
		if e != nil {
			return nil, e
		}
		if s.keys != v.v.Keys || s.tree != v.v.TreeBytes || s.ind != v.v.IndirectBytes {
			return nil, ocPlanErr("root statistics")
		}
	}
	for p := range d.files {
		d.p.Files = append(d.p.Files, p)
	}
	slices.Sort(d.p.Files)
	d.p.ValuesHashed = o.HashValues
	if o.IncludeExtents {
		for _, x := range d.extents {
			d.p.Extents = append(d.p.Extents, x)
		}
		slices.SortFunc(d.p.Extents, func(a, b OCDBTSelectedExtent) int {
			return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Offset, b.Offset), cmp.Compare(a.Length, b.Length), strings.Compare(a.Kind, b.Kind))
		})
		d.p.ExtentsHashed = true
		var last string
		var end uint64
		for _, x := range d.p.Extents {
			if x.SHA256 == "" {
				d.p.ExtentsHashed = false
			}
			var e error
			d.p.AtomicExtentBytes, e = ocPlanAdd(d.p.AtomicExtentBytes, x.Length)
			if e != nil {
				return nil, e
			}
			if x.Path != last {
				last = x.Path
				end = 0
			}
			z := x.Offset + x.Length
			if z > end {
				d.p.ExtentBytes, e = ocPlanAdd(d.p.ExtentBytes, z-max(end, x.Offset))
				if e != nil {
					return nil, e
				}
				end = z
			}
		}
	}
	return &d.p, nil
}

// OCDBTPlan reads a selected external OCDBT snapshot from a pinned native
// FileTree. It never changes the source tree or asserts producer completeness.
func (r *FileTreeReader) OCDBTPlan(dir string, opt OCDBTPlanOptions) (*OCDBTPlanReceipt, error) {
	if dir != "" && !ocPlanPath(dir) {
		return nil, ocPlanErr("invalid database directory")
	}
	join := func(p string) string {
		if dir == "" {
			return p
		}
		return dir + "/" + p
	}
	a := ocPlanAccess{open: func(p string) (io.ReaderAt, int64, error) {
		if !ocPlanPath(p) {
			return nil, 0, ocPlanErr("invalid physical path")
		}
		name := join(p)
		i, e := r.Stat(name)
		if e != nil {
			return nil, 0, e
		}
		if i.Type != 0 {
			return nil, 0, ocPlanErr("physical file is not regular")
		}
		f, e := r.Open(name)
		return f, i.Size, e
	}, list: func() ([]string, error) {
		v, e := r.ReadDir(dir)
		if e != nil {
			return nil, e
		}
		names := []string{}
		for _, x := range v {
			if x.Type == 0 {
				names = append(names, path.Base(x.Path))
			}
		}
		return names, nil
	}}
	p, e := ocPlanRun(a, opt)
	if e != nil {
		return nil, e
	}
	p.Tree = r.root.Tree
	p.TreeGeneration = r.root.Gen
	p.TreeCommitment = fmt.Sprintf("%x", r.root.commit)
	return p, nil
}
func runOCDBTPlan(args []string) {
	f := flag.NewFlagSet("tree ocdbt-plan", flag.ExitOnError)
	db := f.String("store", "./zeros3-data", "offline native store")
	gen := f.Uint64("gen", 0, "pinned native FileTree generation (0=head)")
	var o OCDBTPlanOptions
	f.Uint64Var(&o.Generation, "version", 0, "OCDBT generation (0=latest)")
	f.Int64Var(&o.MaxMetadataBytes, "max-metadata-bytes", 0, "encoded metadata budget")
	f.Int64Var(&o.MaxDecodedBytes, "max-decoded-bytes", 0, "decoded metadata budget")
	f.Int64Var(&o.MaxValueBytes, "max-value-bytes", 0, "indirect value hashing budget")
	f.IntVar(&o.MaxRows, "max-rows", 0, "selected row budget")
	f.IntVar(&o.MaxNodes, "max-nodes", 0, "metadata visit budget")
	f.BoolVar(&o.HashValues, "hash-values", false, "hash complete selected indirect values")
	f.BoolVar(&o.IncludeExtents, "extents", false, "include selected original physical extent receipt")
	f.IntVar(&o.MaxExtents, "max-extents", 0, "selected extent count budget")
	av := recordsArgs(f, args)
	if len(av) < 1 || len(av) > 2 {
		treeFail(ocPlanErr("provide TREE [DATABASE-DIRECTORY]"))
	}
	dir := ""
	if len(av) == 2 {
		dir = av[1]
	}
	treeFail(func() error {
		if _, e := os.Stat(filepath.Join(*db, "FORMAT.json")); e != nil {
			return e
		}
		lock, e := acquireStoreLock(*db, false)
		if e != nil {
			return e
		}
		defer lock.release()
		s, e := OpenStoreShared(*db)
		if e != nil {
			return e
		}
		defer s.Close()
		r, e := s.FileTreeOpenReader(av[0], *gen)
		if e != nil {
			return e
		}
		defer r.Close()
		p, e := r.OCDBTPlan(dir, o)
		if e != nil {
			return e
		}
		return ckShow(os.Stdout, p)
	}())
}
