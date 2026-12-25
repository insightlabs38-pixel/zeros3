"""Private scalar decoder experiment. Generate both variants from the same
source, including their own independent state pools. Exact comparison of
all outputs. Nothing from this lab is linked into normal builds."""
from pathlib import Path
import re,sys
s=Path('zeros3.go').read_text()
s=s[s.index('// An inflate table entry'):s.index('// 4b2. LZRC')]
head='''package main
import("bytes";"compress/flate";"crypto/sha256";"encoding/binary";"errors";"fmt";"math/bits";"os";"path/filepath";"runtime";"sync";"syscall";"time")
'''
a=s.index('func infFast(')
b=s.index('if e&infExc != 0',a)
loop=s[a:b]
lit=r'buf >>= e & 63\s+n -= uint\(e & 31\)\s+out\[op\] = byte\(e >> 16\)\s+op\+\+'
# Preserve the first length for the slow decoder. Use bits 8..11 to
# shift by the combined length, and bit 6 to increase output advance.
loop,n=re.subn(lit,'''take:=(e>>8)&15
buf >>= take
n -= uint(take)
binary.LittleEndian.PutUint16(out[op:],uint16(e>>16))
op+=1+int(e>>6&1)''',loop)
assert n==3
trial=s[:a]+loop+s[b:]
trial=trial.replace('return lens[256] != 0 &&','ok:=lens[256] != 0 &&')
offset=trial.rindex('}')
trial=trial[:offset]+'''
    if ok {
        for i,a:=range st.lit[:1<<infLitBits]{
            if a&infLit==0 || a&31>=infLitBits{continue}
            b:=st.lit[i>>(a&31)]
            if b&infLit!=0 && (a&31)+(b&31)<=infLitBits{
                st.lit[i]=(a+((b&31)<<8)) | 1<<6 | ((b&0xff0000)<<8)
            }
        }
    }
    return ok
'''+trial[offset:]
trial=re.sub(r'\b(inf\w*|errInflate)\b',r'pair_\1',trial)
tail='''
func cpu()int64{
 var r syscall.Rusage
 if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func run(name string,raw []byte,level,size int){
 var blocks [][]byte
 w,e:=flate.NewWriter(nil,level);if e!=nil{panic(e)}
 stored:=0
 for off:=0;off<len(raw);off+=size{
    var buf bytes.Buffer
    w.Reset(&buf)
    if _,e:=w.Write(raw[off:min(len(raw),off+size)]);e!=nil{panic(e)}
    if e:=w.Close();e!=nil{panic(e)}
    blocks=append(blocks,buf.Bytes());stored+=buf.Len()
 }
 fmt.Printf("name=%s raw=%d sha=%x block=%d level=%d stored=%d\\n",name,len(raw),sha256.Sum256(raw),size,level,stored)
 repeats:=(48<<20)/len(raw)+1
 dst:=make([]byte,size)
 for index,arm:=range "ABABBABAAB" {
    decode:=inflateExact
    if arm=='B'{decode=pair_inflateExact}
    runtime.GC()
    start:=time.Now();u:=cpu()
    for range repeats{
        for k,b:=range blocks{
            off:=k*size
            want:=raw[off:min(off+size,len(raw))]
            out:=dst[:len(want)]
            if err:=decode(out,b,nil);err!=nil||!bytes.Equal(want,out){panic(fmt.Sprintf("decoder %c %s %d: %v",arm,name,off,err))}
        }
    }
    elapsed:=cpu()-u
    wall:=time.Since(start)
    if index>=2{ fmt.Printf("trial=%d arm=%c cpuNS=%d wallNS=%d MBs=%.2f bytes=%d\\n",index-2,arm,elapsed,wall.Nanoseconds(),float64(len(raw)*repeats)/wall.Seconds()/1e6,len(raw)*repeats) }
 }
}
func main(){
 runtime.GOMAXPROCS(1)
 for _,file:=range []string{"pkg/tool/linux_amd64/compile","zeros3.go","pkg/tool/linux_amd64/asm","bin/go"}{
    name:=file
    if file!="zeros3.go"{name=filepath.Join(runtime.GOROOT(),file)}
    b,e:=os.ReadFile(name);if e!=nil{panic(e)}
    run(file,b,1,4<<20)
    run(file,b,6,64<<10)
 }
}
'''
Path(sys.argv[1]).write_text(head+s+'\n'+trial+'\n'+tail)
