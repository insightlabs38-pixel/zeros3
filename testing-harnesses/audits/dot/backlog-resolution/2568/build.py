from pathlib import Path
import difflib,sys,subprocess
d=Path(__file__).parent
base=Path(sys.argv[1]).read_text()
def block(start,end):
 i=base.index(start);return base[i:base.index(end,i)]
b=block('func (s *Store) B2NDReadTo','// arrayB2NDWriteFile')
b=b.replace('B2NDReadTo','N5ReadTo').replace('B2NDReadStats','N5ReadStats').replace('B2ND','N5')
a=b.index('rd, v, info, stats, err :=');z=b.index('st := N5ReadStats',a)
b=b[:a]+'''v, err := s.n5Open(tree, gen, at)
 if err != nil {return N5ReadStats{}, err}
 defer v.rd.Close()
 info:=v.info
 sel, err := n5Selection(region, info.Shape, true)
 if err != nil {return N5ReadStats{}, err}
 '''+b[z:]
b=b.replace('v.ts','v.dt.size')
b=b.replace('dt := arrayDType{size: v.dt.size, kind: v.dtype[1]}','dt := v.dt')
b=b.replace('''if v.dtype[0] == '>' {
					arraySwap(b, dt.unit())
				}
''','').replace('''if v.dtype[0] == '>' {
					arraySwap(b, dt.unit())
				}''','')
# Exact original source indentation can differ in the copied historical B2ND implementation.
import re
b=re.sub(r"if v\.dtype\[0\] == '>' \{\s*arraySwap\(b, dt\.unit\(\)\)\s*\}",'',b)
b=b.replace('chunk, block := int64(v.chunk[axis]), int64(v.block[axis])','chunk := v.info.Chunks[axis]')
b=b.replace('''if boundary <= lo+pos {
						boundary += ((endAbs - boundary) / block) * block
					}
''','')
b=re.sub(r'if boundary <= lo\+pos \{\s*boundary \+= \(\(endAbs - boundary\) / block\) \* block\s*\}','',b)
b=b.replace('st.SourceBytes, st.SourceCalls = stats.bytes, stats.calls','st.SourceBytes, st.SourceFiles, st.MissingBlocks = v.bytes, v.files, v.missing')
b=b.replace('source chunk, or block, boundary','source chunk boundary')
b='// N5ReadTo writes canonical C-order numerical elements in bounded sequential\n// stripes. The caller controls the writer; the CLI stages output atomically.\n'+b
atomic=block('func (s *Store) arrayB2NDWriteFile','// ArrayRead gives').replace('arrayB2NDWriteFile','arrayN5WriteFile').replace('B2NDReadStats','N5ReadStats').replace('B2NDReadTo','N5ReadTo').replace('B2ND','N5').replace('.b2nd-output-','.n5-output-')
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+b+atomic).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
a=s.index('\tcase "n5-read":');z=s.index('\tcase "b2nd-show":',a)
old=s[a:z]
new='''	case "n5-read":
		id, g := tg(arg[0])
		if *out != "" {
			st, e := s.arrayN5WriteFile(context.Background(), id, g, arg[1], *box, *npy, *out)
			arrayFail(e)
			b, e := json.Marshal(st)
			arrayFail(e)
			fmt.Println(string(b))
			return
		}
		b, _, e := s.N5Read(context.Background(), id, g, arg[1], *box, *npy)
		arrayFail(e)
		_, e = os.Stdout.Write(b)
		arrayFail(e)
'''
s=s[:a]+new+s[z:]
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
