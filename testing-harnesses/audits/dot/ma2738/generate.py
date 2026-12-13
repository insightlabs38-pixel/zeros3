from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='type packState struct {\n\tpacks  []packInfo'
assert s.count(x)==1
s=s.replace(x,'''type packState struct {
	packIDs *packIDPrefix
	packs   []packInfo''')
a=s.index('func (st *packState) withPackF(')
i=s.index('\n\tif len(st.packs) >= packIdxMask',a)
old=s[a:i]
assert old.count('if p.id == info.id && p.tier == info.tier && !st.isGone(uint32(i))')==1
header=old.split('\n')[0]
new=header+'''
	prefix := st.packIDs
	if packIDAlreadyPresent(st, prefix, info) {
		return st, nil
	}
	// Do not build or refresh on an identity hit: the current snapshot
	// would not retain the new filter anyway.
	if len(st.packs) >= packIDMinPacks && (prefix == nil || len(st.packs)-prefix.rows >= max(packIDMinTail, len(st.packs)/128)) {
		prefix = newPackIDPrefix(st.packs)
	}'''
s=s[:a]+new+s[i:]
# Propagate only through paths that keep the same immutable pack prefix;
# all omitted constructors have nil and fall back to the exact full scan.
for x,y in [
 ('&packState{packs: append(packs, info),','&packState{packIDs: prefix, packs: append(packs, info),'),
 ('&packState{packs: st.packs, levels: slices.Clone','&packState{packIDs: st.packIDs, packs: st.packs, levels: slices.Clone'),
 ('&packState{packs: slices.Clip(st.packs),','&packState{packIDs: st.packIDs, packs: slices.Clip(st.packs),'),
 ('&packState{packs: packs, bad: cur.bad,','&packState{packIDs: cur.packIDs, packs: packs, bad: cur.bad,'),
]:
 assert s.count(x)>0,x
 s=s.replace(x,y)
x='''	packs := slices.Clone(st.packs)
	packs[idx] = info
	s.packSt.Store(&packState{packs: packs, levels: st.levels, bad: st.bad, clash: st.clash, gone: st.gone})'''
y='''	packs := slices.Clone(st.packs)
	packs[idx] = info
	prefix := st.packIDs
	if prefix != nil && idx < prefix.rows {
		// A segment seal changes the registered ID in this slot.
		prefix = nil
	}
	s.packSt.Store(&packState{packIDs: prefix, packs: packs, levels: st.levels, bad: st.bad, clash: st.clash, gone: st.gone})'''
assert s.count(x)==1
s=s.replace(x,y)
a=s.index('// withPackF is withPack')
helper='''// A pack ID filter is an immutable negative hint over a known snapshot
// prefix. Hits still do exact tier/ID and retirement checks. Appends
// check the unfiltered suffix; replacement inside the prefix drops it.
type packIDPrefix struct {
	rows int
	bits []uint64
	mask uint64
}

const packIDMinPacks = 2048
const packIDMinTail = 256

func packIDHint(id string, t tier) uint64 {
	h := uint64(t) + 0x9e3779b97f4a7c15
	if len(id) >= 16 {
		h ^= binary.LittleEndian.Uint64([]byte(id[:8]))
		h ^= bits.RotateLeft64(binary.LittleEndian.Uint64([]byte(id[len(id)-8:])), 37)
	} else {
		for i := range len(id) {
			h = (h ^ uint64(id[i])) * 1099511628211
		}
	}
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	return h ^ (h >> 31)
}

func newPackIDPrefix(p []packInfo) *packIDPrefix {
	// At most 2 MiB; a saturated filter only costs more exact scans.
	n := 1 << bits.Len(uint(min(max(len(p)*8, 64), (1<<24)-1)-1))
	f := &packIDPrefix{rows:len(p),bits:make([]uint64,n/64),mask:uint64(n-1)}
	for _,item:=range p {
		h:=packIDHint(item.id,item.tier); step:=(h>>32)|1
		for range 3 {
			z:=h&f.mask
			f.bits[z>>6] |= 1 << (z&63)
			h+=step
		}
	}
	return f
}
func (f *packIDPrefix) maybe(id string,t tier) bool {
	h:=packIDHint(id,t); step:=(h>>32)|1
	for range 3 {
		z:=h&f.mask
		if f.bits[z>>6]&(1<<(z&63))==0{return false}
		h+=step
	}
	return true
}
func packIDAlreadyPresent(st *packState, f *packIDPrefix, info packInfo) bool {
	start:=0
	if f!=nil && !f.maybe(info.id,info.tier) {
		start=f.rows
	}
	for i,p:=range st.packs[start:] {
		if p.id==info.id && p.tier==info.tier && !st.isGone(uint32(start+i)) {
			return true
		}
	}
	return false
}

'''
assert '"math/bits"' in s
Path(sys.argv[2]).write_text(s[:a]+helper+s[a:])
