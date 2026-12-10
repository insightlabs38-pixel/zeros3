from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1116/src/zeros3.go').read_text()
for old,new,count in [
 ('func (d *repPQdecoder) pagePrep(si int) (*repPQpageJob, error) {\n\ts := d.rec.segmentAt(si)','func (d *repPQdecoder) pagePrep(si int,s *repPQSeg) (*repPQpageJob, error) {\n if s==nil{s=d.rec.segmentAt(si)}',1),
 ('func (d *repPQdecoder) page(si int) ([]byte, error) {\n\tj, err := d.pagePrep(si)','func (d *repPQdecoder) page(si int,s *repPQSeg) ([]byte, error) {\n\tj, err := d.pagePrep(si,s)',1),
 ('func (d *repPQdecoder) seg(si int) ([]byte, error) {\n\ts := d.rec.segmentAt(si)','func (d *repPQdecoder) seg(si int,s *repPQSeg) ([]byte, error) {\n prepared:=s\n if s==nil{s=d.rec.segmentAt(si)}',1),
 ('return d.page(si)','return d.page(si,prepared)',1),
 ('j, err := d.pagePrep(si)','j, err := d.pagePrep(si,prepared)',1),
 ('b, err := d.seg(si)','b, err := d.seg(si,prepared)',1),
 ('s := rec.segmentAt(si)\n\t\tif s.Total == 0','s := rec.segmentAt(si)\n var prepared *repPQSeg\n if ma1123Reuse.Load(){prepared=s}\n\t\tif s.Total == 0',1),
 ('func (r *repPQRecipe) segmentAt(i int) *repPQSeg {','func (r *repPQRecipe) segmentAt(i int) *repPQSeg {\n if ma1123Count.Load(){ma1123Rows.Add(1)}',1),
]:
 assert s.count(old)==count,(old,s.count(old))
 s=s.replace(old,new,1)
(p/'src/zeros3.go').write_text(s)
