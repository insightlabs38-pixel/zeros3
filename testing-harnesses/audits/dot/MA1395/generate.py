from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='type stagedRecord struct {'
assert s.count(a)==1
s=s.replace(a,'''var ma1395Drop atomic.Bool
var ma1395ExtraHeld,ma1395Coded atomic.Int64

'''+a)
a='''r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			payload, codec := comp.encode(r.data)'''
assert s.count(a)==1
s=s.replace(a,'''data,err:=read(batch[lo+k].sum)
            if err!=nil{r.err=err;return}
            if !ma1395Drop.Load(){r.data=data}
            r.logical=len(data)
            payload,codec:=comp.encode(data)''')
i=s.index('func (s *Store) stageRecordsParallel(')
a='''		return out
	}
	type window struct'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''        var wasted,n int64
        for _,r:=range out{
           if r.err==nil&&r.codec!=packCodecRaw{
              n++
              wasted+=int64(cap(r.data))
           }
        }
        ma1395Coded.Add(n)
        for{
           old:=ma1395ExtraHeld.Load()
           if old>=wasted||ma1395ExtraHeld.CompareAndSwap(old,wasted){break}
        }
		return out
	}
	type window struct''',1)
(p/'src/zeros3.go').write_text(s)
