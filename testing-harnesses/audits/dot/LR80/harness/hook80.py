from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('\tgap := r.gapBytes()',s.index('func (r *remoteStore) prefetch('))
end=s.index('\n\tfor _, x := range merged {',start)
s=s[:start]+'''\tgap := r.gapBytes()
  piece := r.pieceBytes()
  mode := os.Getenv("LR80_POLICY")
  if lr80Hook != nil {
    lr80Hook(r, size, gap, piece, ranges)
  }
  var merged [][2]int64
  if mode == "union" {
    merged = lr80Ranges(ranges, size, -1, piece)
  } else if mode == "bounded-v2" {
    merged = lr80Ranges(ranges, size, gap, piece)
  } else if mode == "bounded" {
    merged = lr80RangesV1(ranges, size, gap, piece)
  } else {
    if mode == "zero" { gap = 0 }
    if mode == "fixed" { gap = remoteGapBytes }
    merged = ranges[:1]
    for _, x := range ranges[1:] {
      if m := &merged[len(merged)-1]; x[0] <= m[1]+gap {
        m[1] = max(m[1], x[1])
      } else {
        merged = append(merged, x)
      }
    }
  }'''+s[end:]
s+='\nvar lr80Hook func(*remoteStore, int64, int64, int64, [][2]int64)\n'
Path(sys.argv[2]).write_text(s)
