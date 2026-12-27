from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index("func (s *consumeState) files(");j=s.index("\n}",i)+2
f=s[i:j]
a="""var b []byte
			for _, k := range keys {
				line, err := json.Marshal(s.shards[i][k])
				if err != nil {
					return nil, nil, err
				}
				b = append(append(b, line...), '\\n')
			}
			put[fmt.Sprintf("state/%02x.jsonl", i)] = b"""
b="""// Encoder's newline and default escaping are exactly the existing JSONL
			// form, without materializing each row as a separate byte slice.
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			for _, k := range keys {
				if err := enc.Encode(s.shards[i][k]); err != nil {
					return nil, nil, err
				}
			}
			put[fmt.Sprintf("state/%02x.jsonl", i)] = b.Bytes()"""
assert a in f
new=f.replace(a,b,1)
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("encoding/json";"fmt";"maps";"slices")\n'+f.replace("func (s *consumeState) files(", "func (s *consumeState) stockFiles2356(",1)+"\n")
