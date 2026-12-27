from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("2346","2359")
# Preserve fixture path from the original study; use the production gather for all three arms.
s=s.replace('dir:="/tmp/zs-resume/studies/2359"','dir:="/tmp/zs-resume/studies/2346"')
a=s.index("func gatherCached2359(");b=s.index("func readSelMeter2359(",a)
s=s[:a]+s[b:]
s=s.replace("dec:f.dec}","dec:f.dec,decFixed:f.dec!=nil&&f.rd!=nil&&f.dec.owner==f.rd&&f.over==nil}")
s=s.replace("if after{e=gatherCached2359(a,m,a.chain,a.chunk,origin,s,out,&st)}else{e=a.gather(m,a.chain,a.chunk,origin,s,out,&st)}","if st.decFixed!=after{panic(\"fixed cache binding\")};e=a.gather(m,a.chain,a.chunk,origin,s,out,&st)")
s=s.replace("if arm>0{f.dec=&arrayDecoded{m:map[string][]byte{}}}","if arm>0{f.dec=&arrayDecoded{m:map[string][]byte{}};if arm==2{f.dec.owner=f.rd}}")
s=s.replace("f.dec=&arrayDecoded{m:map[string][]byte{}};a,e:=f.array","f.dec=&arrayDecoded{owner:f.rd,m:map[string][]byte{}};a,e:=f.array")
s=s.replace(' "slices"\n','').replace(' "time"\n',' "time"\n "errors"\n')
a=' v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}'
b=''' // Native layout change exercises the production source-cache creation, not just the meter.
 l,e:=s.ArrayChange(t.Context(),ArrayChange{Tree:root.Tree,Path:"air",Expect:next.Generation,Keep:3,Layout:&ArrayLayout{Chunks:[]int64{8,25,53}}});must(e)
 got,_,e:=s.ArrayRead(root.Tree,l.Generation,"air","0:8,0:5,0:5",false);must(e);if !bytes.Equal(got,donor){t.Fatal("native relayout selected data")}
 before,_,e:=s.ArrayRead(root.Tree,next.Generation,"air","",false);must(e)
 after,_,e:=s.ArrayRead(root.Tree,l.Generation,"air","",false);must(e);if !bytes.Equal(before,after){t.Fatal("native exact entire relayout")}
 oldFull,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","",false);must(e);if sha(oldFull)!=meta.FullSHA{t.Fatal("old full source")}
 // Unbound/mutable caches retain the original underlying read failure behavior.
 bad:=arrayError2359{};probe:=ArrayReadStats{dec:&arrayDecoded{m:map[string][]byte{fmt.Sprint(a.path,[]int64{0,0,0}):{1}}}}
 if e=a.gather(bad,a.chain,a.chunk,[]int64{0,0,0},sel,nil,&probe);!errors.Is(e,errArrayProbe2359){t.Fatal("unbound read error",e)}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}'''
assert a in s;s=s.replace(a,b,1)
s+='\nvar errArrayProbe2359=errors.New("private read failure")\ntype arrayError2359 struct{}\nfunc(arrayError2359)size()int64{return 1}\nfunc(arrayError2359)readAt(off,n int64)([]byte,error){return nil,errArrayProbe2359}\n'
Path(sys.argv[2]).write_text(s)
