package main
import("context";"fmt";"io";"math";"slices";"encoding/binary")
// ReadORCIntegerRowGroup conservatively verifies the complete selected integer
// DATA stream and its exact row-group index coordinate. It does not claim a
// compressed prefix skip or accept the float API's explicit trust shortcut.
func stockReadORCIntegerRowGroup4081(ctx context.Context, r io.ReaderAt, size int64, stripe, column, group int, lim ORCFloatGroupLimits) (out ORCIntegerGroup, err error) {
	fail := func(s string) (ORCIntegerGroup, error) {
		return ORCIntegerGroup{}, fmt.Errorf("ORC integer group: %s", s)
	}
	if lim.ReadBytes <= 0 || lim.DecodedBytes <= 0 || lim.Rows <= 0 || group < 0 || lim.TrustRowIndex {
		return fail("limits or unsupported trust mode")
	}
	d, e := ReadORCPhysicalDirectory(ctx, r, size, lim.MetadataBytes, lim.Entries)
	if e != nil {
		return out, e
	}
	if stripe < 0 || stripe >= len(d.Stripes) || column <= 0 || column >= len(d.TypeKinds) || !slices.Contains(d.RootChildren, uint64(column)) || d.TypeKinds[0] != 12 {
		return fail("flat root column")
	}
	width := 0
	switch d.TypeKinds[column] {
	case 2:
		width = 2
	case 3:
		width = 4
	case 4:
		width = 8
	default:
		return fail("not short/int/long")
	}
	s := d.Stripes[stripe]
	version := s.EncodingKinds[column]
	if version != 0 && version != 2 {
		return fail("not direct integer encoding")
	}
	if s.Rows == 0 || s.Rows > uint64(lim.Rows) || s.Rows > uint64(math.MaxInt-8) {
		return fail("stripe row bound")
	}
	stride := d.RowIndexStride
	if stride == 0 {
		stride = s.Rows
		if group != 0 {
			return fail("no row index")
		}
	}
	if uint64(group) >= 1+(s.Rows-1)/stride {
		return fail("row group")
	}
	first := uint64(group) * stride
	end := first + min(stride, s.Rows-first)
	var streams [7]*ORCPhysicalStream
	for i := range s.Streams {
		v := &s.Streams[i]
		if v.Column == uint64(column) && v.Kind <= 6 {
			if streams[v.Kind] != nil {
				return fail("duplicate column stream")
			}
			streams[v.Kind] = v
		}
	}
	for _, i := range []int{2, 3, 4, 5} {
		if streams[i] != nil {
			return fail("unexpected integer stream")
		}
	}
	x := &orcGroupRead{ctx: ctx, r: r, size: size, readMax: lim.ReadBytes, decodeMax: lim.DecodedBytes}
	var presence, encoded []byte
	var pg []orcGroupChunk
	if p := streams[0]; p != nil {
		encoded, pg, e = x.whole(*p, d.Compression, d.CompressionBlock)
		if e != nil {
			return out, e
		}
		want := (int(s.Rows) + 7) / 8
		if int64(want) > lim.DecodedBytes-x.decoded {
			return fail("presence bound")
		}
		presence, e = orcGroupByteRLE(encoded, want)
		if e != nil {
			return out, e
		}
		if e = x.add(len(presence)); e != nil {
			return out, e
		}
	}
	valid := func(i uint64) bool { return presence == nil || presence[i/8]&(1<<uint(7-i%8)) != 0 }
	var before, count, total uint64
	for i := uint64(0); i < s.Rows; i++ {
		if valid(i) {
			total++
			if i < first {
				before++
			} else if i < end {
				count++
			}
		}
	}
	if count > uint64(math.MaxInt/8) || count*8 > uint64(lim.DecodedBytes-x.decoded) {
		return fail("integer output bound")
	}
	vb := int((end - first + 7) / 8)
	if e = x.add(vb); e != nil {
		return out, e
	}
	if e = x.add(int(count) * 8); e != nil {
		return out, e
	}
	validity := make([]byte, vb)
	for i := first; i < end; i++ {
		if valid(i) {
			j := i - first
			validity[j/8] |= 1 << uint(7-j%8)
		}
	}
	var pos []uint64
	if d.RowIndexStride == 0 {
		if streams[6] != nil {
			return fail("unexpected row index")
		}
	} else {
		idx := streams[6]
		if idx == nil {
			return fail("missing row index")
		}
		b, _, e := x.whole(*idx, d.Compression, d.CompressionBlock)
		if e != nil {
			return out, e
		}
		n := int64(1 + (s.Rows-1)/stride)
		rows, e := orcGroupPositions(b, n)
		if e != nil {
			return out, e
		}
		if int64(len(rows)) != n {
			return fail("row index count")
		}
		pos = rows[group]
		if p := streams[0]; p != nil {
			off, n, e := orcGroupOffset(pos, d.Compression, pg, len(encoded), int(p.Length))
			if e != nil {
				return out, e
			}
			if len(pos) < n+2 || pos[n] > 130 || pos[n+1] != first%8 || int(first/8) < int(pos[n]) {
				return fail("presence position")
			}
			if e = orcGroupRLECount(encoded[:off], int(first/8)-int(pos[n])); e != nil {
				return out, e
			}
			pos = pos[n+2:]
		}
	}
	var raw []byte
	var dg []orcGroupChunk
	target, skip := 0, uint64(0)
	if p := streams[1]; p != nil {
		raw, dg, e = x.whole(*p, d.Compression, d.CompressionBlock)
		if e != nil {
			return out, e
		}
		if d.RowIndexStride != 0 {
			var n int
			target, n, e = orcGroupOffset(pos, d.Compression, dg, len(raw), int(p.Length))
			if e != nil {
				return out, e
			}
			if len(pos) != n+1 || pos[n] > 512 {
				return fail("integer row index shape")
			}
			skip = pos[n]
		}
	} else {
		if total != 0 {
			return fail("missing integer data")
		}
		if d.RowIndexStride != 0 {
			n := 2
			if d.Compression != 0 {
				n = 3
			}
			if len(pos) != n {
				return fail("empty data position")
			}
			for _, v := range pos {
				if v != 0 {
					return fail("empty data position")
				}
			}
		}
	}
	values := make([]byte, 0, int(count)*8)
	c := orcIntCursor{b: raw}
	var run [512]int64
	var rank uint64
	match := d.RowIndexStride == 0
	for c.p < len(raw) {
		if e = ctx.Err(); e != nil {
			return out, e
		}
		at := c.p
		n, e := c.run(version, &run)
		if e != nil {
			return out, e
		}
		if uint64(n) > total-rank {
			return fail("integer count")
		}
		if at == target && d.RowIndexStride != 0 {
			if rank+skip != before {
				return fail("integer row index rank")
			}
			match = true
		}
		for i := 0; i < n; i++ {
			v := run[i]
			if width == 2 && (v < math.MinInt16 || v > math.MaxInt16) || width == 4 && (v < math.MinInt32 || v > math.MaxInt32) {
				return fail("integer logical width")
			}
			if rank >= before && rank < before+count {
				values = binary.LittleEndian.AppendUint64(values, uint64(v))
			}
			rank++
		}
	}
	if target == len(raw) && skip == 0 && before == rank {
		match = true
	}
	if !match || rank != total || len(values) != int(count)*8 {
		return fail("integer terminal count or cursor")
	}
	if e = ctx.Err(); e != nil {
		return out, e
	}
	return ORCIntegerGroup{Stripe: stripe, Column: column, Group: group, FirstRow: int64(first), Rows: int64(end - first), LogicalWidth: width, Validity: validity, Values: values, MetadataRead: d.MetadataRead, DataRead: x.read, DataDecoded: x.decoded}, nil
}

