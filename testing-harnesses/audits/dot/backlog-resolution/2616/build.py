from pathlib import Path
import difflib
base=Path('/workspace/scratch/59970b1bf780/zs-2613-src/zeros3.go').read_text()
old='''			_, err = io.CopyBuffer(struct{ io.Writer }{os.Stdout}, struct{ io.Reader }{io.NewSectionReader(rd, int64(off), n)}, make([]byte, exportWindow))
'''
new='''			// Only a complete snapshot body can use forward assembly. Arbitrary
			// ranges and typed roots retain their existing reader and buffering.
			if f, ok := rd.(*SnapshotFile); ok && off == 0 && n == size {
				used, e := f.tryArchiveForward(func(p []byte, _ int64) error {
					n, err := os.Stdout.Write(p)
					if err == nil && n != len(p) {
						return io.ErrShortWrite
					}
					return err
				})
				if used || e != nil {
					err = e
					break
				}
			}
'''+old
assert base.count(old)==1
s=base.replace(old,new,1)
Path('studies/2616/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
