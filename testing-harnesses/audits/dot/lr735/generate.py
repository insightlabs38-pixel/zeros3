from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('\tcdcMinChunkSize    = 16 * 1024')
b=s.index('\n\n',a)
const=s[a:b]
a=s.index('var gearTable = buildGearTable()')
b=s.index('// cdcChunker turns',a)
out='''package main
import ("compress/gzip";"crypto/sha256";"encoding/binary";"fmt";"io";"os")
const (
'''+const+'\n)\n'+s[a:b]+'''
func main(){
 if len(os.Args)!=4{panic("scan INPUT gzip|plain OUTPUT")}
 f,e:=os.Open(os.Args[1]);if e!=nil{panic(e)}
 defer f.Close()
 var r io.Reader=f
 if os.Args[2]=="gzip"{z,e:=gzip.NewReader(f);if e!=nil{panic(e)};defer z.Close();r=z}
 data,e:=io.ReadAll(io.LimitReader(r,512<<20));if e!=nil{panic(e)}
 if len(data)>=512<<20{panic("fixture too large")}
 out,e:=os.Create(os.Args[3]);if e!=nil{panic(e)}
 var row [36]byte
 var n,b int
 for b<len(data){
  z:=findCDCBoundary(data[b:])
  h:=sha256.Sum256(data[b:b+z]);copy(row[:32],h[:])
  binary.LittleEndian.PutUint32(row[32:],uint32(z));if _,e:=out.Write(row[:]);e!=nil{panic(e)}
  n++;b+=z
 }
 if e:=out.Close();e!=nil{panic(e)}
 fmt.Printf("%s mode=%s bytes=%d refs=%d sha=%x\\n",os.Args[1],os.Args[2],b,n,sha256.Sum256(data))
}
'''
Path(sys.argv[2]).write_text(out)
