from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index("func (w *consumeLines) Write(");j=s.index("\n}",i)+2
f=s[i:j];a="""n := len(b)
	if len(w.carry) > 0 {
		b = append(w.carry, b...)
		w.carry = nil
	}
	end := w.at + int64(len(w.pend))"""
b="""n := len(b)
	end := w.at + int64(len(w.pend))
	if len(w.carry) > 0 {
		// carry is owned; scan only the new bytes rather than cloning the
		// entire partial line on every fragment. pend owns completed lines.
		i := bytes.IndexByte(b, '\\n')
		if i < 0 {
			w.carry = append(w.carry, b...)
			return n, nil
		}
		if w.stop > 0 && end >= w.stop {
			w.carry = nil
			w.stopped = true
			return n, errConsumeStop
		}
		end += int64(len(w.carry)) + int64(i) + 1
		w.pend = append(w.pend, w.carry...)
		w.pend = append(w.pend, b[:i+1]...)
		w.carry, b = nil, b[i+1:]
	}"""
assert a in f
Path(sys.argv[2]).write_text(s[:i]+f.replace(a,b,1)+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"slices")\n'+f.replace('func (w *consumeLines) Write(', 'func (w *consumeLines) stockWrite2363(',1)+"\n")
