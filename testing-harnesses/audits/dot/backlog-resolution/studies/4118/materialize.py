import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
a=old.index('func tabixBEDLine(r *bufio.Reader, maxLine int)');b=old.index('func tabixBEDParse(',a)
new='''// tabixBEDLine may borrow r's current buffer for a complete row. Callers
// parse and, when selected, copy the row into their output before the next
// read. A fragmented row remains independently owned.
func tabixBEDLine(r *bufio.Reader, maxLine int) ([]byte, error) {
    p, e := r.ReadSlice('\\n')
    if len(p) > maxLine {
        return nil, fmt.Errorf("Tabix BED: row bound")
    }
    if e != bufio.ErrBufferFull {
        if e == io.EOF && len(p) > 0 {
            return p, nil
        }
        return p, e
    }
    out := append([]byte(nil), p...)
    for {
        p, e := r.ReadSlice('\\n')
        if len(p) > maxLine-len(out) {
            return nil, fmt.Errorf("Tabix BED: row bound")
        }
        out = append(out, p...)
        if e == bufio.ErrBufferFull {
            continue
        }
        if e == io.EOF && len(out) > 0 {
            return out, nil
        }
        return out, e
    }
}
'''
s=old[:a]+new+old[b:]
for needle,replacement in (
 ('min(lim.LineBytes, 65536)','int(min(data.Size(), int64(65536)))'),
 ('min(v.lineBytes, 65536)','int(min(s.hi-s.lo, int64(65536)))'),
):
 assert s.count(needle)==1
 s=s.replace(needle,replacement)
# Format only the new function; untouched single-file lines stay byte-identical.
import subprocess
fn=subprocess.check_output(['gofmt'],input=('package main\n'+new).encode()).decode().split('\n',2)[2]
s=s.replace(new,fn.rstrip()+'\n',1)
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
