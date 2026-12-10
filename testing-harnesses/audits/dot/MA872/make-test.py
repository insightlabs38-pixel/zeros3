from pathlib import Path
s=Path("ma867/src/ma867_test.go").read_text().replace("ma867","ma872").replace("MA867","MA872").replace("\"bytes\"","\"bytes\"\n \"io\"\n \"runtime/debug\"")
i=s.index("for r := range 9 {");j=s.index("\n\t\t})",i)
a=s[i:j]
a=a.replace("for r := range 9 {","""for _,gc:=range []int{72,-1} {
      prev:=debug.SetGCPercent(gc)
      for r := range 9 {""")
old='''got := l.read("wide.sst", rng)
					if !bytes.Equal(got, b) {
						t.Fatal("whole differs")
					}'''
assert old in a
a=a.replace(old,'''rd:=l.s.openObjectReader(l.man("wide.sst"),rng)
      h:=sha256.New()
      var got int
      for {
       chunk,e:=rd.next()
       if e==io.EOF {break}
       mustOK(t,e)
       got+=len(chunk)
       _,_=h.Write(chunk)
      }
      rd.close()
      if got!=len(b) || !bytes.Equal(h.Sum(nil),d[:]) {t.Fatal("whole hash or length differs")}''')
a=a.replace("N=%d\",","N=%d gc=%d numgc=%d\",")
a=a.replace("z.Mallocs-a.Mallocs)","z.Mallocs-a.Mallocs,gc,z.NumGC-a.NumGC)")
a+="\n debug.SetGCPercent(prev)\n}"
s=s[:i]+a+s[j:]
s=s.replace("func TestMA872NativeWideSSTWholeCost(", "func TestMA872NativeWideSSTStreamingWholeCost(")
Path("ma872/src/ma872_test.go").write_text(s)
