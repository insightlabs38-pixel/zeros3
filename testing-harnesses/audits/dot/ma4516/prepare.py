from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('TestMA4504PhysicalConcatPacking','TestMA4516RealCorpusPhysicalPacking').replace('MA4504 physical','MA4516 physical').replace('MA4504 wire','MA4516 wire')
i=s.index('f, e := os.Open(os.Getenv("MA4494_TRACE"))')
j=s.index('names := []string',i)
s=s[:i]+'d:=map[string][]ma4494Span{}\n'+s[j:]
s=s.replace('"bufio"\n','').replace('"encoding/json"\n','')
x='files[name] = b\n\t\trows := d[name]'
assert s.count(x)==1
s=s.replace(x,'''files[name] = b
        actual,e:=vx4514Locator(bytes.NewReader(b),int64(len(b)));ok4494(t,e)
        for _,a:=range actual {
            d[name]=append(d[name],ma4494Span{
                Leaf:[][2]int64{{a.Lo,a.Hi}},
                Shas:[]string{fmt.Sprintf("%x",sha256.Sum256(b[a.Lo:a.Hi]))},
            })
        }
        rows := d[name]''')
x='if len(rows) != 128'
assert s.count(x)==1;s=s.replace(x,'if len(rows) < 1200')
# Actual physical holdout: select compression (raw geometry is already LR1104)
# and include the 2 KiB append candidate. Exact full and all selected headers
# still run, so a decision never follows from aggregate byte counters alone.
s=s.replace('[]int64{0, 1024, 4096}', '[]int64{0, 1024, 2048, 4096}')
s=s.replace('[]bool{false, true}','[]bool{true}')
b.write_text(s)
