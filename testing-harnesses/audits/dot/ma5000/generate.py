#!/usr/bin/env python3
import pathlib
import sys
p,out,ctl=map(pathlib.Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (s *Store) remoteCollectDue(')
b=s.index('\n}',a)+2
orig=s[a:b]
first=orig.index('\n\tents,')
assert 'if s.remoteRecheck {\n\t\treturn true\n\t}' in orig
assert first>0 and orig.endswith('\n\treturn false\n}')
tail='''
	dir := tierPackDir(s.root, tierCold)
	f, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer f.Close()
	// This is only an existential scheduling hint. The collector itself
	// still verifies the complete namespace and ownership before deleting.
	for {
		names, err := f.Readdirnames(128)
		for _, name := range names {
			if strings.HasSuffix(name, remoteRetiredSuffix) {
				return true
			}
			if id, ok := strings.CutSuffix(name, remoteSidecarSuffix); ok && !isRemoteStub(filepath.Join(dir, id+packFileSuffix)) {
				return true
			}
		}
		if err != nil || len(names) == 0 {
			return false
		}
	}
}'''
out.write_text(s[:a]+orig[:first]+tail+s[b:])
ctl.write_text('package main\nimport("os";"path/filepath";"strings";"time")\n'+orig.replace('remoteCollectDue(', 'stockMA5000CollectDue(',1)+'\n')
