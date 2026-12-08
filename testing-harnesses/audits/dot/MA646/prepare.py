from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''		root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key
		for _, c := range chunks {'''
b='''		var root string
		for _, c := range chunks {'''
assert s.count(a)==1
s=s.replace(a,b)
a='''			if len(set) <= remoteCohortKeys {
				set[root] = struct{}{}
			}'''
b='''			if len(set) <= remoteCohortKeys {
				if root == "" {
					root = scope.String() + "\\x00" + bucket + "\\x00" + key
				}
				set[root] = struct{}{}
			}'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b))
