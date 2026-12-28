from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+(d/'write.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
# Reuse offline-only dispatch. Keep the existing read source and output policy unchanged.
s=s.replace('  n5-read TREE PATH','  n5-write TREE PATH [FILE]              edit a numerical N5 selection in one generation (offline)\n  n5-read TREE PATH',1)
s=s.replace('"n5-show": {2, 2, false}', '"n5-write": {2, 3, true}, "n5-show": {2, 2, false}',1)
s=s.replace('cmd == "n5-read")','cmd == "n5-read" || cmd == "n5-write")',1)
needle='\tcase "n5-show":'
new='''	case "n5-write":
		id, g := tg(arg[0])
		if *expect != 0 {
			if g != 0 && g != *expect { arrayFail(arrayErr("N5 generation and expected head disagree")) }
			g = *expect
		}
		var body []byte
		var e error
		if *fill {
			if len(arg) != 2 { arrayFail(arrayErr("N5 fill takes no file")) }
		} else if len(arg) == 3 {
			f, er := os.Open(arg[2])
			arrayFail(er)
			body, e = io.ReadAll(io.LimitReader(f, arrayMaxRead+arrayMaxMeta+1))
			if ce := f.Close(); e == nil { e = ce }
		} else {
			body, e = io.ReadAll(io.LimitReader(os.Stdin, arrayMaxRead+arrayMaxMeta+1))
		}
		arrayFail(e)
		if int64(len(body)) > arrayMaxRead+arrayMaxMeta { arrayFail(arrayErr("N5 input resource bound")) }
		st, e := s.N5Write(context.Background(), id, g, arg[1], *box, body, *npy, *fill)
		arrayFail(e)
		b, e := json.MarshalIndent(st, "", "  ")
		arrayFail(e)
		fmt.Println(string(b))
'''
s=s.replace(needle,new+needle,1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
