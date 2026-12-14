"""Adapt only the pinned oracle's direct internal index injection for the experimental layout."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func TestDF92LooseInventoryMatchesWalk("),s.index("func TestDF92LooseInventoryConcurrentPublish(")
w=s[a:b].replace("TestDF92LooseInventoryMatchesWalk","ma2976LooseInventoryMatchesWalk",1)
inject="""	if s.linv.files[phantom[0]] == nil {
		s.linv.files[phantom[0]] = map[[32]byte]struct{}{}
	}
	s.linv.files[phantom[0]][phantom] = struct{}{}"""
assert w.count(inject)==1
w=w.replace(inject,"""	if s.linv.ma2976==nil{t.Fatal("candidate did not install compact inventory")}
	s.linv.ma2976[phantom[0]].add(phantom)""",1)
old="if _, ok := s.linv.files[phantom[0]][phantom]; ok {"
assert w.count(old)==1
w=w.replace(old,"if s.linv.ma2976[phantom[0]].has(phantom) {",1)
Path(sys.argv[2]).write_text('package main\nimport ("crypto/sha256";"fmt";"path/filepath";"strings";"testing";"time")\n'+w)
