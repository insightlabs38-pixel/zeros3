package main

func (r *VolumeReader) stockExtents3658(fn func(VolumeExtent) error) error {
	const window = 1 << 14 // blocks
	var cur VolumeExtent
	for b := uint64(0); ; {
		done := r.s.beginRead()
		at, ok, err := r.view.next(b)
		var rows []volRow
		if err == nil && ok {
			b = at/window*window + window
			rows, err = r.view.rows(at, b)
		}
		done()
		if err != nil {
			return err
		}
		for i := range rows {
			if rows[i].kind == volHole {
				continue
			}
			e := VolumeExtent{int64(rows[i].start) << r.root.geo.blockLog, int64(rows[i].n) << r.root.geo.blockLog, rows[i].kind == volZero}
			if cur.Len > 0 && cur.Off+cur.Len == e.Off && cur.Zero == e.Zero {
				cur.Len += e.Len
				continue
			}
			if cur.Len > 0 {
				if err := fn(cur); err != nil {
					return err
				}
			}
			cur = e
		}
		if !ok {
			break
		}
	}
	if cur.Len > 0 {
		return fn(cur)
	}
	return nil
}
