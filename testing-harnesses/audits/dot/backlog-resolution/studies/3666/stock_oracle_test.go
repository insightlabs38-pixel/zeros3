package main
import("encoding/binary";"io")
func repPQOpenStock3663(r io.ReaderAt, size int64, lim repPQLimits) (*repPQFile, error) {
	lim = lim.norm()
	if size < 12 {
		return nil, repPQcorrupt("%d bytes is too short for a Parquet file", size)
	}
	var head [4]byte
	if err := repPQreadFull(r, head[:], 0); err != nil {
		return nil, err
	}
	var tail [8]byte
	if err := repPQreadFull(r, tail[:], size-8); err != nil {
		return nil, err
	}
	if string(tail[4:]) == "PARE" || string(head[:]) == "PARE" {
		return nil, repPQunsupported("encrypted footer (PARE)")
	}
	if string(head[:]) != "PAR1" || string(tail[4:]) != "PAR1" {
		return nil, repPQcorrupt("bad PAR1 magic")
	}
	fl := int64(binary.LittleEndian.Uint32(tail[:4]))
	if fl == 0 || fl > size-12 {
		return nil, repPQcorrupt("footer length %d in a %d byte file", fl, size)
	}
	if fl > lim.MaxFooter {
		return nil, repPQlimitErr("footer of %d bytes", fl)
	}
	raw := make([]byte, fl)
	if err := repPQreadFull(r, raw, size-8-fl); err != nil {
		return nil, err
	}
	f := &repPQFile{Size: size, FooterOff: size - 8 - fl, FooterLen: int(fl), Raw: raw, lim: lim}
	if err := f.parseMetaStock3663(raw); err != nil {
		return nil, err
	}
	if err := f.validate(); err != nil {
		return nil, err
	}
	return f, nil
}

func repPQparseColumnMetaStock3663(r *repTCReader, c *repPQChunk) error {
	return r.Struct(func(id int16, t repTCType) error {
		var err error
		switch {
		case id == 2 && t == repTCList:
			et, n, err := r.ListHeader()
			if err != nil {
				return err
			}
			if et != repTCI32 || n > 64 {
				return repPQcorrupt("encodings list")
			}
			for i := 0; i < n; i++ {
				v, err := r.I32()
				if err != nil {
					return err
				}
				c.Encodings = append(c.Encodings, v)
			}
			return nil
		case id == 4 && t == repTCI32:
			var v int32
			v, err = r.I32()
			c.Codec = int(v)
		case id == 5 && t == repTCI64:
			c.NumValues, err = r.I64()
		case id == 6 && t == repTCI64:
			c.TotalUnc, err = r.I64()
		case id == 7 && t == repTCI64:
			c.TotalComp, err = r.I64()
		case id == 9 && t == repTCI64:
			c.DataOff, err = r.I64()
		case id == 11 && t == repTCI64:
			c.DictOff, err = r.I64()
		case id == 12 && t == repTCStruct:
			c.HasStats = true
			err = r.Skip(t)
		case id == 13 && t == repTCList:
			c.HasEncStats = true
			err = r.Skip(t)
		case id == 14 && t == repTCI64:
			c.Bloom[0], err = r.I64()
		case id == 15 && t == repTCI32:
			var v int32
			v, err = r.I32()
			c.Bloom[1] = int64(v)
		case id == 16 && t == repTCStruct:
			c.HasSizeStats = true
			err = r.Skip(t)
		default:
			err = r.Skip(t)
		}
		return err
	})
}

func repPQparseChunkStock3663(r *repTCReader) (repPQChunk, error) {
	c := repPQChunk{DictOff: -1, DataOff: -1, ColIdx: [2]int64{-1, -1}, OffIdx: [2]int64{-1, -1}, Bloom: [2]int64{-1, -1}}
	err := r.Struct(func(id int16, t repTCType) error {
		var err error
		switch {
		case id == 1 && t == repTCBinary:
			var b []byte
			b, err = r.Binary()
			c.FilePath = string(b)
		case id == 3 && t == repTCStruct:
			err = repPQparseColumnMetaStock3663(r, &c)
		case id == 4 && t == repTCI64:
			c.OffIdx[0], err = r.I64()
		case id == 5 && t == repTCI32:
			var v int32
			v, err = r.I32()
			c.OffIdx[1] = int64(v)
		case id == 6 && t == repTCI64:
			c.ColIdx[0], err = r.I64()
		case id == 7 && t == repTCI32:
			var v int32
			v, err = r.I32()
			c.ColIdx[1] = int64(v)
		case id == 8 || id == 9:
			err = repPQunsupported("encrypted column chunk")
		default:
			err = r.Skip(t)
		}
		return err
	})
	return c, err
}

func (f *repPQFile) parseRowGroupStock3663(r *repTCReader, idx int) (repPQRowGroup, error) {
	rg := repPQRowGroup{}
	err := r.Struct(func(id int16, t repTCType) error {
		switch {
		case id == 1 && t == repTCList:
			et, n, err := r.ListHeader()
			if err != nil {
				return err
			}
			if et != repTCStruct {
				return repPQcorrupt("columns is not a list of structs")
			}
			if n > f.lim.MaxColumns {
				return repPQlimitErr("%d chunks in a row group", n)
			}
			rg.Chunks = make([]repPQChunk, 0, min(n, 256))
			for i := 0; i < n; i++ {
				c, err := repPQparseChunkStock3663(r)
				if err != nil {
					return err
				}
				c.RG, c.Col = idx, i
				rg.Chunks = append(rg.Chunks, c)
			}
			return nil
		case id == 3 && t == repTCI64:
			v, err := r.I64()
			rg.NumRows = v
			return err
		}
		return r.Skip(t)
	})
	return rg, err
}

func (f *repPQFile) parseMetaStock3663(raw []byte) error {
	r := repTCNewReader(raw, f.lim.Thrift)
	var elems []repPQschemaElem
	err := r.Struct(func(id int16, t repTCType) error {
		switch {
		case id == 1 && t == repTCI32:
			v, err := r.I32()
			f.Version = v
			return err
		case id == 2 && t == repTCList:
			et, n, err := r.ListHeader()
			if err != nil {
				return err
			}
			if et != repTCStruct {
				return repPQcorrupt("schema is not a list of structs")
			}
			if n > f.lim.MaxColumns*2+1 {
				return repPQlimitErr("%d schema elements", n)
			}
			elems = make([]repPQschemaElem, 0, min(n, 1024))
			for i := 0; i < n; i++ {
				e, err := repPQparseSchemaElem(r)
				if err != nil {
					return err
				}
				elems = append(elems, e)
			}
			return nil
		case id == 3 && t == repTCI64:
			v, err := r.I64()
			f.NumRows = v
			return err
		case id == 4 && t == repTCList:
			et, n, err := r.ListHeader()
			if err != nil {
				return err
			}
			if et != repTCStruct {
				return repPQcorrupt("row_groups is not a list of structs")
			}
			if n > f.lim.MaxRowGroups {
				return repPQlimitErr("%d row groups", n)
			}
			f.RowGroups = make([]repPQRowGroup, 0, min(n, 1024))
			for i := 0; i < n; i++ {
				rg, err := f.parseRowGroupStock3663(r, i)
				if err != nil {
					return err
				}
				f.RowGroups = append(f.RowGroups, rg)
			}
			return nil
		case id == 5 && t == repTCList:
			et, n, err := r.ListHeader()
			if err != nil {
				return err
			}
			f.KVCount = n
			for i := 0; i < n; i++ {
				if err := r.Skip(et); err != nil {
					return err
				}
			}
			return nil
		case id == 6 && t == repTCBinary:
			b, err := r.Binary()
			f.CreatedBy = string(b)
			return err
		}
		return r.Skip(t)
	})
	if err != nil {
		return repPQwrapTC(err)
	}
	if r.Remaining() != 0 {
		return repPQcorrupt("%d bytes after the FileMetaData struct", r.Remaining())
	}
	return f.buildColumns(elems)
}
