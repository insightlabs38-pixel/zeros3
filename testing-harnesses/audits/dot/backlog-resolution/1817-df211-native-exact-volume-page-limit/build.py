from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''				if !bytes.Equal(x[k:e], y[k:e]) {
					out = imgAddRange(out, off+k, e-k)
				}'''
b='''				if !bytes.Equal(x[k:e], y[k:e]) {
					// An input mapping interval can split into many exact
					// data intervals inside one decoded piece. End the
					// response before the next disjoint interval exceeds
					// the requested limit; its offset is the resume cursor.
					if limit>0&&len(out)>=limit&&out[len(out)-1].Off+out[len(out)-1].Len<off+k {
						return out,off+k,nil
					}
					out = imgAddRange(out, off+k, e-k)
				}'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
