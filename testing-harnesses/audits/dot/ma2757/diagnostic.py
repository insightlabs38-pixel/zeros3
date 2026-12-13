from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) authFiles(')
b=s.index('\n}\n',a)+3
v=s[a:b]
i=v.index('\tlive, decided, err := s.agLive()')
v=v[:i]+'''	if ma2757Files && len(files) <= 4096 {
		if err := s.agRefresh(); err != nil {
			return nil, err
		}
		x := &s.auth.ag
		x.mu.RLock()
		if len(x.win) != 0 {
			files = slices.DeleteFunc(files, func(sha [32]byte) bool {
				_, known := x.win[sha]
				return known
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
'''+v[i:]
s=s[:a]+v+s[b:]
a=s.index('func (s *Store) agRegroupLocked(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	_, decided, err := s.agLive()
	if err != nil {
		return err
	}'''
y='''	var decided map[[32]byte]bool
	var grouped []bool
	if ma2757Regroup {
		// agCompact still performs its normal refresh after this function.
		if len(files) == 0 {
			return nil
		}
		if err := s.agRefresh(); err != nil {
			return err
		}
		grouped = make([]bool, len(files))
		x := &s.auth.ag
		x.mu.RLock()
		for i, sha := range files {
			_, grouped[i] = x.win[sha]
		}
		x.mu.RUnlock()
	} else {
		_, decided, err = s.agLive()
		if err != nil {
			return err
		}
	}'''
assert v.count(x)==1
v=v.replace(x,y)
x='''	for _, sha := range files {
		if decided[sha] {'''
y='''	for i, sha := range files {
		if decided[sha] || grouped != nil && grouped[i] {'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+v+s[b:]
a=s.rindex('// authFiles lists',0,s.index('func (s *Store) authFiles('))
s=s[:a]+'''var ma2757Mode = os.Getenv("MA2757_ARM")
var ma2757Files = ma2757Mode == "files" || ma2757Mode == "both"
var ma2757Regroup = ma2757Mode == "regroup" || ma2757Mode == "both"

'''+s[a:]
Path(sys.argv[2]).write_text(s)
