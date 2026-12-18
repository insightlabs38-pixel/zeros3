from pathlib import Path
import sys
p=Path(sys.argv[1]);width=int(sys.argv[2]);s=p.read_text()
assert 1<width<=128
a='''func (r *retireLog) note(sha [32]byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending++'''
b=f'''func (r *retireLog) note(sha [32]byte) {{
	r.mu.Lock()
	r.noteLocked(sha)
	r.mu.Unlock()
}}

// noteBatch preserves each tag publication but bounds time holding the lock.
func (r *retireLog) noteBatch(tags [][32]byte) {{
	if len(tags)==1 {{r.note(tags[0]);return}}
	for len(tags)>0 {{
		n:=min(len(tags),{width})
		r.mu.Lock()
		for _,tag:=range tags[:n] {{r.noteLocked(tag)}}
		r.mu.Unlock()
		tags=tags[n:]
	}}
}}

func (r *retireLog) noteLocked(sha [32]byte) {{
	r.pending++'''
assert s.count(a)==1
s=s.replace(a,b)
a='''			for _, sha := range c.gone {
				s.retired.note(sha)
			}'''
assert s.count(a)==1
p.write_text(s.replace(a,'\t\t\ts.retired.noteBatch(c.gone)'))
