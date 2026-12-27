package main
import("io")
func (t *exeTables) stockReadRegion2386(ri int, body io.ReaderAt, lo, hi int64, w io.Writer) error {
	r := t.regions[ri]
	if r.columns() {
		return t.readPcln(ri, body, lo, hi, w)
	}
	if !r.code {
		for a := lo; a < hi; {
			b := min(hi, a+1<<20)
			wlo, whi := a&^7, min(r.size, (b+7)&^7)
			buf := make([]byte, whi-wlo)
			if err := repReadFullAt(body, buf, r.off+wlo); err != nil {
				return err
			}
			t.restorePtrs(ri, buf, wlo, wlo, whi)
			if _, err := w.Write(buf[a-wlo : b-wlo]); err != nil {
				return err
			}
			a = b
		}
		return nil
	}
	rs := t.restart[ri]
	point := func(k int) int64 {
		if k >= len(rs) {
			return r.size
		}
		return min(int64(k)*exeBlock+int64(rs[k]), r.size)
	}
	k := int(lo / exeBlock)
	for k > 0 && point(k) > lo {
		k--
	}
	for k < len(rs) && point(k) < hi {
		p, q := point(k), point(k+1)
		for q < hi && q-p < 1<<20 && k+1 < len(rs) { // decode up to 1 MiB of blocks per window
			k++
			q = point(k + 1)
		}
		base := max(0, p-exeLookBack)
		buf := make([]byte, q-base)
		if err := repReadFullAt(body, buf, r.off+base); err != nil {
			return err
		}
		if err := t.exeRestore(ri, buf, base, p, q); err != nil {
			return err
		}
		a, b := max(lo, p), min(hi, q)
		if a < b {
			if _, err := w.Write(buf[a-base : b-base]); err != nil {
				return err
			}
		}
		k++
	}
	return nil
}
func stockExeReadRange2386(c *repCall, off, n int64, w io.Writer) error {
	t, body, err := exeLoad(c)
	if err != nil {
		return err
	}
	end := off + n
	copyRaw := func(a, b int64) error {
		for a < b {
			k := min(b-a, 1<<20)
			buf := make([]byte, k)
			if err := repReadFullAt(body, buf, a); err != nil {
				return err
			}
			if _, err := w.Write(buf); err != nil {
				return err
			}
			a += k
		}
		return nil
	}
	pos := off
	for ri, r := range t.regions {
		if r.off+r.size <= pos {
			continue
		}
		if r.off >= end {
			break
		}
		if pos < r.off {
			if err := copyRaw(pos, r.off); err != nil {
				return err
			}
			pos = r.off
		}
		lo, hi := pos-r.off, min(end, r.off+r.size)-r.off
		if err := t.stockReadRegion2386(ri, body, lo, hi, w); err != nil {
			return err
		}
		pos = r.off + hi
	}
	return copyRaw(pos, end)
}
