from pathlib import Path
s=Path("ma864/src/ma864_test.go").read_text().replace("ma864","ma868").replace("MA864","MA868")
s=s.replace('raw, plan, e := ma868PrepareSST(c)','raw, plan, e := repSCparseSSTRecipe(c)').replace('count, w, cpu0 := ma868Calls.Load(), time.Now(), ma868CPU()','count, heads, w, cpu0 := ma868Calls.Load(), ma868Heads.Load(), time.Now(), ma868CPU()')
s=s.replace('t.Logf("MA868 name=', '''wantHead:=0
     if m&1!=0 {wantHead=len(ranges)}
     if delta:=int(ma868Heads.Load()-heads);delta!=wantHead {t.Fatalf("split uses %d want %d",delta,wantHead)}
     t.Logf("MA868 name=''')
s=s.replace("cpu=%d wall=%d B=%d N=%d","cpu=%d wall=%d B=%d N=%d form=%d trailers=%d head_calls=%d")
s=s.replace("z.Mallocs-a.Mallocs)","z.Mallocs-a.Mallocs, plan.Form,len(plan.Trailers),ma868Heads.Load()-heads)")
Path("ma868/src/ma868_test.go").write_text(s)
