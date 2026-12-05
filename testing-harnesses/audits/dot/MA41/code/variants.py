from pathlib import Path
import sys
def change(s,a,b):
 if s.count(a)!=1:raise ValueError((s.count(a),a))
 return s.replace(a,b)
def uv(s):
 return change(s,'if n != len(binary.AppendUvarint(nil, v)) {\n\t\treturn 0, repZSbadIR("non-minimal varint")','if n != max(1, (bits.Len64(v)+6)/7) {\n\t\treturn 0, repZSbadIR("non-minimal varint")')
def lazy(s):
 a=s.index('func repSeekSection('); b=s.index('// repSeekParse',a)
 p=s[a:b]
 p=change(p,'bad := fmt.Errorf("%w: seek index", errRepCorrupt)', 'bad := func() error { return fmt.Errorf("%w: seek index", errRepCorrupt) }')
 assert p.count('return nil, nil, bad')==2
 p=p.replace('return nil, nil, bad','return nil, nil, bad()')
 return s[:a]+p+s[b:]
def narrow(s):
 a=s.index('func (z *zsSeek) readRange('); b=s.index('func (z *zsSeek) block(',a)
 part=s[a:b]
 part=change(part,'''tr.Restarts++
			}
			err = z.block''','''tr.Restarts++
			}
			// A single explicit block needs no speculative plaintext beyond itself.
			if last == i+1 && rf.model == nil {
				pw.narrow = true
			}
			err = z.block''')
 return s[:a]+part+s[b:]
def tables(s):
 a=s.index('func (z *zsSeek) state('); b=s.index('func repGTdeltaVarint',a)
 p=s[a:b]
 p=change(p, 'for x, j := range def {\n\t\t\tif j >= 0 {', 'for x := range def {\n\t\t\tif j := def[x]; j >= 0 {')
 p=change(p,'''st.fse[x], def[x] = tabs[x], -1''','''// A definition has up to three tables; later entries with
				// this same source block can use the completed parse.
				for y := x; y < len(def); y++ {
					if def[y] == j {
						st.fse[y], def[y] = tabs[y], -1
					}
				}''')
 return s[:a]+p+s[b:]
mode=sys.argv[2]
s=Path(sys.argv[1]).read_text()
for f in (uv,lazy,narrow,tables):
 if mode in (f.__name__,'combined'):s=f(s)
Path(sys.argv[3]).write_text(s)
