from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def swap(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
a=s.index('func (s *Store) exportDeltaMode(')
b=s.index('\n}\n',a)+3
old=s[a:b]
Path(sys.argv[3]).write_text('package main\nimport("crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"fmt";"io")\n'+swap(old,'exportDeltaMode(','ma2690StockExportDeltaMode('))
v=swap(old,'cnt, err := deltaCount(tp.plan, bp.plan)','cnt, baseBits, err := deltaCountAndBits(tp.plan, bp.plan)')
lo=v.index('\tinBase := make([]bool')
hi=v.index('\n\t\tif c == nil',lo)
v=v[:lo]+'''\trec := make([]byte, bundleChunkHdr)
	emit := func(i int, c *bundleCodedChunk) error {'''+v[hi:]
v=swap(v,'''\t\treturn nil
	})
	if err != nil {
		return BundleStats{}, err
	}
	foot :=''', '''\t\treturn nil
	}
	if cnt.payloadChunks == 0 {
		// A changes-only delta with no payload has no chunk records.
		// A full-target delta still writes its base reference records.
		if !changesOnly {
			for i := range tp.plan {
				if err := emit(i, nil); err != nil {
					return BundleStats{}, err
				}
			}
		}
	} else if err := s.codeBundleChunks(tp.plan, func(i int) bool {
		return baseBits[i/64]&(uint64(1)<<uint(i%64)) == 0
	}, compress, emit); err != nil {
		return BundleStats{}, err
	}
	foot :=''')
extra='''
// deltaCountAndBits reuses the checked inventory merge for dispatch. The
// bitmap is private to the export and stays read-only while workers use it.
func deltaCountAndBits(target, base []bundleChunkDesc) (deltaCounts, []uint64, error) {
	var n deltaCounts
	var i int
	baseBits := make([]uint64, (len(target)+63)/64)
	err := deltaClassify(target, base, func(c bundleChunkDesc, in bool) error {
		if in {
			baseBits[i/64] |= uint64(1) << uint(i%64)
			n.refChunks++
			n.refBytes += int64(c.length)
		} else {
			n.payloadChunks++
			n.payloadBytes += int64(c.length)
		}
		i++
		return nil
	})
	return n, baseBits, err
}

'''
s=s[:a]+extra+v+s[b:]
Path(sys.argv[2]).write_text(s)
