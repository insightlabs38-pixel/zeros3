from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
def swap(old,new):
 global src
 assert src.count(old)==1,old[:110]
 src=src.replace(old,new,1)
swap("func (s *Store) agAppendHooks(frames [][]byte, check func() error, pub bool) error {","""func (s *Store) agAppendHooks(frames [][]byte, check func() error, pub bool) error {
	return s.agAppendHooksEach(frames,check,pub,nil)
}

func (s *Store) agAppendHooksEach(frames [][]byte, check func() error, pub bool, synced func(int) error) error {""")
old="""		g.end, g.size = off, off
		x.apply(g, ents)
		x.appending = false
		x.mu.Unlock()
		if pub {"""
swap(old,old.replace("		if pub {","""		if synced != nil {
			if err:=synced(len(ents));err!=nil{return err}
		}
		if pub {"""))
a,b=src.index("func (s *Store) agDropLegacy("),src.index("// authRetireMany retires")
w=src[a:b]
old="""func (s *Store) agDropLegacy(shas [][32]byte) error {
	dirs := map[string]bool{}
	for _, sha := range shas {"""
assert w.startswith(old)
w=w.replace(old,"""var ma2945Mode atomic.Uint32
var ma2945DirSyncs atomic.Uint64
var ma2945Abort atomic.Bool
var errMA2945Batch = errors.New("audit: stop after equivalent durable batch")

func (s *Store) agDropLegacy(shas [][32]byte) error {
	dirs := map[string]bool{}
	if err:=s.ma2945Drop(shas,dirs);err!=nil{return err}
	return ma2945Sync(dirs)
}

func (s *Store) ma2945Drop(shas [][32]byte, dirs map[string]bool) error {
	for _, sha := range shas {""",1)
old="""	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		if err := syncDir(d); err != nil {"""
assert w.count(old)==1
w=w.replace(old,"""	return nil
}

func ma2945Sync(dirs map[string]bool) error {
	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		ma2945DirSyncs.Add(1)
		if err := syncDir(d); err != nil {""",1)
src=src[:a]+w+src[b:]
a,b=src.index("func (s *Store) agRegroupLocked("),src.index("// agUngroup writes")
w=src[a:b]
old="""	if len(frames) > 0 {
		if err := s.ensureFeature(agFeature); err != nil {
			return err
		}
		if err := s.agAppend(frames, nil); err != nil {
			return err
		}
	}
	if err := s.agDropLegacy(append(moved, stale...)); err != nil {
		return err
	}"""
assert w.count(old)==1
w=w.replace(old,"""	mode := ma2945Mode.Load()
	nMoved := 0
	var dirs map[string]bool
	if mode==2 { dirs = map[string]bool{} }
	if len(frames) > 0 {
		if err := s.ensureFeature(agFeature); err != nil {
			return err
		}
		var err error
		if mode==0 {
			err = s.agAppend(frames,nil)
		} else {
			err = s.agAppendHooksEach(frames,nil,false,func(n int) error {
				chunk := moved[nMoved:nMoved+n]
				nMoved += n
				var err error
				if mode==1 { err=s.agDropLegacy(chunk) } else { err=s.ma2945Drop(chunk,dirs) }
				if err==nil && ma2945Abort.Load() {err=errMA2945Batch}
				return err
			})
		}
		if err!=nil {
			if mode==2 {_=ma2945Sync(dirs)}
			return err
		}
	}
	remaining:=append(moved[nMoved:],stale...)
	if mode==2 {
		if err:=s.ma2945Drop(remaining,dirs);err!=nil{ _=ma2945Sync(dirs);return err }
		if err:=ma2945Sync(dirs);err!=nil{return err}
	} else if err:=s.agDropLegacy(remaining);err!=nil { return err }""",1)
Path(sys.argv[2]).write_text(src[:a]+w+src[b:])
