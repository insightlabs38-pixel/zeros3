from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("var ma2976Use"),s.index("func (s *Store) maintSelectPacks(")
w=s[i:j]
def sub(a,b):
    global w
    assert w.count(a)==1,a
    w=w.replace(a,b,1)
sub("var ma2976Use atomic.Bool","var ma2976Use atomic.Bool\nvar ma2977Direct atomic.Bool")
sub("type looseInv struct {","""func (a *ma2976Slot) direct(base [][32]byte) {
	cmp:=func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])}
	if !slices.IsSortedFunc(base,cmp) {slices.SortFunc(base,cmp)}
	base=slices.Compact(base)
	*a=ma2976Slot{base:base,tomb:make([]byte,(len(base)+7)/8)}
}

type looseInv struct {""")
signature="func (s *Store) looseList(want func(aa byte) bool) (files [256]map[[32]byte]struct{}, odd [257]map[string][32]byte, listed [256]bool, empty []string, dirs int, err error) {"
sub(signature,signature+"""
	return s.ma2977LooseList(want,nil)
}

func (s *Store) ma2977LooseList(want func(aa byte) bool,out *[256][][32]byte) (files [256]map[[32]byte]struct{}, odd [257]map[string][32]byte, listed [256]bool, empty []string, dirs int, err error) {""")
sub("""	dirs = 1
	putOdd := ""","""	dirs = 1
	putCanonical := func(g int,sum [32]byte) {
		if out!=nil {out[g]=append(out[g],sum);return}
		if files[g]==nil {files[g]=map[[32]byte]struct{}{}}
		files[g][sum]=struct{}{}
	}
	putOdd := """)
sub("""				if files[g] == nil {
					files[g] = map[[32]byte]struct{}{}
				}
				files[g][sum] = struct{}{}""","""				putCanonical(g,sum)""")
sub("""				if files[aa] == nil {
					files[aa] = map[[32]byte]struct{}{}
				}
				files[aa][sum] = struct{}{}""","""				putCanonical(aa,sum)""")
sub("""	pend, pendMan, over := v.take()
	if scheduled""","""	pend, pendMan, over := v.take()
	var rows *[256][][32]byte
	if ma2976Use.Load() && ma2977Direct.Load(){rows=new([256][][32]byte)}
	if scheduled""")
sub("""		files, odd, listed, empty, dirs, err := s.looseList(func(aa byte) bool { return int(aa)%rot == int(slice) })""","""		files, odd, listed, empty, dirs, err := s.ma2977LooseList(func(aa byte) bool { return int(aa)%rot == int(slice) },rows)""")
sub("""				if v.ma2976 != nil {
					v.ma2976[i].reset(files[i])
				} else {""","""				if v.ma2976 != nil {
					if rows!=nil {v.ma2976[i].direct(rows[i])} else {v.ma2976[i].reset(files[i])}
				} else {""")
sub("""		files, odd, _, empty, dirs, err := s.looseList(nil)""","""		files, odd, _, empty, dirs, err := s.ma2977LooseList(nil,rows)""")
sub("""			for i := range files {
				for sum := range files[i] {
					_, ok := v.files[i][sum]
					if v.ma2976 != nil {
						ok = v.ma2976[i].has(sum)
					}
					if !ok && !drained[sum] {
						rep.InventoryUntracked++
					}
				}
			}""","""			untracked:=func(i int,sum [32]byte) {
				_, ok := v.files[i][sum]
				if v.ma2976!=nil {ok=v.ma2976[i].has(sum)}
				if !ok && !drained[sum] {rep.InventoryUntracked++}
			}
			for i:=range files {
				if rows==nil {for sum:=range files[i]{untracked(i,sum)}} else {
					for _,sum:=range rows[i]{untracked(i,sum)}
				}
			}""")
sub("""			for i, f := range files {
				v.ma2976[i].reset(f)
			}""","""			for i, f := range files {
				if rows!=nil {v.ma2976[i].direct(rows[i])} else {v.ma2976[i].reset(f)}
			}""")
Path(sys.argv[2]).write_text(s[:i]+w+s[j:])
