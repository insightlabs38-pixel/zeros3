from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1251/src/zeros3.go').read_text().replace('ma1251','ma1256')
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1251/src/ma1251_test.go').read_text().replace('ma1251','ma1256').replace('MA1251BorrowIdleReserve','MA1256NativeVerifyReserve')
t=t.replace('"crypto/sha256"','"crypto/sha256"\n"encoding/json"')
t=t.replace('g1CDCSpecific(t, "layout")','g1CDCSpecific(t, "layout")\n t.Setenv("ZEROS3_MAINT_WORKERS","8")')
t=t.replace('for pair := range 5 {','for pair := range 3 {')
needle='''	if !found {
		t.Fatal("same-pack scan control not selected")
	}

	mustOK(t, s.Close())'''
assert t.count(needle)==1
t=t.replace(needle,''' if !found{t.Fatal("same-pack scan control not selected")}
 ma1231Mode.Store(0)
 ma1256Limit.Store(nil)
 truth,e:=s.Verify(true);mustOK(t,e)
 if !truth.OK(){t.Fatal(truth.Issues)}
 expect,e:=json.Marshal(truth);mustOK(t,e)
	mustOK(t, s.Close())''')
a=t.index('					for _, p := range targets {',t.index('var scans, peers sync.WaitGroup'))
b=t.index('					select {\n					case <-track.started:',a)
t=t[:a]+'''     scans.Go(func(){
      r,e:=s.Verify(true)
      if e!=nil||!r.OK(){t.Errorf("native deep verification differs %v %v",e,r.Issues);return}
      raw,e:=json.Marshal(r)
      if e!=nil||!bytes.Equal(raw,expect){t.Errorf("native Verify receipt differs %v",e)}
     })
'''+t[b:]
t=t.replace('same_foreground=%d','same_foreground=%d verified_chunks=%d').replace('hits, marked, unmarked)', 'hits, marked, unmarked, truth.ChunksChecked)')
(p/'src/ma1256_test.go').write_text(t)
