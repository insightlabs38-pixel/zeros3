from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func dwDcoreOpenWRecord(');b=s.index('// Frames returns',a)
old=s[a:b]
o='''	var tpos int64
	ppos := int64(len(dwDcore_wMagic))'''
n='''	if n != 0 {
		// Each frame record contains two nonempty varints, one mode byte,
		// and a 32-byte digest. Size indexes only after the checked table.
		if n > uint64(len(c.b))/35 {
			return nil, dwDcoreErrWindowFormat
		}
		k := int(n)
		rec.frames = make([]dwDcore_frameRec, 0, k)
		offsets := make([]int64, 2*k)
		rec.tstart, rec.pstart = offsets[:0:k], offsets[k:k:2*k]
	}
	var tpos int64
	ppos := int64(len(dwDcore_wMagic))'''
assert old.count(o)==1
s=s[:a]+old.replace(o,n,1)+s[b:]
a=s.index('func dwDcore_writeTable('); b=s.index('\n}\n',a)+3
wr=s[a:b]
o='''	var tbl []byte
	tbl = append(tbl, baseSHA[:]...)'''
n='''	length := 64 + dwDcore_uvLen(uint64(bsize)) + dwDcore_uvLen(uint64(tsize)) + dwDcore_uvLen(uint64(len(recs)))
	for _, r := range recs {
		length += 33 + dwDcore_uvLen(uint64(r.tlen)) + dwDcore_uvLen(uint64(r.plen))
	}
	tbl := make([]byte, 0, length)
	tbl = append(tbl, baseSHA[:]...)'''
assert wr.count(o)==1
s=s[:a]+wr.replace(o,n,1)+s[b:]
(p/'src'/'zeros3.go').write_text(s)
(p/'src'/'ma1046_ref_test.go').write_text('package main\nimport("io";"encoding/binary";"hash/crc32")\n'+old.replace('dwDcoreOpenWRecord(','ma1046OldOpen(',1)+'\n'+wr.replace('dwDcore_writeTable(','ma1046OldWrite(',1))
q=(p.parent/'ma1043/receipt_test.go').read_text()
a=q.index('// Build valid tables')
b=q.index('func TestMA1043Table',a)
r=q[a:b]
r=r.replace('ma1043Table(t testing.TB,n int,irregular bool)','ma1046Table(t testing.TB,n int,irregular bool,stock bool)',1)
r=r.replace('_,e:=dwDcore_writeTable(', 'f:=dwDcore_writeTable;if stock{f=ma1046OldWrite};_,e:=f(',1)
(p/'src'/'ma1046_test.go').write_text('''package main
import("testing";"bytes";"crypto/sha256";"slices";"math/rand")
'''+r+'''func TestMA1046Exact(t *testing.T) {
 for _,n:=range []int{0,1,2,8,127,128,129,4096,32768} {
  for _,ir:=range []bool{false,true} {
   b,_:=ma1046Table(t,n,ir,true)
   q,_:=ma1046Table(t,n,ir,false)
   if !bytes.Equal(q,b){t.Fatal("table writer changed bytes")}
   a,e:=ma1046OldOpen(bytes.NewReader(b),int64(len(b)));if e!=nil{t.Fatal(e)}
   z,e:=dwDcoreOpenWRecord(bytes.NewReader(q),int64(len(q)));if e!=nil{t.Fatal(e)}
   if !slices.Equal(a.frames,z.frames)||!slices.Equal(a.tstart,z.tstart)||!slices.Equal(a.pstart,z.pstart)||a.maxWindow!=z.maxWindow{t.Fatal("validated table fields changed")}
   r:=rand.New(rand.NewSource(142))
   for j,f:=range z.frames {
    off:=z.tstart[j]+r.Int63n(f.tlen); if a.frameAt(off)!=z.frameAt(off){t.Fatal("lookup changed")}
   }
  }
 }
}
''')
