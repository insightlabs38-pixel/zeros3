from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''func (d *repPQdecoder) readValues(cs *repPQcolState, k int) (repPQrecs, error) {
	r := repPQnewRecs(cs.spec)'''
n=o+'''
    if k >= 32 && r.fixed > 0 && cs.spec.Phys != repPQTBoolean && cs.spec.Phys != repPQTByteArr &&
      k <= 1<<20/r.fixed && int64(k) <= d.lim.MaxPage/int64(r.fixed) {
        for r.n < k {
            // Let next validate the first record and handle each group transition.
            rec, _, err := cs.v.next()
            if errors.Is(err, io.EOF) {
                return r, repPQrecipeErr("the value stream ends before the page does")
            }
            if err != nil {
                return r, err
            }
            r.add(rec)
            // Fixed-width non-boolean values need only a length check. Preserve a
            // short tail for next rather than consuming a partial record.
            take := min(k-r.n, (len(cs.v.grp)-cs.v.gp)/r.fixed)
            end := cs.v.gp + take*r.fixed
            r.buf = append(r.buf, cs.v.grp[cs.v.gp:end]...)
            cs.v.gp = end
            r.n += take
        }
        cs.vnext += uint64(k)
        return r, nil
    }
'''
assert s.count(o)==1
(p/'src'/'zeros3.go').write_text(s.replace(o,n,1))
