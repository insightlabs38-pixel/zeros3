from pathlib import Path
s=Path('tmp/control/zeros3.go').read_text()

def patch(src,a,b,edit):
 i=src.index(a);j=src.index(b,i+len(a))
 return src[:i]+edit(src[i:j])+src[j:]

def decode(x):
    i=x.index('\tfor i := range bufs')
    j=x.index('\t\tif got, err := w.Write',i)
    return x[:i]+'''	if cap(bufs[0]) < n0 {
		bufs[0] = make([]byte, n0)
	}
	if base != nil && cap(bufs[1]) < n0 {
		bufs[1] = make([]byte, n0)
	}
	if op.W != 1 && cap(bufs[2]) < n0 {
		bufs[2] = make([]byte, n0)
	}
	rbuf := bufs[0][:n0]
	for done := int64(0); done < op.Size; {
		n := min(chunk, op.Size-done)
		if _, err := io.ReadFull(res, rbuf[:n]); err != nil {
			return err
		}
		out := rbuf[:n]
		if op.W != 1 {
			out = bufs[2][:n]
			repMDunplane(out, rbuf[:n], op.W)
		}
		if base != nil {
			bbuf := bufs[1][:n]
			if _, err := io.ReadFull(base, bbuf); err != nil {
				return err
			}
			subtle.XORBytes(out, out, bbuf)
		}
'''+x[j:]
stream=patch(s,'func repMDapplyResidual(', 'func repMDunplane(', decode)

def encoder(x):
    x=x.replace('out          []byte','raw, out     []byte')
    x=x.replace('''		raw := make([]byte, int(n))''','''		if cap(r.raw) < int(n) {
			r.raw = make([]byte, n)
		}
		raw := r.raw[:n]''')
    x=x.replace('''			for i := range raw {
				raw[i] ^= base[i]
			}''','''			subtle.XORBytes(raw, raw, base)''')
    x=x.replace('''		r.out = repMDPlaneChunks(raw, r.width, r.elems)''','''		if r.width == 1 {
			r.out = raw
		} else {
			if cap(r.out) < int(n) {
				r.out = make([]byte, n)
			}
			r.out = r.out[:n]
			repMDplaneOne(r.out, raw, r.width)
		}''')
    return x
stream=patch(stream,'type repModelPlaneReader struct', 'func repModelHops(', encoder)
k=stream.index('func repMDPlaneChunks(')
stream=stream[:k]+'''// planeOne writes one already bounded chunk. Source and destination are distinct.
func repMDplaneOne(dst, src []byte, w int) {
	e := len(src) / w
	for p := 0; p < w; p++ {
		col := dst[p*e : (p+1)*e]
		for i := range col {
			col[i] = src[i*w+p]
		}
	}
}

'''+stream[k:]

def parser(x):
    x=x.replace('''	b := rep.Recipe''','''	return repMDreadModelRecipe(rep, true, true)
}

// Validate identical bytes even when no metadata needs to be retained.
func repMDreadModelRecipe(rep *repObject, keepOps, keepNames bool) (*repMDmodelRecipe, error) {
	b := rep.Recipe''',1)
    x=x.replace('''	r := &repMDmodelRecipe{Ops: make([]repMDmodelOp, 0, n)}''','''	r := &repMDmodelRecipe{}
	if keepOps {
		r.Ops = make([]repMDmodelOp, 0, n)
	}''')
    x=x.replace('		r.Ops = append(r.Ops, op)','		if keepOps {\n\t\t\tr.Ops = append(r.Ops, op)\n\t\t}',1)
    x=x.replace('''	for i := uint64(0); i < nn; i++ {''','''	if keepNames && nn > 0 {
		r.Names = make([]repMDmodelName, 0, nn)
	}
	for i := uint64(0); i < nn; i++ {''',1)
    return x.replace('		r.Names = append(r.Names, repMDmodelName{int(o), string(b[:l])})','		if keepNames {\n\t\t\tr.Names = append(r.Names, repMDmodelName{int(o), string(b[:l])})\n\t\t}')
meta=patch(s,'func repMDparseModelRecipe(', 'type repMDmodelDecoder', parser)
meta=meta.replace('_, err := repMDparseModelRecipe(c.Rep)','_, err := repMDreadModelRecipe(c.Rep, false, false)',1)
for a,b in [('func (repMDmodelDecoder) Decode(', 'func repMDmemberStream('),('func repMDReadModelRange(', 'func repMDreadMemberRange('),('func repModelHops(', 'func (b *repBuilder) modelBase(')]:
    meta=patch(meta,a,b,lambda x:x.replace('repMDparseModelRecipe(c.Rep)','repMDreadModelRecipe(c.Rep, true, false)',1))

for name,x in [('stream',stream),('metadata',meta)]:
    Path('tmp',name,'zeros3.go').write_text(x)

# Keep the same plane and base read spans and budget charges; fill the one output
# slice directly instead of allocating whole temporary operations or subranges.
a=s.index('func repMDReadModelRange('); b=s.index('// ---- Bounded streaming model analysis',a)
f=s[a:s.index('\tif c.decodeWork().metadata',a)]
f+='''
	return repMDreadModelRangeInto(c, off, n, nil)
}

func repMDreadModelRangeInto(c *repCall, off, n int64, out []byte) ([]byte, error) {
'''
i=s.index('\tif c.decodeWork().metadata',a); j=s.index('\tout := make([]byte, 0, n)',i)
f+=s[i:j]
f+='''	if out == nil {
		out = make([]byte, n)
	} else if int64(len(out)) != n {
		return nil, errRepMismatch
	}
	pos := int64(0)
	var scratch [2][]byte
	for i := range r.Ops {
		op := &r.Ops[i]
		lo, hi := max(off, pos), min(off+n, pos+op.Size)
		if lo < hi {
			if err := repMDreadOpInto(c, op, lo-pos, out[lo-off:hi-off], &scratch); err != nil {
				return nil, err
			}
		}
		pos += op.Size
	}
	return out, nil
}

func repMDreadMemberRangeInto(c *repCall, m int, off int64, dst []byte) error {
	mem := &c.Rep.Members[m]
	if mem.Role == repStored {
		got, err := c.env.Src.ReadAt(mem.SHA, dst, off)
		if got != len(dst) {
			if err == nil || err == io.EOF {
				err = errRepShort
			}
			return err
		}
		return nil
	}
	if len(mem.Frame.Prefix) != 0 || mem.Frame.Zeros != 0 {
		return errRepUnsupported
	}
	ch, err := c.child(m)
	if err != nil {
		return err
	}
	_, err = repMDreadModelRangeInto(ch, off, int64(len(dst)), dst)
	return err
}

func repMDreadOpInto(c *repCall, op *repMDmodelOp, off int64, dst []byte, scratch *[2][]byte) error {
	if op.Tag == repMDopCopy {
		return repMDreadMemberRangeInto(c, op.M, off, dst)
	}
	n := int64(len(dst))
	w, e := int64(op.W), int64(op.E)
	chunk := w * e
	for cs := off - off%chunk; cs < off+n; cs += chunk {
		cn := min(chunk, op.Size-cs)
		ne := cn / w
		lo, hi := max(off, cs), min(off+n, cs+cn)
		ea, eb := (lo-cs)/w, (hi-cs+w-1)/w
		elements := eb - ea
		start := cs + ea*w
		trim := lo - start
		out := dst[lo-off:hi-off]
		if cap(scratch[0]) < int(elements) {
			scratch[0] = make([]byte, elements)
		}
		pl := scratch[0][:elements]
		aligned := trim == 0 && int64(len(out)) == elements*w
		for p := int64(0); p < w; p++ {
			if err := repMDreadMemberRangeInto(c, op.Res, cs+p*ne+ea, pl); err != nil {
				return err
			}
			if aligned {
				for i, v := range pl {
					out[int64(i)*w+p] = v
				}
				continue
			}
			for i, v := range pl {
				at := int64(i)*w + p - trim
				if uint64(at) < uint64(len(out)) {
					out[at] = v
				}
			}
		}
		if op.Tag == repMDopXORPlanes {
			if cap(scratch[1]) < int(elements*w) {
				scratch[1] = make([]byte, elements*w)
			}
			base := scratch[1][:elements*w]
			if err := repMDreadMemberRangeInto(c, op.Base, start, base); err != nil {
				return err
			}
			subtle.XORBytes(out, out, base[trim:trim+int64(len(out))])
		}
	}
	return nil
}

'''
ranged=s[:a]+f+s[b:]
Path('tmp/range/zeros3.go').write_text(ranged)

def onnx_name(x):
    old='''			name := make([]byte, t.end-t.start)
			if err := repReadFullAt(r.src, name, t.start); err != nil {
				return err
			}
			span.name = string(name)'''
    new='''			if t.start >= r.base && t.end <= r.base+r.size {
				// The string owns its bytes before any refill of window.
				span.name = string(r.window[t.start-r.base : t.end-r.base])
			} else {
				name := make([]byte, t.end-t.start)
				if err := repReadFullAt(r.src, name, t.start); err != nil {
					return err
				}
				span.name = string(name)
			}'''
    assert old in x
    return x.replace(old,new)
layout=patch(s,'func (r *repONNXReader) tensor(', 'func repONNXLayout(', onnx_name)

def spans(x):
    x=x.replace('''		for _, seg := range f.Segments() {''','''		segments := f.Segments()
		spans = make([]repModelSpan, 0, len(segments))
		for _, seg := range segments {''',1)
    x=x.replace('s.shape = append([]uint64(nil), t.Dims...)','s.shape = t.Dims',1)
    a=x.index('''		default:
			for _, seg := range f.Segments() {'''); b=x.index('\n\t\t}',a)
    x=x[:a]+'''		default:
			// The parser already validated the name index and exact physical
			// partition. Construct the same spans without visiting a second
			// segments slice or looking each name up again.
			spans = make([]repModelSpan, 0, len(f.Tensors)+2)
			spans = append(spans, repModelSpan{begin: 0, end: 8, width: 1}, repModelSpan{begin: 8, end: f.DataStart, width: 1})
			for i := range f.Tensors {
				t := &f.Tensors[i]
				s := repModelSpan{begin: f.DataStart + t.Begin, end: f.DataStart + t.End, name: t.Name, format: "safetensors", dtype: t.DType, width: max(1, t.Bits/8)}
				if len(t.Shape) != 0 {
					s.shape = make([]uint64, len(t.Shape))
					for j, v := range t.Shape {
						s.shape[j] = uint64(v)
					}
				}
				spans = append(spans, s)
			}'''+x[b:]
    return x
layout=patch(layout,'func repModelLayout(', 'func repModelKey(', spans)
p=Path('tmp/layout/zeros3.go');p.parent.mkdir(parents=True,exist_ok=True);p.write_text(layout)
