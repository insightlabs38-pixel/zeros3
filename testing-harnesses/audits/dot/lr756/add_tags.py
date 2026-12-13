from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("LR755","LR756")
s=s.replace("csr, bitmap, legacy, selected, checks, bits int64", "csr, bitmap, tagged, spillRows, legacy, selected, checks int64")
key='\t\tfor i, d := range digests {'
assert s.count(key)==1
s=s.replace(key,'''		// Three 10-bit file ordinals fit below the two tag bits.
		// A zero tag takes the value as an offset into a uint16
		// spill vector whose first element is the holder count.
		tagged := make([]uint32, len(digests))
		var spill []uint16
		for i := range tagged {
			ids := exact[starts[i]:starts[i+1]]
			if len(ids) <= 3 {
				key := uint32(len(ids)) << 30
				for q,o := range ids { if o>=1024 {log.Fatal("holder exceeds native cap")};key |= uint32(o) << (10*q) }
				tagged[i] = key
			} else {
				if len(spill) >= 1<<30 {log.Fatal("spill index too wide")}
				out.spillRows++
				tagged[i] = uint32(len(spill))
				spill = append(spill, uint16(len(ids)))
				spill = append(spill, ids...)
			}
		}
		for i,key := range tagged {
			ids := exact[starts[i]:starts[i+1]]
			if n:=key>>30;n!=0 {
				if int(n)!=len(ids){log.Fatal("tag count differs")}
				for j,want:=range ids {if uint16(key>>(10*j)&1023)!=want{log.Fatal("inline holder order changed")}}
			} else{
				o:=int(key);n:=int(spill[o])
				if !slices.Equal(ids,spill[o+1:o+1+n]){log.Fatal("spill holder order changed")}
			}
		}
		out.tagged += int64(4*len(tagged)+2*len(spill))
'''+key)
s=s.replace("csr-bytes=%d bitmask-bytes=%d\\n","csr-bytes=%d bitmask-bytes=%d tagged-bytes=%d spill-rows=%d\\n")
s=s.replace("v.selected, v.csr, v.bitmap)","v.selected, v.csr, v.bitmap, v.tagged, v.spillRows)")
Path(sys.argv[2]).write_text(s)
