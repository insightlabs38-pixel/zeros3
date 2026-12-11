from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a='type stagedRecord struct {\n\tdata, payload []byte'
assert s.count(a)==1
s=s.replace(a,'type stagedRecord struct {\n\tpayload       []byte')
a='''r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			payload, codec := comp.encode(r.data)'''
assert s.count(a)==1
s=s.replace(a,'''data, err := read(batch[lo+k].sum)
			if err != nil {
				r.err = err
				return
			}

			r.logical = len(data)
			payload, codec := comp.encode(data)''')
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1395/src/ma1395_stage_retention_test.go').read_text().replace('MA1395','MA1396').replace('StageRetention','StageOwnership')
t=t.replace('"runtime"\n','').replace('"time"\n','')
t=t.replace('defer ma1395Drop.Store(false)','')
t=t.replace('for pair := range 4 {','for pair := range 2 {')
t=t.replace('ma1395Drop.Store(mode == 1)','t.Setenv("ZEROS3_MAINT_WORKERS",fmt.Sprint(mode+1))')
a=t.index('ma1395ExtraHeld.Store(0)')
b=t.index('mustOK(t, e)\n',a)
x=t[a:b]
line=[l for l in x.splitlines() if 'r, e := repackStore' in l]
assert len(line)==1
t=t[:a]+line[0].lstrip()+'\n'+t[b:]
a=t.index('held, coded := ma1395ExtraHeld.Load()')
b=t.index('\n\t\t\t\t}',a)
t=t[:a]+'''t.Logf("MA1396 shape=%s workers=%d pair=%d written=%d",shape,mode+1,pair,r.PacksWritten)'''+t[b:]
assert 'ma1395' not in t
(p/'src/ma1396_stage_ownership_test.go').write_text(t)
