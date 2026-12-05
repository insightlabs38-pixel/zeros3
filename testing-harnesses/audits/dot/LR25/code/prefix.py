"""Construct a guarded streaming-liveness candidate from pristine DF38."""
import pathlib,sys

s=pathlib.Path(sys.argv[1]).read_text()
start=s.index('func packUsagesForState(')
end=s.index('\n// PackSummary',start)
base=s[start:end]
scan=base.replace("func packUsagesForState(st *packState, live *liveSet)", "func packUsagesForVerifiedState(st *packState, live *liveSet, prefix *[1024]uint64)")
old="		if live.has(*sum) {"
new="""		if prefix != nil {
			v := binary.BigEndian.Uint16(sum[:2])
			if prefix[v>>6]&(uint64(1)<<(v&63)) == 0 {
				continue
			}
		}
		if live.has(*sum) {"""
assert scan.count(old)==1
scan=scan.replace(old,new)
wrap="""
// A small digest-prefix mask can skip exact membership probes, never
// locator validation. Bound setup by the number of marked entries and
// leave resident-only state on the original ordered iterator.
func packUsagesForState(st *packState, live *liveSet) []packUsage {
	if n := live.chunks.len() + live.manifests.len(); n <= 8192 {
		var rows int64 // physical rows, including duplicates across runs
		for _, ix := range st.levels {
			if ix.run != nil {
				rows += int64(ix.run.run.count)
			}
		}
		if rows >= 1024 && int64(n) <= rows/16 {
			return packUsagesForSparseRun(st, live)
		}
	}
	return packUsagesForVerifiedState(st, live, nil)
}

func packUsagesForSparseRun(st *packState, live *liveSet) []packUsage {
	var prefix [1024]uint64
	for _, keys := range [][][32]byte{live.chunks.keys, live.manifests.keys} {
		for i := range keys {
			v := binary.BigEndian.Uint16(keys[i][:2])
			prefix[v>>6] |= uint64(1) << (v & 63)
		}
	}
	return packUsagesForVerifiedState(st, live, &prefix)
}

"""
pathlib.Path(sys.argv[2]).write_text(s[:start]+wrap.lstrip()+scan+s[end:])
