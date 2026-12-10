from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func (d *repPQdecoder) readValues(')
b=s.index('// dictOf returns',a)
q=s[a:b]
o='r := repPQnewRecs(cs.spec)'
assert q.count(o)==1
q=q.replace(o,o+'''
    if ma1077Mode.Load()&1!=0&&k>0&&r.fixed>0&&k<=1<<20/r.fixed&&int64(k)<=d.lim.MaxPage/int64(r.fixed) {
        r.buf=make([]byte,0,k*r.fixed)
    }''',1)
s=s[:a]+q+s[b:]
a=s.index('func (d *repPQdecoder) pagePrep(')
b=s.index('// Port source: zeros3-z3/parquetz3/decode.go\n// seg rebuilds',a)
q=s[a:b]
o='return &repPQpageJob{s: s, rec: rec, levels: levels, values: values}, nil'
assert q.count(o)==1
q=q.replace(o,'''return &repPQpageJob{s:s,rec:rec,levels:levels,values:values,borrowed:s.Kind==repPQSegDict&&s.DictExplicit},nil''',1)
o='type repPQpageJob struct {'
assert q.count(o)==1
q=q.replace(o,o+'\n borrowed bool // only explicit dict payloads are returned directly by a getter',1)
o='\t\tpayload = append(append(make([]byte, 0, len(levels)+len(v)), levels...), v...)'
assert q.count(o)==1
q=q.replace(o,'''
        if ma1077Mode.Load()&4!=0 {
          n:=len(levels)+len(v)
          if int64(n)!=int64(pg.Comp){return nil,repPQrecipeErr("page payload is %d bytes, its header says %d",n,pg.Comp)}
          b:=make([]byte,0,len(s.Hdr)+n)
          return append(append(append(b,s.Hdr...),levels...),v...),nil
        }
'''+o,1)
s=s[:a]+q+s[b:]
o='j.values, j.levels = bytes.Clone(j.values), bytes.Clone(j.levels) // the stream cursors reuse their buffers for the next page'
assert s.count(o)==1
s=s.replace(o,'''if ma1077Mode.Load()&2==0 {
        j.values,j.levels=bytes.Clone(j.values),bytes.Clone(j.levels)
    } else if j.borrowed {
        j.values=bytes.Clone(j.values)
    }''',1)
(p/'src'/'zeros3.go').write_text(s)
