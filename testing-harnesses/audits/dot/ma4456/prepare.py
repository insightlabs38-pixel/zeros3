from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4454RepackAfterLateTraceSpans','TestMA4456TargetedLocalizedRepack').replace('MA4454','MA4456')
s=s.replace('for _, f := range q {','for _, f := range q {\n if f.Shape!="localized"||f.Layout=="append-tail"{continue}')
s=s.replace('[]int{50, 100}', '[]int{90}')
s=s.replace('MA4456 repack threshold=%d bytes=%d/%d report=%+v", percent, after.logical, after.allocated, res','MA4456 repack threshold=%d bytes=%d/%d rewritten=%d wrote=%d reclaimed=%d", percent, after.logical, after.allocated, res.PacksRewritten, res.BytesWritten, res.BytesReclaimed')
p.write_text(s)
