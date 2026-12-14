from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old="""func (s *Store) authRecordBytes(sha [32]byte) int64 {
	if _, known, _ := s.agLookup(sha); known {
		return s.agFrameBytes(sha)
	}
	n, _ := fileSizeOrZero(s.authPath(sha))
	return n
}"""
new="""var ma2969SingleLookup atomic.Bool

func (s *Store) authRecordBytes(sha [32]byte) int64 {
	loc, known, _ := s.agLookup(sha)
	if known {
		if !ma2969SingleLookup.Load() { return s.agFrameBytes(sha) }
		if loc.kind == agRecordFrame {return loc.n}
		return 0
	}
	n, _ := fileSizeOrZero(s.authPath(sha))
	return n
}"""
assert s.count(old)==1
Path(sys.argv[2]).write_text(s.replace(old,new,1))
