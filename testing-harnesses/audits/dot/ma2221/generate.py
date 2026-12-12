from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2220/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
needle='owners := map[int32]map[string]struct{}{}'
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 var memo []ma2221MemoRow
 if capN:=int(ma2221Entries.Load());capN>0{memo=make([]ma2221MemoRow,capN)}
''')
needle='''loc,ok:=st.lookup(sum)
   if !ok||st.packs[loc.pack].tier!=tierCold{return}'''
assert q.count(needle)==1
q=q.replace(needle,'''p:=int32(-1)
   if len(memo)==0 {
    ma2221Probes.Add(1)
    if loc,ok:=st.lookup(sum);ok{p=loc.pack}
   }else{
    idx:=binary.LittleEndian.Uint64(sum[:8])&uint64(len(memo)-1)
    x:=&memo[idx]
    if x.valid&&x.sum==sum{
     p=x.pack;ma2221Hits.Add(1)
    }else{
     ma2221Probes.Add(1)
     if loc,ok:=st.lookup(sum);ok {
      p=loc.pack
      *x=ma2221MemoRow{sum:sum,pack:p,valid:true}
     }
    }
   }
   if p<0||st.packs[p].tier!=tierCold{return}''')
a0=q.index('rr, err := s.reachabilityScanOpts')
z0=q.index('var cands []offloadMember',a0)
q=q[:a0]+q[a0:z0].replace('owners[loc.pack]','owners[p]')+q[z0:]
p.write_text(s[:a]+'''type ma2221MemoRow struct{sum [32]byte;pack int32;valid bool}
var ma2221Entries atomic.Int32
var ma2221Hits,ma2221Probes atomic.Int64

'''+q+s[z:])
