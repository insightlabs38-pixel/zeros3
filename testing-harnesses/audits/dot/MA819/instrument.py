from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func zsLayout(');b=s.index('// zsBlockSizes',a);z=s[a:b]
old='''func zsLayout(s *repZSSkeleton, sizes []uint64, total int64) ([]zsSeg, error) {
	var segs []zsSeg'''
new='''var ma819Mode int
func zsLayout(s *repZSSkeleton,sizes []uint64,total int64)([]zsSeg,error){
 return ma819Layout(s,sizes,total,nil)
}
func ma819Layout(s *repZSSkeleton, sizes []uint64, total int64,hdrs []*repZSframeHdr) ([]zsSeg, error) {
	var segs []zsSeg
	if ma819Mode&1!=0 && hdrs!=nil{
		n:=len(s.Frames)
		for fi:=range s.Frames{f:=&s.Frames[fi];if !f.Skippable{n+=len(f.Blocks);if len(f.Header)>0&&f.Header[0]&4!=0{n++}}}
		if n>=64 && n<=repZstdLimits().MaxBlocks+2*repZstdLimits().MaxFrames && int64(n)<=total{segs=make([]zsSeg,0,n)}
	}'''
assert z.count(old)==1;z=z.replace(old,new)
needle='segs = append(segs, zsSeg{pos, 4 + int64(len(f.Header)), fi, -1, plain, ui})'
assert z.count(needle)==1
z=z.replace(needle,'if hdrs!=nil&&ma819Mode&2!=0{hdrs[fi]=fh}\n\t\t'+needle)
s=s[:a]+z+s[b:]
a=s.index('func newZsSeek(');b=s.index('func boolInt',a);z=s[a:b]
old='segs, err := zsLayout(s, sizes, c.Rep.Size)'
new='hdrs:=make([]*repZSframeHdr,len(s.Frames))\n\tsegs, err := ma819Layout(s, sizes, c.Rep.Size,hdrs)'
assert z.count(old)==1;z=z.replace(old,new)
z=z.replace('hdrs: make([]*repZSframeHdr, len(s.Frames))','hdrs: hdrs')
z=z.replace('if !s.Frames[fi].Skippable {','if !s.Frames[fi].Skippable && z.hdrs[fi]==nil {',1)
needle='for _, sg := range segs {'
assert z.count(needle)==1
z=z.replace(needle,'''if ma819Mode&4!=0{
	n:=0
	for fi:=range s.Frames{if !s.Frames[fi].Skippable{n+=len(s.Frames[fi].Blocks)}}
	if n>=64{z.rs=make([]int64,0,n)}
 }
 for _, sg := range segs {''')
p.unlink();p.write_text(s[:a]+z+s[b:])
