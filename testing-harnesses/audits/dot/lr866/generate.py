#!/usr/bin/env python3
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
s=s.replace('"compress/gzip"','').replace('"io"','')
a=s.index("func read(")
b=s.index("func mean",a)
s=s[:a]+'''func read(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {panic(err)}
	if len(b) == 0 || len(b) > 12<<20 {panic("unqualified db")}
	return b
}
'''+s[b:]
old='"lr737/fixture/curl-8.19.0.tar.gz"'
assert s.count(old)==1
s=s.replace(old,'"lr866/tmp/snap/curl-incremental-0.db"')
a=s.index('sets := map[string][]string{}')
b=s.index('\n\tenc :=',a)
s=s[:a]+'''sets := map[string][]string{}
	for _, shape := range []string{"incremental","vacuum"} {
		for n:=1;n<=5;n++ {
			k:="curl_"+shape
			sets[k]=append(sets[k],filepath.Join(root,fmt.Sprintf("lr866/tmp/snap/curl-%s-%d.db",shape,n)))
		}
		for n:=0;n<=2;n++ {
			k:="libarchive_"+shape
			sets[k]=append(sets[k],filepath.Join(root,fmt.Sprintf("lr866/tmp/snap/libarchive-%s-%d.db",shape,n)))
		}
	}
	out := map[string]any{"exact_gate_cases": oracle(), "gear_training_mean": target}
	for _, a := range arms {
		row:=map[string]any{"width": a.w, "window": a.window, "training_mean": a.train}
		for label, paths := range sets {row[label]=replay(paths,a.cut)}
		out[a.name]=row
	}'''+s[b:]
Path(sys.argv[2]).write_text(s)
