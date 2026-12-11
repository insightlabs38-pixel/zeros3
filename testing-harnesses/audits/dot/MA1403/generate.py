from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1400/src/zeros3.go').read_text()
a='type stagedRecord struct {\n\tdata, payload []byte'
assert s.count(a)==1
s=s.replace(a,'type stagedRecord struct {\n\tpayload []byte')
i=s.index('func (s *Store) stageRecordsParallel(')
j=s.index('// publishPack verifies',i)
t=s[i:j]
a='''			if worker.h != nil {
				r.data, r.err = s.casReadH(batch[lo+k].sum, nil, worker.h)
			} else {
				r.data, r.err = read(batch[lo+k].sum)
			}
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			payload, codec := comp.encode(r.data)'''
b='''            var data []byte
            var err error
            if worker.h != nil {
              data,err=s.casReadH(batch[lo+k].sum,nil,worker.h)
            }else{data,err=read(batch[lo+k].sum)}
            if err!=nil{r.err=err;return}
            r.logical=len(data)
            payload,codec:=comp.encode(data)'''
assert t.count(a)==1
t=t.replace(a,b)
a='b.addEncoded(c.sum, r.logical, r.payload, r.codec)'
assert t.count(a)==1
t=t.replace(a,a+'''
            // A completed synchronous append does not retain the slice.
            w.recs[k].payload = nil''')
s=s[:i]+t+s[j:]
(p/'src/zeros3.go').write_text(s)
for f in ('ma1400/src/ma1400_stage_fd_ownership_linux_test.go','ma1401/src/ma1401_stage_ownership_test.go'):
 x=q/f
 (p/'src'/x.name.replace('ma1400','ma1403').replace('ma1401','ma1403')).write_text(x.read_text().replace('MA1400','MA1403').replace('MA1401','MA1403'))
