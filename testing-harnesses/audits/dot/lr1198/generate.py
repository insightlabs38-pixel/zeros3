from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="5736ad95d5420cb69fd99a383ef814017eb63585"
s=raw.decode().replace("LR1196","LR1198").replace("lr1196","lr1198").replace("SharedPacedPeers","AnchoredPacedPeers")
s=s.replace('"runtime"','"runtime"\n "runtime/debug"')
s=s.replace("120*time.Second","200*time.Second")
s=s.replace("var mode, mbps, written atomic.Int64","var mode, mbps, written atomic.Int64\n var fixture,encoded []byte")
i=s.index("\n\t\t\tdefault:",s.index("case 2, 3:"))
s=s[:i]+'''
            case 4:
                if !bytes.Equal(payload,fixture) {out.WriteHeader(500);return}
                payload=encoded
                out.Header().Set("Content-Encoding","gzip")
                out.Header().Set("Content-Length",strconv.Itoa(len(payload)))
'''+s[i:]
a=s.index('\t\t\tpace.Lock()\n            next=maxTimeLR1198')
b=s.index('\n\t\t\tn, e := out.Write',a)
s=s[:a]+'''            if rate!=0{
                pace.Lock()
                // One origin for the aggregate payload burst. Waking
                // late never resets the phase or compounds sleep error.
                if next.IsZero(){next=time.Now()}
                next=next.Add(time.Duration(int64(after-sent)*8000/rate))
                limit:=next
                pace.Unlock()
                if rest:=time.Until(limit);rest>0{time.Sleep(rest)}
            }'''+s[b:]
a=s.index("\th2 := httptest.NewUnstartedServer")
b=s.index("\titems := make",a)
server=s[a:b]
s=s[:a]+s[b:]
s=s.replace('want := sha256.Sum256(stock)','''want := sha256.Sum256(stock)
    fixture=bytes.Clone(stock)
    var compressed bytes.Buffer
    pre,err:=gzip.NewWriterLevel(&compressed,gzip.BestSpeed)
    mustOK(t,err)
    _,err=pre.Write(fixture)
    mustOK(t,err)
    mustOK(t,pre.Close())
    encoded=bytes.Clone(compressed.Bytes())
    '''+server+'''
    previousGC:=debug.SetGCPercent(35)
    defer debug.SetGCPercent(previousGC)
    for _,gc:=range []int{35,150}{
        debug.SetGCPercent(gc)''')
s=s.replace('[]int64{100,400,1000}','[]int64{0,100,400,1000}')
s=s.replace('for k:=range 4{\n                    arm:=(round+k+4)%4','for k:=range 5{\n                    arm:=(round+k+5)%5')
s=s.replace('if arm==0||arm==3{m=0}','if arm==0||arm==4{m=0};if arm==3{m=4}')
s=s.replace('LR1198 rate=%d clients=', 'LR1198 gc=%d rate=%d clients=')
s=s.replace('writer_new=%d peak=%d",rate','writer_new=%d peak=%d gc_count=%d",gc,rate')
s=s.replace('starts,peak.Load())','starts,peak.Load(),after.NumGC-before.NumGC)')
s=s.replace('startNew,peak.Load())','startNew,peak.Load(),after.NumGC-before.NumGC)')
s=s.replace('\n\tfor arm := range 4','\n    }\n\tfor arm := range 5')
s=s[:s.index("func maxTimeLR1198")]
q.write_text(s)
