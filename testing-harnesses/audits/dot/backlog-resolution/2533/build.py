from pathlib import Path
import subprocess,difflib
p=Path(__file__).parent
base=p.parent/'2105/final/zeros3.go'
s=base.read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
once('cfg.cname != "lz4" && cfg.cname != "lz4hc" && cfg.cname != "zstd"', 'cfg.cname != "lz4" && cfg.cname != "lz4hc" && cfg.cname != "zstd" && cfg.cname != "blosclz"')
once('comp := byte(1)\n\tif o.cname == "zstd" {','comp := byte(1)\n\tif o.cname == "blosclz" {\n\t\tcomp = 0\n\t}\n\tif o.cname == "zstd" {')
once('switch o.cname {\n\t\tcase "lz4":','switch o.cname {\n\t\tcase "blosclz":\n\t\t\tcoded = arrayEncodeBloscLZ(plain)\n\t\tcase "lz4":')
once('switch flags >> 5 {\n\t\t\tcase 1:', 'switch flags >> 5 {\n\t\t\tcase 0:\n\t\t\t\tif err := arrayDecodeBloscLZ(dest, raw); err != nil { return bad(fmt.Sprintf("decode split: %v",err)) }; continue\n\t\t\tcase 1:')
new=(p.parent/'2532/decoder.go').read_text().split('import "fmt"',1)[1].replace('decodeBloscLZ2532','arrayDecodeBloscLZ').replace('encodeBloscLZ2532','arrayEncodeBloscLZ')
once('func arrayBloscDecode(b []byte, want int64) ([]byte, error) {',new+'\nfunc arrayBloscDecode(b []byte, want int64) ([]byte, error) {')
(p/'native.patch').write_text(''.join(difflib.unified_diff(base.read_text().splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
print('patch lines',len((p/'native.patch').read_text().splitlines()))
