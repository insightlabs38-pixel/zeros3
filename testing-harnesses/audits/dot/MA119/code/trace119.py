"""Add dormant observation hooks to one exact selected native source."""
from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
for a,b in [
    ("func repCLslotClass(s *repCLSlot) int {","func repCLslotClass(s *repCLSlot) int {\n if hook119Class!=nil{hook119Class(s)}"),
    ("func repCLoffToRVA(f *repCLFile, off int64) uint32 {","func repCLoffToRVA(f *repCLFile, off int64) uint32 {\n if hook119RVA!=nil {hook119RVA(off)}"),
    ("func repCLcheckSlots(f *repCLFile, all []repCLSlot) error {","func repCLcheckSlots(f *repCLFile, all []repCLSlot) error {\n if hook119Check!=nil{hook119Check(f.Excised,all)}"),
    ("\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)","\tif hook119Tables!=nil {hook119Tables(all)}\n\tall = repCLcompactBlobSlotsAt(f, data, c.blob, c.Blobs, c.Marks, all)"),
    ("func repCLstrExtra(c *repCLCtx, slots []repCLSlot) ([]int, error) {","func repCLstrExtra(c *repCLCtx, slots []repCLSlot) ([]int, error) {\n if hook119Aliases!=nil {hook119Aliases(c.str,slots)}"),
]:
    if s.count(a)!=1:raise ValueError(f"anchor count {s.count(a)}: {a}")
    s=s.replace(a,b)
q.write_text(s)
