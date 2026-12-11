from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p.parent/'ma1168/src/zeros3.go').read_text()
start=s.index('type ma1168Item struct')
end=s.index('//',start) if False else s.index('func (s *Store) screenRepackBenefit(',start)
f=s[start:end].replace(' hits int\n cost,logical int64',' cost int64').replace('512<<10','256<<10')
s=s[:start]+f+s[end:]
s=s.replace('   c.ma1168Memo.hits++;c.ma1168Memo.logical+=int64(len(data))\n','')
s=s.replace('if ma1168Enabled.Load()&&!opt.DryRun&&opt.Compress&&opt.Recompress&&opt.BlockLog==0&&len(opt.Prefix)==0{','if opt.MinBenefit>0 && !opt.DryRun && opt.Compress && opt.Recompress && opt.BlockLog==0 && len(opt.Prefix)==0 && maintWorkers()==1 {')
a=' if ma1168Memo!=nil{defer func(){ma1168ReuseCount.Store(int64(ma1168Memo.hits));ma1168ReuseBytes.Store(ma1168Memo.logical);ma1168Retained.Store(ma1168Memo.cost)}()}\n'
assert s.count(a)==1
s=s.replace(a,'')
needle='''saved, savedLog := comp.native, comp.blockLog
		comp.native = t == tierCold'''
assert s.count(needle)==1
s=s.replace(needle,'''saved, savedLog := comp.native, comp.blockLog
  if t!=tierHot {
   pm:=comp.ma1168Memo;comp.ma1168Memo=nil
   defer func(){comp.ma1168Memo=pm}()
  }
		comp.native = t == tierCold''')
s=s.replace('ma1168Item','repackProbeEncoding').replace('ma1168Prepared','repackProbeMemo')
s=re.sub(r'\bma1168Memo\b','probeMemo',s)
assert 'ma1168Enabled' not in s and 'ma1168Reuse' not in s and 'ma1168' not in s
s=s.replace('type repackProbeEncoding struct','''// repackProbeMemo owns a bounded subset of the beneficial probe's encodings.
 // It is per repack, never used as proof of source content.
type repackProbeEncoding struct''',1)
(p/'src/zeros3.go').write_text(s)
