package main

import (
	"encoding/binary"
	"io"
	"slices"
)

func tableReadPositionsStock5051(r io.ReaderAt, size int64, of func(path string) bool) ([]tablePosition, error) {
	f, err := repPQOpen(r, size, repStructuredParquetLimits())
	if err != nil {
		return nil, err
	}
	fp, ps := -1, -1
	for i, c := range f.Columns {
		if len(c.Path) == 1 && c.Path[0] == "file_path" && c.Phys == repPQTByteArr {
			fp = i
		}
		if len(c.Path) == 1 && c.Path[0] == "pos" && c.Phys == repPQTInt64 {
			ps = i
		}
	}
	if fp < 0 || ps < 0 {
		return nil, tableErr("a position delete file has the columns file_path and pos")
	}
	var out []tablePosition
	for g := range f.RowGroups {
		var cols [2]*pqFlat
		for k, i := range []int{fp, ps} {
			if cols[k], err = pqDecodeFlat(r, f, &f.RowGroups[g].Chunks[i]); err != nil {
				return nil, err
			}
			if cols[k].defs != nil && slices.ContainsFunc(cols[k].defs, func(d uint8) bool { return int(d) != cols[k].spec.MaxDef }) {
				return nil, tableErr("a position delete file with nulls")
			}
		}
		if cols[0].rows != cols[1].rows {
			return nil, errPQDamaged
		}
		last, keep := "", false
		for i := range cols[0].rows {
			b := cols[0].vals.at(i)[4:]
			if string(b) != last || i == 0 {
				last = string(b)
				keep = of == nil || of(last)
			}
			if keep {
				out = append(out, tablePosition{last, int64(binary.LittleEndian.Uint64(cols[1].vals.at(i)))})
			}
		}
	}
	return out, nil
}
