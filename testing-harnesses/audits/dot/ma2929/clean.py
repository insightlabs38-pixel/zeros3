from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) authFiles(')
b=s.index('func (s *Store) authLegacyFiles(',a)
x='''func (s *Store) authFiles() ([][32]byte, error) {
	files, err := s.authLegacyFiles()
	if err != nil {
		return nil, err
	}
	if err := s.agRefresh(); err != nil {
		return nil, err
	}
	// Filter legacy records and collect grouped winners against one consistent
	// snapshot without materializing maps the caller will never keep.
	grouped := &s.auth.ag
	grouped.mu.RLock()
	out := slices.DeleteFunc(files, func(sha [32]byte) bool {
		_, known := grouped.get(sha)
		return known
	})
	live := 0
	for _, l := range grouped.win {
		if l.kind == agRecordFrame {
			live++
		}
	}
	for _, l := range grouped.wide {
		if l.kind == agRecordFrame {
			live++
		}
	}
	out = slices.Grow(out, live)
	for sha, l := range grouped.win {
		if l.kind == agRecordFrame {
			out = append(out, sha)
		}
	}
	for sha, l := range grouped.wide {
		if l.kind == agRecordFrame {
			out = append(out, sha)
		}
	}
	grouped.mu.RUnlock()
	slices.SortFunc(out, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	return out, nil
}

'''
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
