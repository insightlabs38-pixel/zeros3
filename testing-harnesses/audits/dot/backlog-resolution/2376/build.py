from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (c *streamStateClient) query(');j=s.index('\n}\n',i)+2
f=s[i:j]
a='sp := &cat.Spec\n\tmerged := map[string][]byte{}'
b='''sp := &cat.Spec
	// Latest point lookups already test the exact block-specific requested keys.
	// Window keys span blocks; use one query-local set for larger selections.
	selection := q
	var windowKeys map[string]struct{}
	if sp.Kind == "latest" {
		selection.Keys = nil
	} else if sp.Kind == "window" && len(q.Keys) >= 32 {
		windowKeys = make(map[string]struct{}, len(q.Keys))
		for _, k := range q.Keys {
			windowKeys[k] = struct{}{}
		}
		selection.Keys = nil
	}
	merged := map[string][]byte{}'''
assert a in f
g=f.replace(a,b,1).replace('if !stateSelected(sp, &q, k) {','''if !stateSelected(sp, &selection, k) {
					return nil
				}
				if windowKeys != nil {
					if _, ok := windowKeys[string(k[9:])]; !ok {
						return nil
					}
				}
				if false {''',1)
# Remove the replaced original branch body; retain only the two real selection checks.
g=g.replace('''				if false {
					return nil
				}
''','',1)
assert 'if false' not in g
Path(sys.argv[2]).write_text(s[:i]+g+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("context";"bytes";"fmt";"slices")\n'+f.replace('func (c *streamStateClient) query(', 'func (c *streamStateClient) stockQuery2376(',1)+'\n')
