from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestMA2374PipelinedRemoteEdges','TestMA2378PipelinedClientReturn').replace('MA2374 row','MA2378 row')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('[]string{"short-serial","large-serial","large-pipe","whole-pipe"}','[]string{"large-pipe","early-cancel","late-cancel"}')
sub('      _,e=io.ReadFull(resp.Body,out[:len(want)]);mustOK(t,e)\n      var extra [1]byte\n      if _,e=io.ReadFull(resp.Body,extra[:]);e!=io.EOF{t.Fatal("nonempty response tail",e)}','''      original:=len(want)
      switch scenario{case "early-cancel":want=want[:128<<10];case "late-cancel":want=want[:len(want)-(128<<10)]}
      _,e=io.ReadFull(resp.Body,out[:len(want)]);mustOK(t,e)
      if len(want)==original{
       var extra [1]byte
       if _,e=io.ReadFull(resp.Body,extra[:]);e!=io.EOF{t.Fatal("nonempty response tail",e)}
      }''')
sub('for rs.ahead.Load()!=0&&time.Now().Before(limit)', 'for (rs.ahead.Load()!=0||store.pipeStreams.Load()!=0)&&time.Now().Before(limit)') if 'for rs.ahead.Load()!=0&&time.Now().Before(limit)' in s else sub('for rs.ahead.Load()!=0&&time.Now().Before(deadline)','for (rs.ahead.Load()!=0||store.pipeStreams.Load()!=0)&&time.Now().Before(deadline)')
sub('if rs.ahead.Load()!=0{t.Fatal("remote attempts did not settle")}','if rs.ahead.Load()!=0||store.pipeStreams.Load()!=0{t.Fatal("remote attempts or pipelined reader did not settle")}')
sub('expected:=scenario=="large-pipe"||scenario=="whole-pipe"','expected:=true')
Path(sys.argv[2]).write_text(s)
