from pathlib import Path
import re,sys,hashlib
p=Path(sys.argv[1]);s=p.read_text();assert hashlib.sha256(p.read_bytes()).hexdigest()=='7919377f397b17e156f183c3cb35de22812228d5f316a9194499e73effe4c51f'
def extract(name):
 a=s.index(name);m=re.search(r'\n(?:func |type |const |var )',s[a+1:]);return s[a:a+1+m.start()]
parts=[extract(x) for x in ('func decodeHexSHA256(','func nsParseUUID(','func typedJSONText(','func exactJSON(')]
a=s.index('type RecordsKnownChunk struct');b=s.index('// RecordsInventory verifies',a);parts.append(s[a:b])
a=s.index('func writeRecordsKnownInventory');b=s.index('// RecordsExport writes',a);parts.append(s[a:b])
alg=Path('studies/5187/algorithm.inc').read_text();native=Path('studies/5187/native.inc').read_text();native=native[:native.index('// CLI operators') if '// CLI operators' in native else native.index('// Operators exchange')]
main=r'''
func main(){
 var inv [2]*RecordsKnownInventory;var raw [2][]byte
 for i,n:=range []string{"go1270.inventory","go1275.inventory"}{b,e:=os.ReadFile(filepath.Join(os.Args[1],n));if e!=nil{panic(e)};raw[i]=b;inv[i],e=readRecordsKnownInventory(bytes.NewReader(b));if e!=nil{panic(e)}}
 key:=sha256.Sum256([]byte("ZeroS3 reference session\x00\x00\x00\x00"))
 for i,b:=range inv{a:=inv[1-i];var w bytes.Buffer;if e:=WriteRecordsInventorySketch(&w,b,key,1024);e!=nil{panic(e)}
  v,e:=ReconcileRecordsInventorySketch(a,bytes.NewReader(w.Bytes()),1024,10000);if e!=nil{panic(e)}
  var got bytes.Buffer;if e=writeRecordsKnownInventory(&got,v);e!=nil||!bytes.Equal(got.Bytes(),raw[i]){panic("receipt")}
  if _,e=ReconcileRecordsInventorySketch(a,bytes.NewReader(w.Bytes()),1023,10000);e==nil{panic("budget")}
  bad:=bytes.Clone(w.Bytes());bad[len(bad)-1]^=1;if _,e=ReconcileRecordsInventorySketch(a,bytes.NewReader(bad),1024,10000);e==nil{panic("seal")}
  var short bytes.Buffer;if e=WriteRecordsInventorySketch(&short,b,key,512);e!=nil{panic(e)}
  if _,e=ReconcileRecordsInventorySketch(a,bytes.NewReader(short.Bytes()),512,10000);e==nil{panic("short")}
  fmt.Printf("receipt=%d sketch=%d exact=true budget/seal/partial refused\n",len(raw[i]),w.Len())
 }
}
'''
prefix='''package main
import("bufio";"bytes";"container/heap";"crypto/hmac";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"fmt";"io";"math";"math/bits";"os";"path/filepath";"slices";"strconv";"unicode/utf8")
var errRecords=fmt.Errorf("records")
'''
Path(sys.argv[2]).write_text(prefix+'\n'.join(parts)+alg+'\n'+native+'\n'+main)
