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
			var b consumeJSONLWriter
			enc := json.NewEncoder(&b)
			for _, k := range keys {
				if err := enc.Encode(s.shards[i][k]); err != nil {
					return nil, nil, err
				}
			}
			put[fmt.Sprintf("state/%02x.jsonl", i)] = []byte(b)"""
assert a in f
new=f.replace(a,b,1)
helper = """// consumeJSONLWriter owns the same append-grown bytes the previous JSONL
// encoder accumulated, without a separate result buffer for each row.
type consumeJSONLWriter []byte

func (w *consumeJSONLWriter) Write(p []byte) (int, error) {
	*w = append(*w, p...)
	return len(p), nil
}

"""
k=s.rfind("// files is the content of the dirty shards",0,i)
assert k>=0
Path(sys.argv[2]).write_text(s[:k]+helper+s[k:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("encoding/json";"fmt";"maps";"slices")\n'+f.replace("func (s *consumeState) files(", "func (s *consumeState) stockFiles2367(",1)+"\n")
