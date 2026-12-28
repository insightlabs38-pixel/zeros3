from pathlib import Path
import sys,difflib,subprocess
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
part=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=('package main\n'+(d/'java.go.part').read_text()).encode()).decode().split('\n',1)[1].lstrip()
s=base.replace('type B2NDInfo struct {',part+'\n\ntype B2NDInfo struct {',1)
old='func (v *n5View) block(coord []int64) ([]byte, []int64, error) {'
assert old in s;s=s.replace(old,old+'\n\tif v.codec == "lz4" {\n\t\treturn v.n5JavaBlock(coord)\n\t}',1)
i=s.index('func (v *n5View) block(');j=s.index('func (v *n5View) readSelection',i)
before=s[i:j];before=before.replace('\tcase "lz4":\n\t\tout, e = n5JavaLZ4(p, n)\n','')
s=s[:i]+before+s[j:]
i=s.index('func (s *Store) N5Write');part=s[i:]
part=part.replace('v.codec != "raw" && v.codec != "gzip" && v.codec != "zstd"','v.codec != "raw" && v.codec != "gzip" && v.codec != "zstd" && v.codec != "lz4"',1)
part=part.replace('var compressor struct{ Level *int }','var compressor struct { Level *int; BlockSize *int }',1)
part=part.replace('level := gzip.DefaultCompression','javaSize := 65536\n\tif v.codec == "lz4" && compressor.BlockSize != nil { javaSize = *compressor.BlockSize }\n\tif v.codec == "lz4" && (javaSize < 64 || javaSize > 1<<25) { return N5Commit{}, arrayErr("Java LZ4 block geometry") }\n\tlevel := gzip.DefaultCompression',1)
old='''enc, e := v.encodeBlock(b, sh, level)
			if e != nil {
				return e
			}'''
new='''var enc []byte
			if v.codec != "lz4" {
				enc, e = v.encodeBlock(b, sh, level)
				if e != nil { return e }
			}'''
assert old in part;part=part.replace(old,new,1)
old='''nn, e := f.WriteAt(enc, 0)
			ce := f.Close()
			if e != nil {
				return e
			}
			if nn != len(enc) {
				return io.ErrShortWrite
			}'''
new='''if v.codec == "lz4" {
				e = v.writeJava(ctx, f, b, sh, javaSize)
			} else {
				var nn int
				nn, e = f.WriteAt(enc, 0)
				if e == nil && nn != len(enc) { e = io.ErrShortWrite }
			}
			ce := f.Close()
			if e != nil { return e }'''
assert old in part;part=part.replace(old,new,1)
s=s[:i]+part
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
