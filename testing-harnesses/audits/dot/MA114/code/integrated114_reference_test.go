package main

func collect114Reference(f *repCLFile, d *repCLclrSource, strict bool) ([]repCLBodyInfo, error) {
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
	cached := make(map[int64]int)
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
			if j, found := cached[int64(off)]; found {
				bi.Body = out[j].Body
				ok = !out[j].Opaque
			} else {
				var err error
				bi.Body, ok, err = repCLparseBodyAt(bodySource, int64(off), strict)
				if err != nil {
					return nil, err
				}
				cached[int64(off)] = len(out)
			}
		}
		bi.Opaque = !ok
		out = append(out, bi)
	}
	return out, nil
}

func marks114Reference(c *repCLCtx) []byte {
	f, h := c.F, c.HV
	marks := make([]byte, len(h.Blobs))
	conflict := make([]bool, len(h.Blobs))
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
				if marks[i] != repCLBlobOpaque && marks[i] != k {
					conflict[i] = true
				}
				marks[i] = k
			}
		}
	}
	for i, e := range h.Blobs {
		if marks[i] == repCLBlobOpaque {
			continue
		}
		sl, ok := repCLParseSig(marks[i], h.Blob[e.DataOff:e.DataOff+e.Len], true)
		if ok {
			for _, s := range sl {
				t, r, ok2 := repCLRowOf(repCLSetEmbType, s.Val)
				if !ok2 || t < 0 || r > f.Rows(t) {
					ok = false
					break
				}
			}
		}
		if !ok || conflict[i] {
			marks[i] = repCLBlobOpaque
		}
	}
	return marks
}
