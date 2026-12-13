from pathlib import Path
import sys

owner, variant, output = sys.argv[1:]
source = Path(owner).read_text()
if variant == "inventory":
    before = """	live, decided, err := s.agLive()
	if err != nil {
		return nil, err
	}"""
    after = """	// Project a small legacy list and the live grouped records from
	// one locked view, without copying the two membership maps.
	if len(files) <= 4096 {
		if err := s.agRefresh(); err != nil {
			return nil, err
		}
		x := &s.auth.ag
		x.mu.RLock()
		if len(x.win) != 0 {
			files = slices.DeleteFunc(files, func(sha [32]byte) bool {
				_, decided := x.win[sha]
				return decided
			})
			for sha, loc := range x.win {
				if loc.kind == agRecordFrame {
					files = append(files, sha)
				}
			}
		}
		x.mu.RUnlock()
		slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
		return files, nil
	}
	live, decided, err := s.agLive()
	if err != nil {
		return nil, err
	}"""
    name = "authFiles"
elif variant == "regroup":
    before = """	_, decided, err := s.agLive()
	if err != nil {
		return err
	}"""
    after = """	// agCompact still refreshes after this call. Without legacy files,
	// there is no regroup work and no membership snapshot is needed.
	if len(files) == 0 {
		return nil
	}
	if err := s.agRefresh(); err != nil {
		return err
	}
	grouped := make([]bool, len(files))
	x := &s.auth.ag
	x.mu.RLock()
	for i, sha := range files {
		_, grouped[i] = x.win[sha]
	}
	x.mu.RUnlock()"""
    name = "agRegroupLocked"
else:
    raise ValueError(variant)
a = source.index("func (s *Store) "+name+"(")
b = source.index("\n}\n", a)+3
part = source[a:b]
assert part.count(before)==1
part = part.replace(before, after)
if variant == "regroup":
    old = "for _, sha := range files {\n\t\tif decided[sha] {"
    assert part.count(old)==1
    part = part.replace(old,"for i, sha := range files {\n\t\tif grouped[i] {")
Path(output).write_text(source[:a]+part+source[b:])
