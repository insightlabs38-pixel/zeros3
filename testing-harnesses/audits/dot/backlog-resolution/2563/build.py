from pathlib import Path
import difflib,re,sys,subprocess
w=Path('/tmp/zs-resume');d=w/'studies/2563'
base=Path(sys.argv[1]).read_text()
def block(src,start,end):
 return src[src.index(start):src.index(end,src.index(start))]
xz=block((w/'studies/2561/regression_test.go').read_text(),'func xzVLI2558','func TestBacklogNativeXZDelta2561')
xz=xz.replace('xzVLI2558','n5XZVLI').replace('xzSingle2561','n5XZSingle').replace('xzDecode2558','n5XZDecode')
# Existing patchXZ only accepts a subset of LZMA2 properties; preserve the explicit unsupported outcome.
java=block((w/'studies/2562/regression_test.go').read_text(),'func javaLZ42562','func TestBacklogNativeJavaLZ42562').replace('javaLZ42562','n5JavaLZ4')
blosc=block(Path(sys.argv[2]).read_text(),'func arrayBloscDecode','// ---- zstd').replace('arrayBloscDecode','n5BloscDecode')
sel=block(base,'func parseArraySel','func (s arraySel) String').replace('parseArraySel','n5Selection').replace('s.start[i], s.step[i], s.count[i] = lo, st, (hi-lo+st-1)/st','s.start[i], s.step[i] = lo, st\n if hi>lo {s.count[i]=1+(hi-lo-1)/st}')
# Avoid singleton endpoint overflow (MaxInt64 is necessarily outside any valid shape).
sel=sel.replace('hi = lo + 1','if lo == math.MaxInt64 {err = errors.New("index overflows")} else {hi = lo + 1}')
part=(d/'n5.go.part').read_text()+sel+blosc+xz+java
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+part).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('"compress/flate"','"compress/bzip2"\n\t"compress/flate"',1).replace('"hash/crc32"','"hash/crc32"\n\t"hash/crc64"',1)
s=s.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
s=s.replace('  b2nd-show TREE PATH','  n5-show TREE PATH                      inspect an ordinary numerical N5 dataset (offline)\n  n5-read TREE PATH                      read a numerical N5 selection (offline)\n  b2nd-show TREE PATH',1)
s=s.replace('"b2nd-show": {2, 2, false}', '"n5-show": {2, 2, false}, "n5-read": {2, 2, false},\n\t"b2nd-show": {2, 2, false}',1)
s=s.replace('cmd == "b2nd-read")','cmd == "b2nd-read" || cmd == "n5-show" || cmd == "n5-read")',1).replace('B2ND commands use a local store','B2ND and N5 commands use a local store',1)
s=s.replace('case "b2nd-show":','''case "n5-show":
 id, g := tg(arg[0])
		info, e := s.N5Inspect(id, g, arg[1])
		arrayFail(e)
		b, e := json.MarshalIndent(info, "", "  ")
		arrayFail(e)
		fmt.Println(string(b))
	case "n5-read":
		id, g := tg(arg[0])
		b, _, e := s.N5Read(context.Background(), id, g, arg[1], *box, *npy)
		arrayFail(e)
		if *out != "" {
			arrayFail(os.WriteFile(*out, b, 0644))
			return
		}
		_, e = os.Stdout.Write(b)
		arrayFail(e)
	case "b2nd-show":''',1)
(d/'native.formatted.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
