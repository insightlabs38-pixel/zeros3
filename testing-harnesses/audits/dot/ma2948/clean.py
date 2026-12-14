from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("var ma2945Mode "),s.index("// authRetireMany retires")
w=s[a:b]
w=w[w.index("func (s *Store) agDropLegacy("):]
w=w.replace("ma2945Drop","agUnlinkLegacy").replace("ma2945Sync","agSyncLegacyDirs")
w=w.replace("\t\tma2945DirSyncs.Add(1)\n","")
s=s[:a]+w+s[b:]
a,b=s.index("func (s *Store) agRegroupLocked("),s.index("// agUngroup writes")
w=s[a:b]
i,j=w.index("\tmode := ma2945Mode.Load()"),w.index("\trep.Regrouped")
w=w[:i]+"""	nMoved := 0
	dirs := map[string]bool{}
	if len(frames) > 0 {
		if err := s.ensureFeature(agFeature); err != nil {
			return err
		}
		// The callback runs after the group write, fsync and index publication.
		// A retry may find a mix of equivalent grouped and legacy sources.
		if err := s.agAppendHooksEach(frames, nil, false, func(n int) error {
			err := s.agUnlinkLegacy(moved[nMoved:nMoved+n], dirs)
			nMoved += n
			return err
		}); err != nil {
			_ = agSyncLegacyDirs(dirs)
			return err
		}
	}
	if err := s.agUnlinkLegacy(stale, dirs); err != nil {
		_ = agSyncLegacyDirs(dirs)
		return err
	}
	if err := agSyncLegacyDirs(dirs); err != nil {
		return err
	}
"""+w[j:]
s=s[:a]+w+s[b:]
assert "ma2945" not in s and "errMA2945" not in s
Path(sys.argv[2]).write_text(s)
