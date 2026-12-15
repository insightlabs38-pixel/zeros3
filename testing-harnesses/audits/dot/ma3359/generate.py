from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3348/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func (d *authDeltaBody) prefetchFrames(")
j=s.index("\n// dict rebuilds",i)
v=s[i:j]
q="""	var ids [8]int
	n := 0"""
assert v.count(q)==1
v=v.replace(q,"""	// Shared cache state can change while reading an earlier payload. Do
	// not decide the entire batch in advance when such a cache participates.
	shared := d.c.pc != nil || d.c.fp != nil
	read := func(i int) (job, bool) {
		f := d.hdr.frames[i]
		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return job{}, false
		}
		return job{i: i, buf: buf}, true
	}
	var jobs []job
	var ids [8]int
	n := 0""")
q="""		ids[n] = i
		n++
	}
	if n < 2 {
		return // demand handles the last uncached frame without a throwaway read
	}
	jobs := make([]job, n)
	for k, i := range ids[:n] {
		f := d.hdr.frames[i]
		buf := make([]byte, f.plen)
		if _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
			return
		}
		jobs[k] = job{i: i, buf: buf}
	}"""
assert v.count(q)==1
v=v.replace(q,"""		if shared {
			j, ok := read(i)
			if !ok {
				return
			}
			jobs = append(jobs, j)
		} else {
			ids[n] = i
		}
		n++
	}
	if n < 2 {
		return
	}
	if !shared {
		jobs = make([]job, n)
		for k, i := range ids[:n] {
			j, ok := read(i)
			if !ok {
				return
			}
			jobs[k] = j
		}
	}""")
b.write_text(s[:i]+v+s[j:])
