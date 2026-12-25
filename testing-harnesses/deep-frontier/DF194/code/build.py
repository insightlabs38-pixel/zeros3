"""build.py ENGINE OUT TEST...: a lab binary over ENGINE with counters in the read path."""
import sys,os,subprocess,shutil,re
eng,out,tests=sys.argv[1],sys.argv[2],sys.argv[3:]
plain=os.environ.get("PLAIN")
d=out+".d"; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
s=open(eng).read()
def sub(a,b,n=1):
    global s
    assert s.count(a)==n,(a,s.count(a)); s=s.replace(a,b)
import re as _r
s=s.replace("func refPageBudget() int64 {\n","func refPageBudget() int64 {\n\tif n, _ := strconv.Atoi(os.Getenv(\"LAB_REFKB\")); n > 0 {\n\t\treturn int64(n) << 10\n\t}\n",1)
if not plain:
    sub("func openPackRefs(path string, n int) (*packRefs, error) {\n","func openPackRefs(path string, n int) (*packRefs, error) {\n\tdefer labT(&labUsOpen, time.Now())\n\tlabOpens.Add(1)\n")
    sub("		if len(miss) == 0 {\n			return nil\n		}\n		f, err := openPack(path)\n","		if len(miss) == 0 {\n			return nil\n		}\n		defer labT(&labUsPages, time.Now())\n		for _, i := range miss {\n			labPages.Add(1)\n			labPageB.Add(int64(r.entry(i).logical))\n		}\n		f, err := openPack(path)\n")
    sub("func (r *packRefs) decode(codec byte, dst, stored []byte) error {\n","func (r *packRefs) decode(codec byte, dst, stored []byte) error {\n\tdefer labT(&labUsRel, time.Now())\n\tlabRel.Add(1)\n\tlabUsed.Add(int64(len(dst)))\n")
    sub("	if err := checkPackLengths(codec, uint32(len(stored)), logical); err != nil {\n		return nil, fmt.Errorf(\"chunk %x: %w\", sum, err)\n	}\n	data := stored\n","	if err := checkPackLengths(codec, uint32(len(stored)), logical); err != nil {\n		return nil, fmt.Errorf(\"chunk %x: %w\", sum, err)\n	}\n	labRecs.Add(1)\n	labRecB.Add(int64(logical))\n	data := stored\n")
    s=re.sub(r"\tst(\.|\.)", lambda m:m.group(0), s)
    sub("	d.c.st.progBytes.Add(f.plen)\n","	d.c.st.progBytes.Add(f.plen)\n	labProgs.Add(1)\n	labProgB.Add(f.plen)\n")
    sub("	c.st.pieceBytes.Add(p.Len)\n","	c.st.pieceBytes.Add(p.Len)\n		labPieces.Add(1)\n		labPieceB.Add(p.Len)\n", s.count("	c.st.pieceBytes.Add(p.Len)\n"))
open(d+"/zeros3.go","w").write(s)
shutil.copy("/home/user/zeros3/go.mod",d)
for t in tests: shutil.copy(t,d)
open(d+"/count_test.go","w").write("""//go:build df194lab

package main
import ("encoding/hex";"fmt")
func (m manifestV1) labForm() string { return "" }
var labS *Store
func labForm(m manifestV1) string {
	b,_ := hex.DecodeString(m.ObjectSHA256)
	r,err := labS.authLoad([32]byte(b))
	if err!=nil||r==nil {return "cdc"}
	return fmt.Sprintf("f%d.d%d",r.Form,r.Depth)
}
""")
if not plain:
    open(d+"/count.go","w").write("""package main
import ("fmt";"sync/atomic";"time")
var labUsOpen,labUsPages,labUsRel,labOpens,labPages,labPageB,labRel,labUsed,labRecs,labRecB,labProgs,labProgB,labPieces,labPieceB atomic.Int64
func labT(c *atomic.Int64, t time.Time) { c.Add(int64(time.Since(t)/time.Microsecond)) }
type labCount string
func labReset() { for _,c := range []*atomic.Int64{&labUsOpen,&labUsPages,&labUsRel,&labOpens,&labPages,&labPageB,&labRel,&labUsed,&labRecs,&labRecB,&labProgs,&labProgB,&labPieces,&labPieceB} { c.Store(0) } }
func labTake() labCount { return labCount(fmt.Sprintf("%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d\\t%d",labRel.Load(),labPages.Load(),labPageB.Load()>>10,labUsed.Load(),labOpens.Load(),labUsOpen.Load(),labUsPages.Load(),labUsRel.Load(),labProgs.Load(),labProgB.Load()>>10,labPieces.Load(),labPieceB.Load()>>10,labRecs.Load(),labRecB.Load()>>10)) }
""")
subprocess.run(["go","test","-vet=off","-tags","df194lab","-c","-o",out,"."],cwd=d,check=True)
