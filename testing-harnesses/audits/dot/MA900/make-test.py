from pathlib import Path
s=Path("ma899/src/ma899_test.go").read_text().replace("ma899","ma900").replace("MA899","MA900")
s=s.replace("TestMA900SignedSQLiteBodyOnly","TestMA900SignedSQLiteRoster")
s=s.replace('[]string{"ordinary4k", "overflow4k", "overflow16k", "overflow64k"}','[]string{"small_pages_wide","ordinary_wide","small_control"}')
a=s.index("if len(plain) == 0");j=s.index("d := sha256.Sum256",a)
s=s[:a]+'if len(plain)==0 {t.Fatal("no ordinary pages")}\n'+s[j:]
s=s.replace('[]string{"body4k", "head4k", "large64k"}','[]string{"small4k","large64k"}')
s=s.replace('if lane != "head4k"','if lane != "small4k"')
s=s.replace("ma900Bodies.Load()","ma900Roster.Load()")
a=s.index("if l.s.rep.rangeReads.Load()-nr");j=s.index("t.Logf(",a)
s=s[:a]+'''if l.s.rep.rangeReads.Load()-nr!=16 || (arm==0 && body!=0) || (arm==1&&body!=16){t.Fatalf("range roster calls %d",body)}
    '''+s[j:]
s=s.replace("ps=%d bodies=%d","ps=%d roster=%d nodes=%d").replace("p.pageSize, body, ec","p.pageSize, body,len(p.nodes),ec")
assert "nodes=%d" in s and "small_pages_wide" in s
Path("ma900/src/ma900_test.go").write_text(s)
