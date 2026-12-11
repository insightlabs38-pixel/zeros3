from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'ma1463/src/zeros3.go').read_text().replace('ma1463','ma1464')
(p/'src/zeros3.go').write_text(base)
s=(p.parent/'ma1463/src/ma1463_test.go').read_text().replace('1463','1464').replace('CompactImplicitEnd','CompactWarmShape')
s=s.replace('t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "0")','t.Setenv("ZEROS3_MANIFEST_CACHE_MIB", "16")')
s=s.replace('for pair := 0; pair < 6; pair++','for pair := 0; pair < 7; pair++')
x='''var pre, post runtime.MemStats'''
assert s.count(x)==1
s=s.replace(x,'''s.mcache.purge()
                warm:=httptest.NewRecorder()
                srv.ServeHTTP(warm,req.Clone(req.Context()))
                if warm.Code!=code||!bytes.Equal(warm.Body.Bytes(),want)||misses!=1{
                    t.Fatal("did not prime exactly one native parsed manifest",g.name,arm,misses,warm.Code)
                }
                misses,ones=0,0
                var pre, post runtime.MemStats''')
s=s.replace('elapsed := time.Since(start)','if misses!=0{t.Fatal("timed request missed the native cache",g.name,misses)}\n elapsed := time.Since(start)')
s=s.replace('const n = 44','const n = 120')
(p/'src/ma1464_test.go').write_text(s)
