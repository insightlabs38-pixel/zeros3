type shardingNG struct {
	Type       string `json:"@type"`
	Hash       string
	Preshift   int    `json:"preshift_bits"`
	Mini       int    `json:"minishard_bits"`
	Shard      int    `json:"shard_bits"`
	IndexCodec string `json:"minishard_index_encoding"`
	DataCodec  string `json:"data_encoding"`
}
type scaleNG struct {
	Key, Encoding string
	Size, Offset  [3]int64
	Chunks        [][3]int64  `json:"chunk_sizes"`
	Block         [3]int64    `json:"compressed_segmentation_block_size"`
	Sharding      *shardingNG `json:"sharding"`
}
type infoNG struct {
	DType    string `json:"data_type"`
	Channels int64  `json:"num_channels"`
	Scales   []struct {
		Key, Encoding string
		Size          [3]int64
		Offset        [3]int64   `json:"voxel_offset"`
		Chunks        [][3]int64 `json:"chunk_sizes"`
		Block         [3]int64   `json:"compressed_segmentation_block_size"`
		Sharding      *shardingNG
	} `json:"scales"`
}
type srcNG struct {
	size func(string) (int64, error)
	read func(string, int64, int64) ([]byte, error)
}
type statsNG struct {
	Bytes                  int64
	Reads, Missing, Chunks int
}
type rangeNG struct{ off, n int64 }
type readerNG struct {
	src                                                       srcNG
	scale                                                     scaleNG
	elem, channels                                            int64
	grid                                                      [3]int64
	limits, decodeLimit, resultLimit, cacheLimit, cacheCharge int64
	dtype                                                     string
	infoBytes                                                 int64
	stats                                                     statsNG
	cache                                                     map[string]map[uint64]rangeNG
}

func ngErr(x string) error { return fmt.Errorf("neuroglancer: %s", x) }
func safeNG(s string) bool {
	return s != "" && !path.IsAbs(s) && path.Clean(s) == s && s != "." && s != ".." && !strings.HasPrefix(s, "../") && !strings.ContainsAny(s, "\\\x00")
}
func mulNG(a ...int64) (int64, error) {
	v := int64(1)
	for _, x := range a {
		if x < 0 || x != 0 && v > math.MaxInt64/x {
			return 0, ngErr("size overflow")
		}
		v *= x
	}
	return v, nil
}
func openNG(src srcNG, index int, limit int64) (*readerNG, error) {
	n, e := src.size("info")
	if e != nil {
		return nil, e
	}
	if n < 1 || n > 4<<20 {
		return nil, ngErr("info size")
	}
	raw, e := src.read("info", 0, n)
	if e != nil {
		return nil, e
	}
	var info infoNG
	if e = json.Unmarshal(raw, &info); e != nil {
		return nil, e
	}
	if index < 0 || index >= len(info.Scales) || info.Channels < 1 {
		return nil, ngErr("scale")
	}
	a := info.Scales[index]
	if len(a.Chunks) == 0 || a.Sharding != nil && len(a.Chunks) != 1 || !safeNG(a.Key) {
		return nil, ngErr("chunk geometry or scale location")
	}
	s := scaleNG{Key: a.Key, Encoding: a.Encoding, Size: a.Size, Offset: a.Offset, Chunks: a.Chunks, Block: a.Block, Sharding: a.Sharding}
	elem := int64(0)
	switch info.DType {
	case "uint8", "int8":
		elem = 1
	case "uint16", "int16":
		elem = 2
	case "uint32", "int32", "float32":
		elem = 4
	case "uint64":
		elem = 8
	default:
		return nil, ngErr("dtype")
	}
	if s.Encoding != "raw" && (s.Encoding != "compressed_segmentation" || info.Channels != 1 || (info.DType != "uint32" && info.DType != "uint64")) {
		return nil, ngErr("encoding")
	}
	r := &readerNG{src: src, scale: s, elem: elem, channels: info.Channels, limits: limit, decodeLimit: limit, resultLimit: limit, cacheLimit: 16 << 20, dtype: info.DType, infoBytes: n}
	for i := range 3 {
		if s.Size[i] <= 0 || s.Chunks[0][i] <= 0 || s.Offset[i] > math.MaxInt64-s.Size[i] {
			return nil, ngErr("shape")
		}
		r.grid[i] = 1 + (s.Size[i]-1)/s.Chunks[0][i]
		if s.Encoding == "compressed_segmentation" && s.Block[i] <= 0 {
			return nil, ngErr("block shape")
		}
	}
	if sh := s.Sharding; sh != nil {
		if sh.Type != "neuroglancer_uint64_sharded_v1" || (sh.Hash != "identity" && sh.Hash != "murmurhash3_x86_128") || sh.Mini < 0 || sh.Mini > 58 || sh.Shard < 0 || sh.Mini+sh.Shard > 64 || sh.Preshift < 0 || sh.Preshift > 64 {
			return nil, ngErr("sharding spec")
		}
		if sh.IndexCodec == "" {
			sh.IndexCodec = "raw"
		}
		if sh.DataCodec == "" {
			sh.DataCodec = "raw"
		}
		if (sh.IndexCodec != "raw" && sh.IndexCodec != "gzip") || (sh.DataCodec != "raw" && sh.DataCodec != "gzip") {
			return nil, ngErr("shard codec")
		}
	}
	return r, nil
}
func (r *readerNG) read(p string, o, n int64) ([]byte, error) {
	if n < 0 || o < 0 || n > r.limits-r.stats.Bytes {
		return nil, ngErr("input budget")
	}
	size, e := r.src.size(p)
	if e != nil {
		return nil, e
	}
	if o > size || n > size-o {
		return nil, ngErr("physical span")
	}
	b, e := r.src.read(p, o, n)
	if e != nil {
		return nil, e
	}
	if int64(len(b)) != n {
		return nil, io.ErrUnexpectedEOF
	}
	r.stats.Reads++
	r.stats.Bytes += n
	return b, nil
}
func decodeNG(raw []byte, codec string, maxOut int64) ([]byte, error) {
	if codec == "raw" {
		if int64(len(raw)) > maxOut {
			return nil, ngErr("decoded budget")
		}
		return raw, nil
	}
	b := bytes.NewReader(raw)
	z, e := gzip.NewReader(b)
	if e != nil {
		return nil, e
	}
	z.Multistream(false)
	out, e := io.ReadAll(io.LimitReader(z, maxOut+1))
	c := z.Close()
	if e != nil || c != nil {
		return nil, errors.Join(e, c)
	}
	if int64(len(out)) > maxOut || b.Len() != 0 {
		return nil, ngErr("decoded size or trailing gzip")
	}
	return out, nil
}
func mortonNG(g, grid [3]int64) (uint64, error) {
	var w [3]int
	for i := range 3 {
		if g[i] < 0 || g[i] >= grid[i] {
			return 0, ngErr("grid")
		}
		w[i] = bits.Len64(uint64(grid[i] - 1))
	}
	if w[0]+w[1]+w[2] > 64 {
		return 0, ngErr("Morton width")
	}
	var code uint64
	dst := 0
	for j := 0; j < max(w[0], w[1], w[2]); j++ {
		for i := range 3 {
			if j < w[i] {
				code |= ((uint64(g[i]) >> j) & 1) << dst
				dst++
			}
		}
	}
	return code, nil
}

// MurmurHash3 x86_128 for the specified 8-byte little-endian uint64 input,
// seed zero, low 64 bits. No full 16-byte block exists in this domain.
func murmurNG(v uint64) uint64 {
	var h1, h2, h3, h4 uint32
	k1, k2 := uint32(v), uint32(v>>32)
	k2 *= 0xab0e9789
	k2 = bits.RotateLeft32(k2, 16)
	k2 *= 0x38b34ae5
	h2 ^= k2
	k1 *= 0x239b961b
	k1 = bits.RotateLeft32(k1, 15)
	k1 *= 0xab0e9789
	h1 ^= k1
	h1 ^= 8
	h2 ^= 8
	h3 ^= 8
	h4 ^= 8
	h1 += h2 + h3 + h4
	h2 += h1
	h3 += h1
	h4 += h1
	mix := func(x uint32) uint32 {
		x ^= x >> 16
		x *= 0x85ebca6b
		x ^= x >> 13
		x *= 0xc2b2ae35
		x ^= x >> 16
		return x
	}
	h1, h2, h3, h4 = mix(h1), mix(h2), mix(h3), mix(h4)
	h1 += h2 + h3 + h4
	h2 += h1
	return uint64(h1) | uint64(h2)<<32
}
func maskNG(n int) uint64 {
	if n >= 64 {
		return math.MaxUint64
	}
	return (uint64(1) << n) - 1
}
func routeNG(sh *shardingNG, id uint64) (uint64, uint64) {
	v := id >> sh.Preshift
	if sh.Hash == "murmurhash3_x86_128" {
		v = murmurNG(v)
	}
	return (v >> sh.Mini) & maskNG(sh.Shard), v & maskNG(sh.Mini)
}
func (r *readerNG) locate(g [3]int64) (string, rangeNG, bool, error) {
	sh := r.scale.Sharding
	id, e := mortonNG(g, r.grid)
	if e != nil {
		return "", rangeNG{}, false, e
	}
	sid, mini := routeNG(sh, id)
	file := r.scale.Key + "/" + fmt.Sprintf("%0*x.shard", (sh.Shard+3)/4, sid)
	size, e := r.src.size(file)
	if errors.Is(e, os.ErrNotExist) {
		return "", rangeNG{}, false, nil
	}
	if e != nil {
		return "", rangeNG{}, false, e
	}
	header := int64(16) << sh.Mini
	if size < header {
		return "", rangeNG{}, false, ngErr("short shard")
	}
	key := fmt.Sprintf("%s:%d", file, mini)
	m, known := r.cache[key]
	if known {
		span, ok := m[id]
		return file, span, ok, nil
	}
	var selected rangeNG
	found := false
	charge := int64(64)
	cacheOK := charge <= r.cacheLimit-r.cacheCharge
	if !known {
		a, e := r.read(file, int64(mini)*16, 16)
		if e != nil {
			return "", rangeNG{}, false, e
		}
		o, z := binary.LittleEndian.Uint64(a), binary.LittleEndian.Uint64(a[8:])
		if o > z || z > uint64(size-header) {
			return "", rangeNG{}, false, ngErr("minishard span")
		}
		m = map[uint64]rangeNG{}
		if o != z {
			b, e := r.read(file, header+int64(o), int64(z-o))
			if e != nil {
				return "", rangeNG{}, false, e
			}
			b, e = decodeNG(b, sh.IndexCodec, min(r.decodeLimit, 64<<20))
			if e != nil {
				return "", rangeNG{}, false, e
			}
			if len(b) == 0 || len(b)%24 != 0 {
				return "", rangeNG{}, false, ngErr("minishard rows")
			}
			n := len(b) / 24
			charge += int64(n) * 64
			cacheOK = charge <= r.cacheLimit-r.cacheCharge
			var prev uint64
			end := uint64(header)
			for i := 0; i < n; i++ {
				d := binary.LittleEndian.Uint64(b[8*i:])
				delta := binary.LittleEndian.Uint64(b[8*(n+i):])
				l := binary.LittleEndian.Uint64(b[8*(2*n+i):])
				if i > 0 && d == 0 || d > math.MaxUint64-prev || delta > uint64(size)-end {
					return "", rangeNG{}, false, ngErr("minishard order or offset")
				}
				cid := prev + d
				start := end + delta
				if l == 0 || l > uint64(size)-start {
					return "", rangeNG{}, false, ngErr("chunk length")
				}
				end = start + l
				ss, mm := routeNG(sh, cid)
				if ss != sid || mm != mini || start < uint64(header)+z && end > uint64(header)+o {
					return "", rangeNG{}, false, ngErr("chunk route or overlap")
				}
				span := rangeNG{int64(start), int64(l)}
				if cacheOK {
					m[cid] = span
				}
				if cid == id {
					selected = span
					found = true
				}
				prev = cid
			}
		}
		if cacheOK {
			r.cache[key] = m
			r.cacheCharge += charge
		}
	}
	return file, selected, found, nil
}
func rawSegNG(raw []byte, shape, block [3]int64, elem int64, maxOut int64) ([]byte, error) {
	if len(raw) < 4 || binary.LittleEndian.Uint32(raw) != 1 {
		return nil, ngErr("channel prefix")
	}
	body := raw[4:]
	var grid [3]int64
	for i := range 3 {
		grid[i] = 1 + (shape[i]-1)/block[i]
	}
	count, e := mulNG(grid[0], grid[1], grid[2], 8)
	if e != nil || count > int64(len(body)) {
		return nil, ngErr("block headers")
	}
	n, e := mulNG(shape[0], shape[1], shape[2], elem)
	if e != nil || n > maxOut || n > math.MaxInt {
		return nil, ngErr("segmentation output cap")
	}
	out := make([]byte, int(n))
	padded, e := mulNG(block[0], block[1], block[2])
	if e != nil || padded > (math.MaxInt64-31)/32 {
		return nil, ngErr("block size")
	}
	for z := int64(0); z < grid[2]; z++ {
		for y := int64(0); y < grid[1]; y++ {
			for x := int64(0); x < grid[0]; x++ {
				h := 8 * (x + grid[0]*(y+grid[1]*z))
				a, b := binary.LittleEndian.Uint32(body[h:]), binary.LittleEndian.Uint32(body[h+4:])
				lut := int64(a&0xffffff) * 4
				width := int64(a >> 24)
				values := int64(b) * 4
				if width != 0 && width != 1 && width != 2 && width != 4 && width != 8 && width != 16 && width != 32 || lut < count || lut > int64(len(body))-elem {
					return nil, ngErr("segmentation table")
				}
				if width > 0 && (values < count || values > int64(len(body))-4*((padded*width+31)/32)) {
					return nil, ngErr("segmentation index")
				}
				start := [3]int64{x * block[0], y * block[1], z * block[2]}
				end := [3]int64{min(block[0], shape[0]-start[0]), min(block[1], shape[1]-start[1]), min(block[2], shape[2]-start[2])}
				for k := int64(0); k < end[2]; k++ {
					for j := int64(0); j < end[1]; j++ {
						for i := int64(0); i < end[0]; i++ {
							var code uint64
							if width > 0 {
								bit := width * (i + block[0]*(j+block[1]*k))
								word := binary.LittleEndian.Uint32(body[values+4*(bit/32):])
								code = (uint64(word) >> uint(bit%32)) & maskNG(int(width))
							}
							pos := lut + int64(code)*elem
							if pos > int64(len(body))-elem {
								return nil, ngErr("lookup index")
							}
							o := elem * (start[0] + i + shape[0]*(start[1]+j+shape[1]*(start[2]+k)))
							copy(out[o:o+elem], body[pos:pos+elem])
						}
					}
				}
			}
		}
	}
	return out, nil
}
func (r *readerNG) chunk(g [3]int64) ([]byte, [3]int64, error) {
	var shape, start, end [3]int64
	for i := range 3 {
		start[i] = g[i] * r.scale.Chunks[0][i]
		end[i] = start[i] + min(r.scale.Size[i]-start[i], r.scale.Chunks[0][i])
		shape[i] = end[i] - start[i]
	}
	n, e := mulNG(shape[0], shape[1], shape[2], r.channels, r.elem)
	if e != nil || n > r.decodeLimit || n > math.MaxInt {
		return nil, shape, ngErr("chunk size")
	}
	var raw []byte
	if r.scale.Sharding == nil {
		p := r.scale.Key + "/" + fmt.Sprintf("%d-%d_%d-%d_%d-%d", start[0]+r.scale.Offset[0], end[0]+r.scale.Offset[0], start[1]+r.scale.Offset[1], end[1]+r.scale.Offset[1], start[2]+r.scale.Offset[2], end[2]+r.scale.Offset[2])
		size, e := r.src.size(p)
		if errors.Is(e, os.ErrNotExist) {
			r.stats.Missing++
			return make([]byte, int(n)), shape, nil
		}
		if e != nil {
			return nil, shape, e
		}
		raw, e = r.read(p, 0, size)
		if e != nil {
			return nil, shape, e
		}
	} else {
		p, s, ok, e := r.locate(g)
		if e != nil {
			return nil, shape, e
		}
		if !ok {
			r.stats.Missing++
			return make([]byte, int(n)), shape, nil
		}
		raw, e = r.read(p, s.off, s.n)
		if e != nil {
			return nil, shape, e
		}
		raw, e = decodeNG(raw, r.scale.Sharding.DataCodec, r.decodeLimit)
		if e != nil {
			return nil, shape, e
		}
	}
	if r.scale.Encoding == "compressed_segmentation" {
		raw, e = rawSegNG(raw, shape, r.scale.Block, r.elem, r.decodeLimit)
		if e != nil {
			return nil, shape, e
		}
	}
	if int64(len(raw)) != n {
		return nil, shape, ngErr("clipped chunk bytes")
	}
	return raw, shape, nil
}
func (r *readerNG) query(lo, hi [3]int64) ([]byte, statsNG, error) {
	r.stats = statsNG{}
	r.cache = map[string]map[uint64]rangeNG{}
	r.cacheCharge = 0
	var size [3]int64
	for i := range 3 {
		if lo[i] < 0 || hi[i] > r.scale.Size[i] || lo[i] >= hi[i] {
			return nil, r.stats, ngErr("query bounds")
		}
		size[i] = hi[i] - lo[i]
	}
	n, e := mulNG(size[0], size[1], size[2], r.channels, r.elem)
	if e != nil || n > r.resultLimit || n > math.MaxInt {
		return nil, r.stats, ngErr("result size")
	}
	out := make([]byte, int(n))
	ch := r.scale.Chunks[0]
	for gx := lo[0] / ch[0]; gx <= (hi[0]-1)/ch[0]; gx++ {
		for gy := lo[1] / ch[1]; gy <= (hi[1]-1)/ch[1]; gy++ {
			for gz := lo[2] / ch[2]; gz <= (hi[2]-1)/ch[2]; gz++ {
				g := [3]int64{gx, gy, gz}
				b, shape, e := r.chunk(g)
				if e != nil {
					return nil, r.stats, e
				}
				r.stats.Chunks++
				start := [3]int64{gx * ch[0], gy * ch[1], gz * ch[2]}
				for x := max(lo[0], start[0]); x < min(hi[0], start[0]+shape[0]); x++ {
					for y := max(lo[1], start[1]); y < min(hi[1], start[1]+shape[1]); y++ {
						for z := max(lo[2], start[2]); z < min(hi[2], start[2]+shape[2]); z++ {
							for c := int64(0); c < r.channels; c++ {
								i := r.elem * (x - start[0] + shape[0]*(y-start[1]+shape[1]*(z-start[2]+shape[2]*c)))
								o := r.elem * (c + r.channels*(z-lo[2]+size[2]*(y-lo[1]+size[1]*(x-lo[0]))))
								copy(out[o:o+r.elem], b[i:i+r.elem])
							}
						}
					}
				}
			}
		}
	}
	return out, r.stats, nil
}

// NeuroglancerReadOptions selects a relative half-open cuboid in the declared
// external scale. The native FileTree generation is independently pinned.
type NeuroglancerReadOptions struct {
	Scale                                                                        int
	From, To                                                                     [3]int64
	MaxQueryInputBytes, MaxDecodedChunkBytes, MaxResultBytes, MaxIndexCacheBytes int64
	RequireStored                                                                bool
}
type NeuroglancerReadReceipt struct {
	Tree                                                              string `json:"tree"`
	TreeGeneration                                                    uint64 `json:"tree_generation"`
	TreeCommitment                                                    string `json:"tree_commitment"`
	Scale                                                             int    `json:"scale"`
	ScaleKey, DType, Encoding                                         string
	Origin, From, To                                                  [3]int64
	Shape                                                             [4]int64
	Channels                                                          int64
	InfoBytes, QueryInputBytes, EstimatedIndexCacheBytes, ResultBytes int64
	RangeReads, Chunks, MissingChunks                                 int
	ResultSHA256                                                      string `json:"result_sha256"`
}

// NeuroglancerRead reads selected bytes in C-order [x,y,z,channel], retaining
// external fill semantics. It does not modify the source or assert that a
// missing chunk was originally written.
func (r *FileTreeReader) NeuroglancerRead(dir string, opt NeuroglancerReadOptions) ([]byte, *NeuroglancerReadReceipt, error) {
	if dir != "" && !safeNG(dir) {
		return nil, nil, ngErr("database directory")
	}
	join := func(p string) string {
		if dir == "" {
			return p
		}
		return dir + "/" + p
	}
	info := func(p string) (FileTreeInfo, error) {
		if !safeNG(p) {
			return FileTreeInfo{}, ngErr("physical path")
		}
		i, e := r.Stat(join(p))
		if e != nil {
			return i, e
		}
		if i.Type != 0 {
			return i, ngErr("physical path is not regular")
		}
		return i, nil
	}
	access := srcNG{size: func(p string) (int64, error) { i, e := info(p); return i.Size, e }, read: func(p string, o, n int64) ([]byte, error) {
		i, e := info(p)
		if e != nil {
			return nil, e
		}
		if o < 0 || n < 0 || n > math.MaxInt || o > i.Size || n > i.Size-o {
			return nil, ngErr("native physical span")
		}
		f, e := r.Open(join(p))
		if e != nil {
			return nil, e
		}
		b := make([]byte, int(n))
		k, e := f.ReadAt(b, o)
		if e != nil || k != len(b) {
			return nil, errors.Join(e, io.ErrUnexpectedEOF)
		}
		return b, nil
	}}
	if opt.MaxQueryInputBytes == 0 {
		opt.MaxQueryInputBytes = 128 << 20
	}
	if opt.MaxDecodedChunkBytes == 0 {
		opt.MaxDecodedChunkBytes = 64 << 20
	}
	if opt.MaxResultBytes == 0 {
		opt.MaxResultBytes = 64 << 20
	}
	if opt.MaxIndexCacheBytes == 0 {
		opt.MaxIndexCacheBytes = 16 << 20
	}
	if opt.MaxQueryInputBytes < 1 || opt.MaxDecodedChunkBytes < 1 || opt.MaxResultBytes < 1 || opt.MaxIndexCacheBytes < 1 || opt.MaxDecodedChunkBytes == math.MaxInt64 {
		return nil, nil, ngErr("invalid budget")
	}
	d, e := openNG(access, opt.Scale, opt.MaxQueryInputBytes)
	if e != nil {
		return nil, nil, e
	}
	d.decodeLimit, d.resultLimit, d.cacheLimit = opt.MaxDecodedChunkBytes, opt.MaxResultBytes, opt.MaxIndexCacheBytes
	lo, hi := opt.From, opt.To
	if lo == ([3]int64{}) && hi == ([3]int64{}) {
		hi = d.scale.Size
	}
	b, stats, e := d.query(lo, hi)
	if e != nil {
		return nil, nil, e
	}
	if opt.RequireStored && stats.Missing > 0 {
		return nil, nil, ngErr("selected virtual missing chunks")
	}
	p := &NeuroglancerReadReceipt{Tree: r.root.Tree, TreeGeneration: r.root.Gen, TreeCommitment: fmt.Sprintf("%x", r.root.commit), Scale: opt.Scale, ScaleKey: d.scale.Key, DType: d.dtype, Encoding: d.scale.Encoding, Origin: d.scale.Offset, From: lo, To: hi, Shape: [4]int64{hi[0] - lo[0], hi[1] - lo[1], hi[2] - lo[2], d.channels}, Channels: d.channels, InfoBytes: d.infoBytes, QueryInputBytes: stats.Bytes, EstimatedIndexCacheBytes: d.cacheCharge, ResultBytes: int64(len(b)), RangeReads: stats.Reads, Chunks: stats.Chunks, MissingChunks: stats.Missing, ResultSHA256: fmt.Sprintf("%x", sha256.Sum256(b))}
	return b, p, nil
}
func runNeuroglancerRead(args []string) {
	f := flag.NewFlagSet("tree neuroglancer-read", flag.ExitOnError)
	db := f.String("store", "./zeros3-data", "offline native store")
	gen := f.Uint64("gen", 0, "pinned native generation")
	var o NeuroglancerReadOptions
	f.IntVar(&o.Scale, "scale", 0, "external scale index")
	from := f.String("from", "", "relative x,y,z inclusive")
	to := f.String("to", "", "relative x,y,z exclusive")
	f.Int64Var(&o.MaxQueryInputBytes, "max-input-bytes", 0, "query index and chunk input budget")
	f.Int64Var(&o.MaxDecodedChunkBytes, "max-decoded-bytes", 0, "per decoded chunk/index budget")
	f.Int64Var(&o.MaxResultBytes, "max-result-bytes", 0, "selected result budget")
	f.Int64Var(&o.MaxIndexCacheBytes, "max-index-cache-bytes", 0, "estimated minishard cache budget")
	f.BoolVar(&o.RequireStored, "require-stored", false, "refuse virtual missing selected chunks")
	receipt := f.Bool("receipt", false, "print receipt instead of selected raw C-order bytes")
	av := recordsArgs(f, args)
	if len(av) < 1 || len(av) > 2 {
		treeFail(ngErr("provide TREE [PATH]"))
	}
	dir := ""
	if len(av) == 2 {
		dir = av[1]
	}
	parse := func(s string) ([3]int64, error) {
		var v [3]int64
		p := strings.Split(s, ",")
		if len(p) != 3 {
			return v, ngErr("coordinate triple")
		}
		for i, x := range p {
			a, e := strconv.ParseInt(x, 10, 64)
			if e != nil {
				return v, e
			}
			v[i] = a
		}
		return v, nil
	}
	if *from != "" || *to != "" {
		var e error
		o.From, e = parse(*from)
		treeFail(e)
		o.To, e = parse(*to)
		treeFail(e)
		if o.To == ([3]int64{}) {
			treeFail(ngErr("explicit empty cuboid"))
		}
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
		b, p, e := r.NeuroglancerRead(dir, o)
		if e != nil {
			return e
		}
		if *receipt {
			return ckShow(os.Stdout, p)
		}
		n, e := os.Stdout.Write(b)
		if e == nil && n != len(b) {
			return io.ErrShortWrite
		}
		return e
	}())
}
