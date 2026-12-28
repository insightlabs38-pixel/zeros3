from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+(d/'convert.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
old='func (v *n5View) block(coord []int64) ([]byte, []int64, error) {'
assert old in s
s=s.replace(old,old+'\n\treturn v.blockWithProof(coord, nil)\n}\n\nfunc (v *n5View) blockWithProof(coord []int64, proof *n5BodyProof) ([]byte, []int64, error) {',1)
i=s.index('func (v *n5View) blockWithProof')
a=s.index('\tp := b[h:]\n',i)
s=s[:a]+s[a:].replace('\tp := b[h:]\n','\tp := b[h:]\n\tif proof != nil {\n\t\t*proof = n5BodyProof{int64(h), int64(len(p)), sha256.Sum256(p)}\n\t}\n',1)
s=s.replace('  n5-read TREE PATH','  n5-to-zarr TREE PATH DEST_TREE DEST_PATH convert to a Zarr v3 dataset in a new/empty tree path (offline)\n  n5-read TREE PATH',1)
s=s.replace('"n5-show": {2, 2, false}', '"n5-to-zarr": {4, 4, true}, "n5-show": {2, 2, false}',1)
s=s.replace('cmd == "n5-read")','cmd == "n5-read" || cmd == "n5-to-zarr")',1)
s=s.replace('\tcase "n5-show":','''	case "n5-to-zarr":
		id, g := tg(arg[0])
		st, e := s.N5ToZarr(context.Background(), id, g, arg[1], arg[2], *expect, arg[3])
		arrayFail(e)
		b, e := json.MarshalIndent(st, "", "  ")
		arrayFail(e)
		fmt.Println(string(b))
	case "n5-show":''',1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
