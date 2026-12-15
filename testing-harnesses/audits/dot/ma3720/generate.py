import sys
from pathlib import Path

a,b=map(Path,sys.argv[1:])
s=a.read_text()
z0=s.index("func zipParse(c *repCall)")
z1=s.index("// =============================================================================",s.index("func zipReadRange(",z0))
part=s[z0:z1]
def change(a,b):
    global part
    assert part.count(a)==1,a
    part=part.replace(a,b,1)
change("func zipParse(c *repCall) ([]zipSeg, error) {",
"""type ma3720Selection struct {
	k int
	sk *repIRSkeleton
}
func zipParse(c *repCall) ([]zipSeg, error) {
	return zipParseCapture(c,0,0,nil)
}
func zipParseCapture(c *repCall, lo, hi int64, pick *ma3720Selection) ([]zipSeg, error) {""")
change("""			if err != nil || int64(sk.StreamLen) != cl {
				return nil, bad("skeleton")
			}""","""			if err != nil || int64(sk.StreamLen) != cl {
				return nil, bad("skeleton")
			}
			if pick!=nil && pick.sk==nil && sk.Codec==repIRPred && len(sk.Units)>1 &&
				lo<out+cl && out<hi && (out<lo || hi<out+cl) {
				pick.k,pick.sk=len(segs),sk
			}""")
change("""func zipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer) error {
	switch""","""func zipWrite(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer) error {
	return zipWriteWithSkeleton(c,k,s,plain,lo,hi,w,nil)
}
func zipWriteWithSkeleton(c *repCall, k int, s *zipSeg, plain io.ReaderAt, lo, hi int64, w io.Writer, sk *repIRSkeleton) error {
	switch""")
change("z, err := zipSeekOf(c, k, s)","z, err := zipSeekFromSkeleton(c, k, s, sk)")
change("""func zipSeekOf(c *repCall, k int, s *zipSeg) (*dfSeek, error) {
	var kb""","""func zipSeekOf(c *repCall, k int, s *zipSeg) (*dfSeek, error) {
	return zipSeekFromSkeleton(c,k,s,nil)
}
func zipSeekFromSkeleton(c *repCall, k int, s *zipSeg, sk *repIRSkeleton) (*dfSeek, error) {
	var kb""")
change("""	sk, err := repIRParseSkeleton(s.skel, int(max(s.plainLen, 1)))
	if err != nil {
		return nil, repCorrupt("zip entry skeleton: %v", err)
	}""","""	var err error
	if sk==nil{
		ma3720Parses.Add(1)
		sk,err=repIRParseSkeleton(s.skel,int(max(s.plainLen,1)))
		if err!=nil{return nil,repCorrupt("zip entry skeleton: %v",err)}
	}else{ma3720Reuse.Add(1)}""")
change("""	segs, err := zipParse(c)
	if err != nil {""","""	var captured ma3720Selection
	var p *ma3720Selection
	if ma3720On && n>0 && n<=64<<10 {p=&captured}
	segs, err := zipParseCapture(c,off,off+n,p)
	if err != nil {""")
change("""		return zipWrite(c, k, s, plain, max(off, s.out)-s.out, min(end, s.out+s.outLen)-s.out, w)""","""		var sk *repIRSkeleton
		if captured.k==k{sk=captured.sk}
		return zipWriteWithSkeleton(c,k,s,plain,max(off,s.out)-s.out,min(end,s.out+s.outLen)-s.out,w,sk)""")
b.write_text(s[:z0]+part+s[z1:])
