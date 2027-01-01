from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p=Path(__file__).with_name('export_diff.go.txt').read_text()
marker='// RecordsExport writes the generations of a collection after base (0: all) up to gen (0: the head), with what they name and'
old='err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, _, y []byte) error {'
assert s.count(marker)==1 and s.count(old)==1
s=s.replace(marker,p+marker).replace(old,'err := s.recExportDiffTrees(prev, r.tree, func(_ string, _, y []byte) error {')
Path(sys.argv[2]).write_text(s)
