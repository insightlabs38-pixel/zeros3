from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2348'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('MA2348ProfileWarmOffloadedReads','MA2353ProfileBoundedClient').replace('MA2348 row','MA2353 row').replace('MA2348_PROFILES','MA2353_PROFILES')
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('for arm := range 1 {','for arm := range 2 {')
repl('tarPath+"-"+kind+".pprof"','tarPath+"-"+kind+fmt.Sprintf("-client-%d.pprof",mode)')
repl('var prof *os.File','''var clientBuffers [][]byte
                                                if mode==1 {
                                                  size:=4096
                                                  if kind=="whole"{size=260<<10}
                                                  clientBuffers=make([][]byte,workers)
                                                  for i:=range clientBuffers{clientBuffers[i]=make([]byte,size)}
                                                }
                                                var prof *os.File''')
repl('for range workers {','for worker:=range workers {')
repl('body, e := io.ReadAll(resp.Body)','''var body []byte
                                                                        if mode==0{
                                                                          body,e=io.ReadAll(resp.Body)
                                                                        }else{
                                                                          body=clientBuffers[worker][:len(want)]
                                                                          _,e=io.ReadFull(resp.Body,body)
                                                                          if e==nil{
                                                                            var extra [1]byte
                                                                            _,tail:=io.ReadFull(resp.Body,extra[:])
                                                                            if tail!=io.EOF{e=fmt.Errorf("extra response byte or non-EOF trailer: %v",tail)}
                                                                          }
                                                                        }''')
d.write_text(s)
