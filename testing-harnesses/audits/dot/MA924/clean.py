from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func carOfParse(');b=s.index('// block returns a ref',a);r=s[a:b]
old='buf := append([]byte(nil), head...)'
assert r.count(old)==1
r=r.replace(old,'''// The verified member sizes provide only a private allocation hint.
 // Keep the later checks against the bytes that were actually fetched.
 hint := int64(len(head)) + int64(len(tail))
 const maxHint = 8 << 20
 for _, m := range c.Rep.Members {
  if m.Size < 0 || hint > maxHint || m.Size > maxHint-hint {
   hint = 0
   break
  }
  hint += m.Size
 }
 var buf []byte
 if hint >= 128<<10 && hint <= maxHint {
  buf = make([]byte, 0, int(hint))
 }
 buf = append(buf, head...)''',1)
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
