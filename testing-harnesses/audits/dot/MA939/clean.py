from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type repGTzreader struct {');b=s.index('// InflateTo streams',a)
r=s[a:b]
old='crc  uint32 // CRC-32 over the header bytes given to reset plus every consumed byte'
assert r.count(old)==1
r=r.replace(old,old+'\n inflater io.ReadCloser // only refers to this zreader, which clears its source on release')
old='fr := flate.NewReader(z)\n\tdefer fr.Close()'
assert r.count(old)==1
r=r.replace(old,'''if z.inflater == nil {
  z.inflater = flate.NewReader(z)
 } else if err := z.inflater.(flate.Resetter).Reset(z, nil); err != nil {
  return 0, repGTcorrupt("inflate reset: %v", err)
 }
 fr := z.inflater
 defer fr.Close()''',1)
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
