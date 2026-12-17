"""Standalone strict raw remote carry candidate on immutable DF121/122."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (s *Store) carryLivePacksOnce(")
z=s.index("\n",s.index("path, entries, err := s.stagePackWithin(pl.t, batch, read, abort, comp, stageRemaining, enc.checkpoint, &hash)",i))
old="path, entries, err := s.stagePackWithin(pl.t, batch, read, abort, comp, stageRemaining, enc.checkpoint, &hash)"
p=s.rindex(old,i,z)
change='''batchRead := read
            if remoteBodyCount.Load() > 0 && enc.sealProof && !enc.verifiedRaw && dest == nil && comp == nil &&
               pl.t == tierCold && enc.checkpoint == nil && len(batch) < 2*stageWindowRecords {
                batchRead = s.remoteRawCarryReader(batch, read)
            }
            path, entries, err := s.stagePackWithin(pl.t, batch, batchRead, abort, comp, stageRemaining, enc.checkpoint, &hash)'''
h=Path(sys.argv[2]).read_text()
Path(sys.argv[3]).write_text(s[:i]+h+"\n"+s[i:p]+change+s[z:])
