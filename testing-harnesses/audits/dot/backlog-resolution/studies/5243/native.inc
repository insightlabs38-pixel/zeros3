// RecordValueProofOptions bounds a local membership proof. Raw records pages
// and complete touched chunks may disclose neighboring or unselected bytes.
// This is not a privacy boundary or an authorization mechanism.
type RecordValueProofOptions struct {
	Offset, Length                int64
	MaxProofBytes, MaxResultBytes int64
	MaxParts                      int
}
type RecordValueProofReceipt struct {
	Contents                                                                                                                      [32]byte `json:"contents"`
	ExpectedWholeSHA                                                                                                              [32]byte `json:"expected_whole_sha256"`
	SelectedSHA                                                                                                                   [32]byte `json:"selected_sha256"`
	ValueSize, Offset, Length                                                                                                     int64
	WholeValueVerified                                                                                                            bool `json:"whole_value_verified"`
	ProofBytes, RawPageBytes, RawChunkBytes, OutsideChunkBytes, OutsideLeafRows, OutsideLeafInlineBytes, OutsideTargetInlineBytes int64
	Data                                                                                                                          []byte `json:"-"`
}

func recValueProofLimits(o RecordValueProofOptions) (RecordValueProofOptions, error) {
	if o.MaxProofBytes == 0 {
		o.MaxProofBytes = 64 << 20
	}
	if o.MaxResultBytes == 0 {
		o.MaxResultBytes = 64 << 20
	}
	if o.MaxParts == 0 {
		o.MaxParts = 1 << 16
	}
	if o.Offset < 0 || o.Length < 0 || o.MaxProofBytes < 44 || o.MaxProofBytes > int64(math.MaxInt) || o.MaxResultBytes < 1 || o.Length > o.MaxResultBytes || o.MaxParts <= 0 {
		return o, fmt.Errorf("%w: proof bounds or budget", errRecords)
	}
	return o, nil
}

// ProveValueRange produces the exact selected record proof for offline
// verification against caller-trusted Contents; not a proof of absence.
func (rd *RecordsReader) ProveValueRange(key string, options RecordValueProofOptions) ([]byte, error) {
	o, e := recValueProofLimits(options)
	if e != nil {
		return nil, e
	}
	if e = recKeyOK(key); e != nil {
		return nil, e
	}
	defer rd.s.beginRead()()
	root := rd.root.tree
	ref := root
	bad := fmt.Errorf("%w: missing or invalid value proof", errRecordsNode)
	b := append([]byte("NVP1"), root.sum[:]...)
	b = binary.LittleEndian.AppendUint32(b, 0)
	b = binary.LittleEndian.AppendUint32(b, 0)
	var pages, chunks int
	add := func(p []byte, page bool) error {
		if pages+chunks >= o.MaxParts || len(p) > math.MaxUint32 || int64(len(p))+4 > o.MaxProofBytes-int64(len(b)) {
			return fmt.Errorf("%w: value proof budget", errRecords)
		}
		b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
		b = append(b, p...)
		if page {
			pages++
		} else {
			chunks++
		}
		return nil
	}
	low, high := "", ""
	for ref.n > 0 {
		if ref.level == volRunLevel || pages+chunks >= o.MaxParts || int64(ref.n)+4 > o.MaxProofBytes-int64(len(b)) {
			return nil, bad
		}
		raw, e := rd.s.volLoad(ref, nil)
		if e != nil {
			return nil, e
		}
		if len(raw) != int(ref.n) || sha256.Sum256(raw) != ref.sum {
			return nil, bad
		}
		x, e := recMap.parse(raw, ref.level)
		if e != nil || len(x.keys) == 0 || low != "" && x.keys[0] != low || high != "" && x.keys[len(x.keys)-1] >= high {
			return nil, bad
		}
		if e = add(raw, true); e != nil {
			return nil, e
		}
		if x.kids != nil {
			if key < x.keys[0] {
				return nil, bad
			}
			at := x.at(key)
			low = x.keys[at]
			if at+1 < len(x.keys) {
				high = x.keys[at+1]
			}
			ref = x.kids[at]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, key)
		if !ok {
			return nil, bad
		}
		var v recVal
		for i, raw := range x.vals {
			z, e := recDecode(raw)
			if e != nil {
				return nil, e
			}
			if i == at {
				v = z
			}
		}
		if o.Offset > v.length() || o.Length > v.length()-o.Offset {
			return nil, fmt.Errorf("%w: value proof bounds", errRecords)
		}
		if v.chunked() && o.Length > 0 {
			var pos int64
			var full hash.Hash
			if o.Offset == 0 && o.Length == v.length() {
				full = sha256.New()
			}
			for _, c := range v.chunks {
				end := pos + c.n
				if end > o.Offset && pos < o.Offset+o.Length {
					if pages+chunks >= o.MaxParts || c.n+4 > o.MaxProofBytes-int64(len(b)) {
						return nil, fmt.Errorf("%w: value proof budget", errRecords)
					}
					raw, e := rd.s.casReadH(c.sum, nil, nil)
					if e != nil {
						return nil, e
					}
					if int64(len(raw)) != c.n || sha256.Sum256(raw) != c.sum {
						return nil, bad
					}
					if full != nil {
						full.Write(raw)
					}
					if e = add(raw, false); e != nil {
						return nil, e
					}
				}
				pos = end
				if pos >= o.Offset+o.Length {
					break
				}
			}
			if full != nil && !bytes.Equal(full.Sum(nil), v.sha[:]) {
				return nil, bad
			}
		}
		if uint64(pages) > math.MaxUint32 || uint64(chunks) > math.MaxUint32 {
			return nil, bad
		}
		binary.LittleEndian.PutUint32(b[36:40], uint32(pages))
		binary.LittleEndian.PutUint32(b[40:44], uint32(chunks))
		return b, nil
	}
	return nil, bad
}

type recValueProofFacts struct {
	whole                                                           bool
	rawPage, rawChunk, outsideChunk, outsideLeafInline, outsideRows int64
	valueSHA                                                        [32]byte
	targetInlineOutside                                             int64
	valueSize                                                       int64
}

func recVerifyValueProof(root volRef, key string, off, n int64, wire []byte, maxBytes, maxParts int) ([]byte, recValueProofFacts, error) {
	bad := fmt.Errorf("invalid record value proof")
	var d recValueProofFacts
	if len(wire) < 44 || len(wire) > maxBytes || maxParts <= 0 || string(wire[:4]) != "NVP1" || !bytes.Equal(wire[4:36], root.sum[:]) || root.n == 0 || root.level == volRunLevel || recKeyOK(key) != nil {
		return nil, d, bad
	}
	paths, chunks := uint64(binary.LittleEndian.Uint32(wire[36:40])), uint64(binary.LittleEndian.Uint32(wire[40:44]))
	if paths == 0 || paths+chunks > uint64(maxParts) || paths+chunks > uint64((len(wire)-44)/4) {
		return nil, d, bad
	}
	wire = wire[44:]
	next := func() ([]byte, error) {
		if len(wire) < 4 {
			return nil, bad
		}
		size := uint64(binary.LittleEndian.Uint32(wire))
		wire = wire[4:]
		if size > uint64(len(wire)) {
			return nil, bad
		}
		b := wire[:size]
		wire = wire[size:]
		return b, nil
	}
	ref := root
	var v recVal
	var low, high string
	found := false
	for i := uint64(0); i < paths; i++ {
		b, e := next()
		if e != nil || len(b) != int(ref.n) || sha256.Sum256(b) != ref.sum || ref.level == volRunLevel {
			return nil, d, bad
		}
		d.rawPage += int64(len(b))
		x, e := recMap.parse(b, ref.level)
		if e != nil || len(x.keys) == 0 || low != "" && x.keys[0] != low || high != "" && x.keys[len(x.keys)-1] >= high {
			return nil, d, bad
		}
		if x.kids != nil {
			if key < x.keys[0] || i+1 == paths {
				return nil, d, bad
			}
			at := x.at(key)
			low = x.keys[at]
			if at+1 < len(x.keys) {
				high = x.keys[at+1]
			}
			ref = x.kids[at]
			continue
		}
		at, ok := slices.BinarySearch(x.keys, key)
		if !ok || i+1 != paths {
			return nil, d, bad
		}
		for j, b := range x.vals {
			val, e := recDecode(b)
			if e != nil {
				return nil, d, bad
			}
			if j == at {
				v = val
				found = true
			} else {
				d.outsideRows++
				if !val.chunked() {
					d.outsideLeafInline += val.length()
				}
			}
		}
	}
	if !found || off < 0 || n < 0 || off > v.length() || n > v.length()-off || n > int64(maxBytes) {
		return nil, d, bad
	}
	d.valueSHA = v.sum()
	d.valueSize = v.length()
	if !v.chunked() {
		if chunks != 0 || len(wire) != 0 {
			return nil, d, bad
		}
		d.whole = true
		d.targetInlineOutside = v.length() - n
		return bytes.Clone(v.inline[off : off+n]), d, nil
	}
	out := make([]byte, n)
	var pos int64
	var seen uint64
	if n > 0 {
		for _, c := range v.chunks {
			end := pos + c.n
			if end > off && pos < off+n {
				if seen >= chunks {
					return nil, d, bad
				}
				b, e := next()
				if e != nil || int64(len(b)) != c.n || sha256.Sum256(b) != c.sum {
					return nil, d, bad
				}
				a, z := max(pos, off), min(end, off+n)
				copy(out[a-off:z-off], b[a-pos:z-pos])
				d.rawChunk += c.n
				d.outsideChunk += c.n - (z - a)
				seen++
			}
			pos = end
			if pos >= off+n {
				break
			}
		}
	}
	if seen != chunks || len(wire) != 0 {
		return nil, d, bad
	}
	if off == 0 && n == v.length() {
		if sha256.Sum256(out) != v.sha {
			return nil, d, bad
		}
		d.whole = true
	}
	return out, d, nil
}

// VerifyRecordValueRangeProof verifies selected raw data against caller-trusted
// Contents; a chunked partial result does not validate the full value SHA.
func VerifyRecordValueRangeProof(raw []byte, contents [32]byte, key string, options RecordValueProofOptions) (*RecordValueProofReceipt, error) {
	o, e := recValueProofLimits(options)
	if e != nil {
		return nil, e
	}
	bad := fmt.Errorf("%w: invalid value proof", errRecordsNode)
	if len(raw) < 53 || int64(len(raw)) > o.MaxProofBytes || string(raw[:4]) != "NVP1" || !bytes.Equal(raw[4:36], contents[:]) || contents == ([32]byte{}) {
		return nil, bad
	}
	n := uint64(binary.LittleEndian.Uint32(raw[44:48]))
	if n < ftNodeHeader || n > uint64(len(raw)-48) || n > cdcMaxChunkSize {
		return nil, bad
	}
	ref := volRef{sum: contents, n: uint32(n), level: raw[52]}
	if ref.level == volRunLevel {
		return nil, bad
	}
	data, f, e := recVerifyValueProof(ref, key, o.Offset, o.Length, raw, int(o.MaxProofBytes), o.MaxParts)
	if e != nil {
		return nil, e
	}
	return &RecordValueProofReceipt{Contents: contents, ExpectedWholeSHA: f.valueSHA, SelectedSHA: sha256.Sum256(data), ValueSize: f.valueSize, Offset: o.Offset, Length: o.Length, WholeValueVerified: f.whole, ProofBytes: int64(len(raw)), RawPageBytes: f.rawPage, RawChunkBytes: f.rawChunk, OutsideChunkBytes: f.outsideChunk, OutsideLeafRows: f.outsideRows, OutsideLeafInlineBytes: f.outsideLeafInline, OutsideTargetInlineBytes: f.targetInlineOutside, Data: data}, nil
}
func runRecordValueProof(args []string, verify bool) {
	f := flag.NewFlagSet("records value proof", flag.ExitOnError)
	dir := f.String("store", "./zeros3-data", "offline native store")
	gen := f.Uint64("gen", 0, "native generation")
	trusted := f.String("root-sha", "", "caller trusted Contents digest")
	var o RecordValueProofOptions
	f.Int64Var(&o.Offset, "offset", 0, "byte offset")
	f.Int64Var(&o.Length, "length", -1, "exact requested byte length")
	f.Int64Var(&o.MaxProofBytes, "max-proof-bytes", 0, "proof byte budget")
	f.Int64Var(&o.MaxResultBytes, "max-result-bytes", 0, "selected byte budget")
	f.IntVar(&o.MaxParts, "max-parts", 0, "proof node/chunk budget")
	receipt := f.Bool("receipt", false, "verify: print metadata receipt instead of raw selected bytes")
	av := recordsArgs(f, args)
	if len(av) != 2 {
		recordsFail(fmt.Errorf("provide collection or proof path and record key"))
	}
	limits, e := recValueProofLimits(o)
	recordsFail(e)
	var c [32]byte
	if *trusted != "" {
		x, e := hex.DecodeString(*trusted)
		if e != nil || len(x) != 32 {
			recordsFail(fmt.Errorf("invalid Contents digest"))
		}
		copy(c[:], x)
	}
	if verify {
		if *trusted == "" {
			recordsFail(fmt.Errorf("trusted -root-sha required"))
		}
		in := os.Stdin
		if av[0] != "-" {
			in, e = os.Open(av[0])
			recordsFail(e)
			defer in.Close()
		}
		raw, e := readAllLimited(in, limits.MaxProofBytes)
		recordsFail(e)
		p, e := VerifyRecordValueRangeProof(raw, c, av[1], o)
		recordsFail(e)
		if *receipt {
			recordsFail(ckShow(os.Stdout, p))
			return
		}
		n, e := os.Stdout.Write(p.Data)
		if e == nil && n != len(p.Data) {
			e = io.ErrShortWrite
		}
		recordsFail(e)
		return
	}
	recordsFail(func() error {
		if _, e := os.Stat(filepath.Join(*dir, "FORMAT.json")); e != nil {
			return e
		}
		lock, e := acquireStoreLock(*dir, false)
		if e != nil {
			return e
		}
		defer lock.release()
		s, e := OpenStoreShared(*dir)
		if e != nil {
			return e
		}
		defer s.Close()
		r, e := s.RecordsOpen(av[0], *gen)
		if e != nil {
			return e
		}
		defer r.Close()
		if *trusted != "" && r.root.Contents() != c {
			return fmt.Errorf("pinned Contents mismatch")
		}
		b, e := r.ProveValueRange(av[1], o)
		if e != nil {
			return e
		}
		n, e := os.Stdout.Write(b)
		if e == nil && n != len(b) {
			e = io.ErrShortWrite
		}
		return e
	}())
}
