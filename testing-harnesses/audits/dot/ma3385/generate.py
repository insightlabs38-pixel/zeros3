from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func negotiateBulkMissing(')
j=s.index('// fetchBulkChunks',i)
v=s[i:j]
block='''			want := make(map[string]int64, len(batch))
			for _, d := range batch {
				want[strings.ToLower(d.SHA256)] = d.Length
			}
'''
assert v.count(block)==1
v=v.replace(block,'')
p='''			for {
				rec, err := br.next(nil)'''
assert v.count(p)==1
v=v.replace(p,'''			if br.left == 0 {
				// Nothing requires membership lookup, but the same frame/tail
				// validation still applies to an empty response.
				if err := br.finish(); err != nil {
					return fmt.Errorf("bulk negotiate response: %w", err)
				}
				return nil
			}
'''+block+p)
b.write_text(s[:i]+v+s[j:])
