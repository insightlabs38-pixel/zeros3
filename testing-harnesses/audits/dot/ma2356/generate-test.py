from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2352'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text()
a=s.index('func TestMA2352CodecStateEquivalence(')
s=s[:a].replace('MA2352SignedTypedTree','MA2356SignedTables').replace('MA2352 row','MA2356 row').replace('ma2352Mode','ma2356Mode')
s=s.replace('"math/rand/v2"', '"math/rand/v2"\n"encoding/binary"\n"crypto/sha256"\n"reflect"')
assert s.count('for arm := range 4 {')==1
s=s.replace('for arm := range 4 {','for arm := range 5 {')
assert s.count('mode := (rep + arm) % 4')==1
s=s.replace('mode := (rep + arm) % 4','mode := []int{0,1,2,3,5}[(arm+rep)%5]')
assert s.count('for range workers {')==1
s=s.replace('for range workers {','for worker := range workers {')
a='for seq := range 5 {'
assert s.count(a)==1
s=s.replace(a,'''bufs:=make([][]byte,workers)
       for i:=range bufs{bufs[i]=make([]byte,260<<10)}
       '''+a)
a='body, e := io.ReadAll(resp.Body)'
assert s.count(a)==1
s=s.replace(a,'''body:=bufs[worker][:len(want)]
           _,e=io.ReadFull(resp.Body,body)
           if e==nil{
            var last [1]byte
            if _,tail:=io.ReadFull(resp.Body,last[:]);tail!=io.EOF{e=fmt.Errorf("extra byte or non-EOF trailer: %v",tail)}
           }''')
# Keep imports used by original signed test and remove imports from cropped direct tests.
for im in ('"slices"','"math/rand/v2"'):
 if im=='"math/rand/v2"' or 'slices.' not in s:s=s.replace(im,'')
s+=r'''
func TestMA2356TableScratch(t *testing.T){
 for _,n:=range []int{1,2,4,9,16,17,64}{
  for _,codec:=range []byte{packCodecNative,packCodecBlocked}{
   for _,last:=range []int{1 << packBlockMinLog,143}{
    tbl:=packBlockHeader+n*packBlockEntry
    b:=make([]byte,tbl)
    b[0]=packBlockMinLog
    if codec==packCodecNative{b[1]=packCoderLZRC}else{b[1]=packCoderDeflate}
    binary.LittleEndian.PutUint16(b[2:4],uint16(n))
    var total int
    for i:=range n{
     off:=packBlockHeader+i*packBlockEntry
     m:=1 << packBlockMinLog
     if i==n-1{m=last}
     if i%2==0{binary.LittleEndian.PutUint32(b[off:],uint32(m)|packBlockRaw)}else{m/=2;binary.LittleEndian.PutUint32(b[off:],uint32(m))}
     total+=m
     sum:=sha256.Sum256([]byte(fmt.Sprint(i)))
     copy(b[off+4:],sum[:])
    }
    var scratch ma2356TableScratch
    for _,full:=range []int{tbl+total,tbl+total+1,tbl+total-1}{
     for _,split:=range []int{tbl,tbl-1}{
      a,e:=parsePackBlocksCodec(codec,b[:split],full,uint32((1 << packBlockMinLog)*(n-1)+last))
      c,f:=ma2356Parse(codec,b[:split],full,uint32((1 << packBlockMinLog)*(n-1)+last),&scratch)
      wantOK:=full==tbl+total&&split==tbl&&(n>=2||codec==packCodecNative)
      if (e==nil)!=wantOK||fmt.Sprint(e)!=fmt.Sprint(f)||(e==nil&&!reflect.DeepEqual(a,c)){t.Fatal(n,codec,last,full,split,wantOK,e,f)}
     }
    }
   }
  }
 }
}
'''
d.write_text(s)
