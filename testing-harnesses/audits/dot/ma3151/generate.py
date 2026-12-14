#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index("func (s *Store) repairScrubPack(")
end=s.index("func (p packInventoryFile) scrubID()",start)
stock=s[start:end]
candidate=stock
def replace(old,new):
    global candidate
    assert candidate.count(old)==1, old
    candidate=candidate.replace(old,new,1)

replace("""	if err := s.prepareTier(file.t); err != nil {
		return 0, err
	}
	stage, err := os.CreateTemp(tierTmpDir(s.root, file.t), "scrub-repair-*.tmp")
	if err != nil {
		return 0, err
	}
	defer os.Remove(stage.Name())
	defer stage.Close()
	if _, err := io.CopyN(stage, src, info.size); err != nil {
		return 0, err
	}
""","""	var stage *os.File
	defer func() {
		if stage != nil {
			stage.Close()
			os.Remove(stage.Name())
		}
	}()
	startStage := func() error {
		if err := s.prepareTier(file.t); err != nil {
			return err
		}
		var err error
		stage, err = os.CreateTemp(tierTmpDir(s.root, file.t), "scrub-repair-*.tmp")
		if err != nil {
			return err
		}
		_, err = io.CopyN(stage, src, info.size)
		return err
	}
	if src.body != nil {
		if err := startStage(); err != nil {
			return 0, err
		}
	}
""")
replace("""		if _, err := stage.ReadAt(have[:e.recHdr()], offset); err != nil {""","""		var probe io.ReaderAt = src
		if stage != nil {
			probe = stage
		}
		if _, err := probe.ReadAt(have[:e.recHdr()], offset); err != nil {""")
replace("""		if _, err := stage.ReadAt(data, int64(e.off)); err != nil {""","""		if _, err := probe.ReadAt(data, int64(e.off)); err != nil {""")
replace("""		if !payloadOK {
			data = cache[e.sha]""","""		if stage == nil {
			if err := startStage(); err != nil {
				return 0, err
			}
		}
		if !payloadOK {
			data = cache[e.sha]""")
if len(sys.argv)==3:
    Path(sys.argv[2]).write_text(s[:start]+candidate+s[end:])
else:
    for name,code in (("stock",stock),("candidate",candidate)):
        code=code.replace("repairScrubPack(",f"ma3151_{name}(",1)
        old="if _, err := io.CopyN(stage, src, info.size); err != nil {"
        if name=="stock":
            code=code.replace(old,"nCopied, copyErr := io.CopyN(stage, src, info.size)\n\tma3151Stage(nCopied)\n\tif err := copyErr; err != nil {",1)
        else:
            assert code.count("_, err = io.CopyN(stage, src, info.size)")==1
            code=code.replace("_, err = io.CopyN(stage, src, info.size)","copied, err := io.CopyN(stage, src, info.size)\n\t\tma3151Stage(copied)",1)
        Path(sys.argv[3+int(name=="candidate")]).write_text('package main\nimport ("context";"encoding/hex";"errors";"fmt";"io";"maps";"os";"path/filepath";"slices")\n'+code)
    # The real existing native integrity tests exercise the clean candidate.
    Path(sys.argv[2]).write_text(s[:start]+candidate+s[end:])
