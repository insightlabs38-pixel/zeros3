#!/usr/bin/env python3
"""Conservative remote-only physical hint: do not prefetch over present loose copies."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
needle='''if end > k+1 {
						h.proofWindowLoad(initial, int32(first.pack-1), lo, hi, end)
					}'''
assert s.count(needle)==1
s=s.replace(needle,'''if end > k+1 {
                        // Warm/cold CAS consults loose copies first. Never issue
                        // a hint for a record that might already have a local copy.
                        safe := k
                        for ;safe<end;safe++ {
                            key:=tbl.keys[order[safe]]
                            if s.chunkRetired(key){break}
                            if _,err:=os.Stat(s.chunkPath(key));!os.IsNotExist(err){break}
                        }
                        if safe>k+1 {
                            last:=where[order[safe-1]]
                            hi=int64(last.off)-packRecordHeaderSize+int64(last.span)
                            h.proofWindowLoad(initial,int32(first.pack-1),lo,hi,safe)
                        }
                    }''')
s=s.replace("buf = w.data[int(at) : int(at)+size]", "buf = w.data[int(at) : int(at)+size : int(at)+size]")
a=s.index("func (s *Store) checkChunksParallel("); b=s.index("// materializeChunkMaps",a)
x=s[a:b]
assert x.count("initial = st")==1
x=x.replace("initial = st","if s.hasRemoteBodies() { initial = st }",1)
x=x.replace("if !st.packs[loc.pack].open {","if initial!=nil && loc.logical<=packProofScratchLimit && int64(loc.logical)==tbl.lens[i] && !st.packs[loc.pack].open {",1)
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
