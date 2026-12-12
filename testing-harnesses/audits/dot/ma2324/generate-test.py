from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestMA2317VerifiedSpanLifecycle','TestMA2324SpanCacheAccounting').replace('"crypto/sha256"','"crypto/sha256"\n"encoding/json"')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
repl('t.Setenv("ZEROS3_CHUNK_CACHE_MIB","")','''t.Setenv("ZEROS3_CHUNK_CACHE_MIB","")
 statsPath:=filepath.Join(t.TempDir(),"stats.jsonl")
 t.Setenv("ZEROS3_READ_CACHE_STATS",statsPath)
 checkDump:=func(s *Store,enabled,nonzero bool){
  mustOK(t,os.WriteFile(statsPath,nil,0600))
  s.dumpReadCacheStats()
  raw,e:=os.ReadFile(statsPath);mustOK(t,e)
  var parts map[string]json.RawMessage
  mustOK(t,json.Unmarshal(raw,&parts))
  if len(parts)!=2&&len(parts)!=3 || len(parts["manifest"])==0 || len(parts["chunk"])==0 {t.Fatal("stats layout",string(raw))}
  var ch chunkCacheStats
  mustOK(t,json.Unmarshal(parts["chunk"],&ch))
  if !enabled {
   if len(parts)!=2||len(parts["verified_span"])!=0||ch.Budget!=2<<20{t.Fatal("local-only schema changed",string(raw))}
   return
  }
  if len(parts)!=3 {t.Fatal("missing enabled span stats",string(raw))}
  var sp spanCacheStats
  mustOK(t,json.Unmarshal(parts["verified_span"],&sp))
  if sp.Budget!=256<<10||ch.Budget+sp.Budget!=2<<20||sp.Bytes<0||sp.Bytes>sp.Budget{
    t.Fatal("reported budget changed",string(raw))
  }
  if (sp.Entries>0)!=nonzero||(sp.Bytes>0)!=nonzero{t.Fatal("bad span occupancy",string(raw))}
 }''')
repl('mustOK(t,local.CreateBucket("b"))','checkDump(local,false,false)\n mustOK(t,local.CreateBucket("b"))')
repl('if s.ccache.spans.bytes!=0{t.Fatal("fresh Store inherited cached spans")}','if s.ccache.spans.bytes!=0{t.Fatal("fresh Store inherited cached spans")}\n checkDump(s,true,false)')
repl('n0:=rs.snapshot().Gets','checkDump(s,true,true)\n n0:=rs.snapshot().Gets')
repl('t.Fatal("global read cache purge left narrow data",sh.bytes)}\n sh.mu.Unlock()','t.Fatal("global read cache purge left narrow data",sh.bytes)}\n sh.mu.Unlock()\n checkDump(s,true,false)')
Path(sys.argv[2]).write_text(s)
