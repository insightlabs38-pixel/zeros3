from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("type looseInv struct"),s.index("func (s *Store) maintSelectPacks(")
w=s[i:j]
def sub(old,new):
    global w
    assert w.count(old)==1,old
    w=w.replace(old,new,1)
sub("type looseInv struct {","""var ma2976Use atomic.Bool

type ma2976Slot struct {
	base [][32]byte
	tomb []byte
	delta map[[32]byte]struct{}
	removed int
}
func (a *ma2976Slot) index(d [32]byte)(int,bool) {
	return slices.BinarySearchFunc(a.base,d,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
}
func (a *ma2976Slot) add(d [32]byte){
	if i,ok:=a.index(d);ok{
		b:=byte(1<<uint(i%8))
		if a.tomb[i/8]&b!=0 {a.tomb[i/8]&^=b;a.removed--}
		return
	}
	if a.delta==nil {a.delta=map[[32]byte]struct{}{}}
	a.delta[d]=struct{}{}
}
func (a *ma2976Slot) drop(d [32]byte){
	if i,ok:=a.index(d);ok{
		b:=byte(1<<uint(i%8))
		if a.tomb[i/8]&b==0 {a.tomb[i/8]|=b;a.removed++}
	}
	delete(a.delta,d)
}
func (a *ma2976Slot) has(d [32]byte)bool{
	if i,ok:=a.index(d);ok{return a.tomb[i/8]&(1<<uint(i%8))==0}
	_,ok:=a.delta[d];return ok
}
func (a *ma2976Slot) reset(src map[[32]byte]struct{}){
	base:=slices.SortedFunc(maps.Keys(src),func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
	*a=ma2976Slot{base:base,tomb:make([]byte,(len(base)+7)/8)}
}

type looseInv struct {
	ma2976 *[256]ma2976Slot""")
sub("""		delete(v.files[sum[0]], sum)
		return""","""		if v.ma2976!=nil {v.ma2976[sum[0]].drop(sum)} else {delete(v.files[sum[0]], sum)}
		return""")
sub("""		n += len(v.files[i])""","""		if v.ma2976!=nil {
			a:=&v.ma2976[i]
			n+=len(a.base)-a.removed+len(a.delta)
		} else {n += len(v.files[i])}""")
sub("""		for _, sum := range pend {
			m := v.files[sum[0]]""","""		for _, sum := range pend {
			if v.ma2976!=nil {v.ma2976[sum[0]].add(sum);continue}
			m := v.files[sum[0]]""")
sub("""				v.files[i], v.odd[i] = files[i], odd[i]""","""				v.odd[i] = odd[i]
				if v.ma2976!=nil {v.ma2976[i].reset(files[i])} else {v.files[i]=files[i]}""")
sub("""					if _, ok := v.files[i][sum]; !ok && !drained[sum] {""","""					_, ok := v.files[i][sum]
					if v.ma2976!=nil {ok=v.ma2976[i].has(sum)}
					if !ok && !drained[sum] {""")
sub("""		v.files, v.odd, v.mans, v.ok = files, odd, mans, true""","""		if ma2976Use.Load(){
			v.files=[256]map[[32]byte]struct{}{}
			v.ma2976=new([256]ma2976Slot)
			for i,f:=range files {v.ma2976[i].reset(f)}
		} else {
			v.files=files
			v.ma2976=nil
		}
		v.odd, v.mans, v.ok = odd, mans, true""")
old="""	for i := range v.files {
		for sum := range v.files[i] {
			if !live.has(sum) {
				cands = append(cands, cand{s.chunkPath(sum), sum, -1})
			}
		}
	}"""
sub(old,"""	if v.ma2976!=nil {
		for i:=range v.ma2976 {
			a:=&v.ma2976[i]
			for j,sum:=range a.base {
				if a.tomb[j/8]&(1<<uint(j%8))==0 && !live.has(sum) {
					cands=append(cands,cand{s.chunkPath(sum),sum,-1})
				}
			}
			for sum:=range a.delta {
				if !live.has(sum) {cands=append(cands,cand{s.chunkPath(sum),sum,-1})}
			}
		}
	} else {
"""+old+"""
	}""")
sub("""					delete(v.files[c.sum[0]], c.sum)""","""					if v.ma2976!=nil {v.ma2976[c.sum[0]].drop(c.sum)} else {delete(v.files[c.sum[0]], c.sum)}""")
Path(sys.argv[2]).write_text(s[:i]+w+s[j:])
