package main

func (w *VolumeWriter) stockClone3661(src *VolumeReader, parts []VolumeClone) error {
	defer w.s.beginOp()()
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.usable(); err != nil {
		return err
	}
	geo := w.view.geo
	if err := volCheckClones(parts, src.root, geo, w.size); err != nil {
		return err
	}
	for _, p := range parts {
		from, to, end := uint64(p.From)>>geo.blockLog, uint64(p.Off)>>geo.blockLog, geo.blocks(p.From+p.Len)
		for from < end {
			hi := min(from+1<<14, end)
			rows, err := src.view.rows(from, hi)
			if err != nil {
				return err
			}
			rows = append(rows, volRow{start: hi})
			for _, r := range rows {
				if r.start > from { // a hole
					if err := w.splice(volRow{start: to, n: r.start - from, kind: volHole}); err != nil {
						return err
					}
					to, from = to+r.start-from, r.start
				}
				if n := r.n; n > 0 {
					r.start = to
					if err := w.splice(r); err != nil {
						return err
					}
					to, from = to+n, from+n
				}
			}
		}
	}
	return w.flush() // from here on a capture knows the chunks by this writer
}
