package main

func collect114Advanced(f *repCLFile, d *repCLclrSource, strict bool) ([]repCLBodyInfo, error) {
	bodySource := &repCLclrSource{r: d.r, size: d.size, lo: -1, bodyWork: d.bodyWork, bodyRefs: d.bodyRefs}
	defer func() { d.bodyWork = bodySource.bodyWork; d.bodyRefs = bodySource.bodyRefs }()
	count := 0
	for r := uint32(1); r <= f.Rows(repCLTMethodDef); r++ {
		rva := d.col(f, repCLTMethodDef, r, 0)
		if d.err != nil {
			return nil, d.err
		}
		if rva != 0 {
			count++
			if count > 1<<18 {
				return nil, repCLlimit("body metadata")
			}
		}
	}
	out := make([]repCLBodyInfo, 0, count)
	// On the monotone lane every earlier mapped positive offset is retained in
	// Body.Off, including parsed-but-opaque bodies. Unmapped rows keep zero.
	var cached map[int64]int
	if f.Size != d.size || f.Size != int64(int(f.Size)) {
		cached = make(map[int64]int)
	}
	for _, sec := range f.Secs {
		if sec.RawSize != 0 && sec.RawOff == 0 && cached == nil {
			cached = make(map[int64]int)
		}
	}
	var lastOff int64
	last := -1
	for r := uint32(1); r <= f.Rows(repCLTMethodDef); r++ {
		rva := d.col(f, repCLTMethodDef, r, 0)
		if d.err != nil {
			return nil, d.err
		}
		if rva == 0 {
			continue
		}
		bi := repCLBodyInfo{Row: r}
		off, _, ok := f.RVAToOff(rva)
		if ok {
			o := int64(off)
			if cached == nil && last >= 0 && o < lastOff {
				cached = make(map[int64]int, len(out))
				for i := range out {
					if p := out[i].Body.Off; p > 0 {
						if _, seen := cached[p]; !seen {
							cached[p] = i
						}
					}
				}
			}
			j := -1
			if cached == nil {
				if o == lastOff {
					j = last
				}
			} else if ix, found := cached[o]; found {
				j = ix
			}
			if j >= 0 {
				bi.Body = out[j].Body
				ok = !out[j].Opaque
			} else {
				var err error
				bi.Body, ok, err = repCLparseBodyAt(bodySource, int64(off), strict)
				if err != nil {
					return nil, err
				}
				if cached != nil {
					cached[o] = len(out)
				}
				lastOff, last = o, len(out)
			}
		}
		bi.Opaque = !ok
		out = append(out, bi)
	}
	return out, nil
}

func marks114Advanced(c *repCLCtx, mode int) []byte {
	f, h := c.F, c.HV
	marks := make([]byte, len(h.Blobs))
	var conflict []bool
	if mode&2 == 0 {
		conflict = make([]bool, len(h.Blobs))
	}
	var small [24]repCLSigSlot
	buf := small[:0]
	for t := 0; t < repCLNumTables; t++ {
		for ci, cd := range repCLschema[t] {
			if cd.K != repCLKBlob || cd.Sig == repCLSigNone {
				continue
			}
			for r := uint32(1); r <= f.Rows(t); r++ {
				off := c.col(t, r, ci)
				i, ok := h.BlobAt.get(off)
				if !ok {
					continue
				}
				e := h.Blobs[i]
				k := repCLKindOf(cd.Sig, h.Blob[e.DataOff:e.DataOff+e.Len])
				if k == repCLBlobOpaque {
					continue
				}
				if conflict != nil {
					if marks[i] != repCLBlobOpaque && marks[i] != k {
						conflict[i] = true
					}
					marks[i] = k
				} else {
					old := marks[i] & 0x7f
					flag := marks[i] & 0x80
					if old != repCLBlobOpaque && old != k {
						flag = 0x80
					}
					marks[i] = k | flag
				}
			}
		}
	}
	for i, e := range h.Blobs {
		if marks[i] == repCLBlobOpaque {
			continue
		}
		k := marks[i] & 0x7f
		bad := marks[i]&0x80 != 0 || conflict != nil && conflict[i]
		var sl []repCLSigSlot
		var ok bool
		if mode&1 != 0 {
			sl, _, ok = markSig114(k, h.Blob[e.DataOff:e.DataOff+e.Len], true, false, buf)
		} else {
			sl, ok = repCLParseSig(k, h.Blob[e.DataOff:e.DataOff+e.Len], true)
		}
		if ok {
			for _, s := range sl {
				t, r, ok2 := repCLRowOf(repCLSetEmbType, s.Val)
				if !ok2 || t < 0 || r > f.Rows(t) {
					ok = false
					break
				}
			}
		}
		if !ok || bad {
			marks[i] = repCLBlobOpaque
		}
	}
	return marks
}

func markSig114(kind byte, b []byte, strict, countOnly bool, buf []repCLSigSlot) ([]repCLSigSlot, int, bool) {
	s := &repCLsigp{b: b, strict: strict, countOnly: countOnly, slots: buf}
	switch kind {
	case repCLBlobMethod:
		s.method()
	case repCLBlobField:
		if s.byte() != 0x06 {
			return nil, 0, false
		}
		s.customMods()
		s.typ()
	case repCLBlobLocal:
		if s.byte() != 0x07 {
			return nil, 0, false
		}
		for i, n := 0, s.count(); i < n && !s.bad; i++ {
			for !s.bad {
				c := s.peek()
				if c == 0x1f || c == 0x20 {
					s.p++
					s.typeRef()
				} else if c == 0x45 {
					s.p++
				} else {
					break
				}
			}
			if s.peek() == 0x10 {
				s.p++
			}
			if s.peek() == 0x16 {
				s.p++
			} else {
				s.typ()
			}
		}
	case repCLBlobProp:
		if c := s.byte(); c&0x0f != 0x08 {
			return nil, 0, false
		}
		n := s.count()
		s.param(false)
		for i := 0; i < n && !s.bad; i++ {
			s.param(false)
		}
	case repCLBlobType:
		s.typ()
	case repCLBlobInst:
		if s.byte() != 0x0a {
			return nil, 0, false
		}
		n := s.count()
		if n == 0 {
			return nil, 0, false
		}
		for i := 0; i < n && !s.bad; i++ {
			s.typ()
		}
	default:
		return nil, 0, false
	}
	if s.bad || s.p != len(b) {
		return nil, 0, false
	}
	return s.slots, s.countRefs, true
}
