from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4198','TestMA4220').replace('MA4198 ','MA4220 ')
s=s[:s.index('func TestMA4220RepackControls')]
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put('"math"', '"math"\n"os"')
put("s := b4OpenMaint(t, t.TempDir())", """root:=os.Getenv("ZEROS3_MA4220_EXT4")
      if root==""{t.Fatal("need explicit ext4 store fixture path")}
      path,e:=os.MkdirTemp(root,"pack-")
      mustOK(t,e)
      t.Cleanup(func(){mustOK(t,os.RemoveAll(path))})
      s := b4OpenMaint(t, path)""")
put('[]int{512, 16383, 16384, 65536}', '[]int{512, 8192, 16384, 65536}')
put('for _, lim := range []int64{0, 1024, math.MaxInt64} {','''for _,temp:=range []string{"cold","warm"} {
    for _, lim := range []int64{1024, math.MaxInt64} {''')
put('var x, y runtime.MemStats','''resident,pages:=ma4220SetCache(t,st.packs[idx].path,temp)
      var x, y runtime.MemStats''')
put('MA4220 trial size=%d','MA4220 trial temperature=%s resident=%d pages=%d size=%d')
put('n, coverage, lim, round, v, y.TotalAlloc','temp,resident,pages,n, coverage, lim, round, v, y.TotalAlloc')
put('t.Logf("MA4220 exact:', '}\n t.Logf("MA4220 exact:')
b.write_text(s)
