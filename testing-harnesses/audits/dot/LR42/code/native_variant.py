from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
base=s
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)

# Factor the native exact gzip range engine into a DEFLATE-range core.
r('''	units []gzUnit
	bits  []int64''','''	units  []gzUnit
	inline [][]byte // ZIP units already live in the verified table
	bits   []int64''')
start=s.index('\tnb, nu := len(sk.Blocks), len(sk.Units)',s.index('func newGzSeek('))
end=s.index('\tvar stored []int',start)
s=s[:start]+'''	if int64(len(g.header))+int64(sk.StreamLen)+8 != c.Rep.Size {
		return nil, repCorrupt("gzip seek index does not match the skeleton")
	}
	z, err := newDFSeekLayout(sk, repSeekSums(g.seek), c.Rep.Members[g.nTable].Size)
	if err != nil {
		return nil, err
	}
	z.g, z.units = g, units
	z.rs = make([]int64, len(z.bits))
	for k, b := range z.bits {
		z.rs[k] = int64(len(g.header)) + b/8 + 1
	}
	z.cost += int64(len(skel))
	return z, nil
}

func newDFSeekLayout(sk *repIRSkeleton, bits []int64, plain int64) (*gzSeek, error) {
	nb, nu := len(sk.Blocks), len(sk.Units)
	if len(bits) != nu {
		return nil, repCorrupt("DEFLATE seek index does not match the skeleton")
	}
	z := &gzSeek{sk: sk, bits: bits, btok: make([]int, nb+1), bpos: make([]int64, nb),
		upos: make([]int64, nu), utok: make([]int, nu), plain: plain}
'''+s[end:]
r('''	z.rs = make([]int64, nu)
	for k, b := range z.bits {
		z.rs[k] = int64(len(g.header)) + b/8 + 1
	}
	z.cost = int64(len(skel)) + 64*int64(nb) + 72*int64(nu) + 4096''','''	z.cost = 64*int64(nb) + 72*int64(nu) + 4096''')
r('''	buckets := repIRBucketReplay()
	pw.narrow = buckets && b-a <= 64<<10
	tk := &gzTokens{z: z, c: c, pw: pw, tr: tr, buckets: buckets}''','''	buckets := repIRBucketReplay()
	pw.narrow = buckets && b-a <= 64<<10
	return z.deflateWith(c, pw, buckets, a, b, w)
}

func (z *gzSeek) deflateWith(c *repCall, pw *repPlainWin, buckets bool, a, b int64, w io.Writer) error {
	tr := pw.tr
	var err error
	tk := &gzTokens{z: z, c: c, pw: pw, tr: tr, buckets: buckets}''')
r('''	data, err := g.z.units[k].bytes(g.c)
	if err != nil {
		return nil, err
	}
	rel := int(start - wbase)''','''	var data []byte
	if g.z.inline != nil {
		data = g.z.inline[k]
	} else {
		data, err = g.z.units[k].bytes(g.c)
		if err != nil {
			return nil, err
		}
	}
	rel := int(start - wbase)''')
r('if k > 0 && z.bits[k] < z.bits[k-1] || z.bits[k] > 8*int64(sk.StreamLen) {','if z.bits[k] < 0 || k > 0 && z.bits[k] < z.bits[k-1] || z.bits[k] > 8*int64(sk.StreamLen) {')
# Encode a separate, opt-in lab archive representation, not a change to stock output.
r('''	zipMaxTable   = 256 << 20
)''','''	zipMaxTable   = 256 << 20
	zipSeekRecipe = 'S'
)''')
r('''	skel            []byte
	units           [][]byte
}

type zipEntry''','''	skel            []byte
	units           [][]byte
	seek            *gzSeek
}

type zipEntry''')
r('''	var table []byte
	var segs int64
	var cur, plain int64
	raw := func''','''	var table []byte
	var segs int64
	var cur, plain int64
	seekMode := os.Getenv("ZEROS3_ZIP_SEEK_LAB")
	withSeek := seekMode == "predict" || seekMode == "explicit"
	raw := func''')
r('''		skel       []byte
		units      [][]byte
		ok, stored bool''','''		skel       []byte
		units      [][]byte
		seek       []byte
		ok, stored bool''')
r('''st, _, err := repIREncodeStream(bytes.NewReader(buf), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, sink)''','''st, _, err := repIREncodeStream(bytes.NewReader(buf), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1, ExplicitDynamic: seekMode == "explicit"}, sink)''')
r('''				j.plain, j.skel, j.units, j.ok = sink.plain, st.Skeleton, sink.units, true''','''				j.plain, j.skel, j.units, j.ok = sink.plain, st.Skeleton, sink.units, true
				if withSeek && st.Units > 0 {
					j.seek = st.RangeIndexData
				}''')
r('''				for _, u := range j.units {
					table = append(binary.AppendUvarint(table, uint64(len(u))), u...)
				}
			}
			segs++''','''				for _, u := range j.units {
					table = append(binary.AppendUvarint(table, uint64(len(u))), u...)
				}
				if withSeek {
					table = append(binary.AppendUvarint(table, uint64(len(j.seek))), j.seek...)
				}
			}
			segs++''')
r('''			j.plain, j.units = nil, nil
			if len(table) > zipMaxTable''','''			j.plain, j.units, j.seek = nil, nil, nil
			if len(table) > zipMaxTable''')
r('''	out := &repObject{Kind: repKindZip, Size: size, Members: append(members, body), Recipe: binary.AppendUvarint(nil, uint64(len(members)))}''','''	recipe := binary.AppendUvarint(nil, uint64(len(members)))
	if withSeek {
		recipe = append(recipe, zipSeekRecipe)
	}
	out := &repObject{Kind: repKindZip, Size: size, Members: append(members, body), Recipe: recipe}''')
r('''	nt, k := binary.Uvarint(r)
	if k != len(r) || nt < 1 || nt+1 != uint64(len(c.Rep.Members)) || c.Rep.Members[nt].Role != repBody {
		return nil, repCorrupt("zip recipe members")
	}''','''	nt, k := binary.Uvarint(r)
	withSeek := k > 0 && k+1 == len(r) && r[k] == zipSeekRecipe
	if (!withSeek && k != len(r)) || nt < 1 || nt+1 != uint64(len(c.Rep.Members)) || c.Rep.Members[nt].Role != repBody {
		return nil, repCorrupt("zip recipe members")
	}''')
r('''				s.units, t = append(s.units, t[:l]), t[l:]
			}
		default:
			return nil, bad("segment type")''','''				s.units, t = append(s.units, t[:l]), t[l:]
			}
			if withSeek {
				l, ok := uv()
				if !ok || l > int64(len(t)) || l == 0 && nu != 0 {
					return nil, bad("seek index length")
				}
				if l > 0 {
					ix, err := repIRParseRangeIndex(t[:l], int(nu))
					if err != nil || sk.Codec != repIRPred || nu == 0 {
						return nil, bad("seek index")
					}
					s.seek, err = newDFSeekLayout(sk, ix.UnitBits, pl)
					if err != nil {
						return nil, err
					}
					s.seek.inline = s.units
					cost += s.seek.cost + l
				}
				t = t[l:]
			}
		default:
			return nil, bad("segment type")''')
# Mandatory whole decoder verifies every tagged offset. Non-indexed records keep stock decoding.
r('''	cw := &repClip{w: w, a: lo, b: hi}
	units := func''','''	if zipWantSeek(s, lo, hi) {
		tr := &repCodecTrace{}
		pw := &repPlainWin{body: io.NewSectionReader(plain, s.plain, s.plainLen), size: s.plainLen, tr: tr,
			narrow: os.Getenv("ZEROS3_ZIP_SEEK_AHEAD_LAB") != "1"}
		return s.seek.deflateWith(nil, pw, repIRBucketReplay(), lo, hi, w)
	}
	cw := &repClip{w: w, a: lo, b: hi}
	units := func''')
r('''	err := repIRReconstructStream(cw, s.skel, units, io.NewSectionReader(plain, s.plain, s.plainLen), repIRStreamDecodeOptions{Workers: 1})''','''	opt := repIRStreamDecodeOptions{Workers: 1}
	if s.seek != nil {
		opt.UnitBits = s.seek.bits
	}
	err := repIRReconstructStream(cw, s.skel, units, io.NewSectionReader(plain, s.plain, s.plainLen), opt)''')
r('''// zipAhead serves a ZIP's plaintext slices from a read-ahead window over the body (safe for concurrent entries).''','''func zipWantSeek(s *zipSeg, lo, hi int64) bool {
	return s.seek != nil && s.plainLen >= 256<<10 && hi > lo && hi-lo <= 128<<10 && (lo > 0 || hi < s.outLen)
}

// zipAhead serves a ZIP's plaintext slices from a read-ahead window over the body (safe for concurrent entries).''')
r('''		s := &segs[k]
		return zipWrite(s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)''','''		s := &segs[k]
		lo, hi := max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out
		if zipWantSeek(s, lo, hi) {
			return zipWrite(s, body, lo, hi, w)
		}
		return zipWrite(s, plain, lo, hi, w)
	}
	workers := min(runtime.GOMAXPROCS(0), 4)''')
out=Path(sys.argv[2]);out.write_text(s)
