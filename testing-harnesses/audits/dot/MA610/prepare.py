import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='4f6eedd2894e25422020523b863e91024182d88e646538e6b590d76ccccb9131'
s=s.decode()
a=s.index('// usageDelta advances the cached counts')
helper='''// usageGoneZero permits a cutoff only for previously counted, ordinary packs
// whose old contribution was identically zero. A dictionary record can be
// omitted by the usage walk, so a zero tally alone does not cover it.
func usageGoneZero(c *usageCache, st *packState) bool {
	if len(st.gone) < len(c.st.gone) || len(c.counts) != len(c.st.packs) {
		return false
	}
	for w, after := range st.gone {
		var before uint64
		if w < len(c.st.gone) {
			before = c.st.gone[w]
		}
		if before &^ after != 0 {
			return false // an old gone slot is visible again
		}
		for added := after &^ before; added != 0; added &= added - 1 {
			i := w*64 + bits.TrailingZeros64(added)
			if i >= len(c.st.packs) || c.st.packs[i].dicts != 0 || c.counts[i] != (usageCount{}) {
				return false
			}
		}
	}
	return true
}

'''
s=s[:a]+helper+s[a:]
old=' || !slices.Equal(st.gone, c.st.gone) {'
new=' || !slices.Equal(st.gone, c.st.gone) && !usageGoneZero(c, st) {'
assert s.count(old)==1
s=s.replace(old,new)
old='// which records every digest whose count crossed zero (as a parity set). Any retirement, pack-table change, new'
new='// which records every digest whose count crossed zero (as a parity set). Except for a proven zero-contribution\n// ordinary retirement, a retirement, pack-table change, new'
assert s.count(old)==1
s=s.replace(old,new)
pathlib.Path(sys.argv[2]).write_text(s)
