from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
a='''	buf := make([]byte, len(data)+8)
	copy(buf, data)
	copy(buf[len(data):], remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:], remoteDiskCRC(idx, data))
	if _, err := fh.WriteAt(buf, idx*c.slot()); err != nil {
		return
	}'''
assert s.count(a)==1
s=s.replace(a,'''	if err := writeRemoteDiskSlot(fh, idx, c.slot(), data); err != nil {
		return
	}''',1)
marker='// drop clears page idx of name so it reads as a miss.'
assert s.count(marker)==1
s=s.replace(marker,'''// writeRemoteDiskSlot keeps a stock-sized page frame local to a write.
// Larger page geometries retain the general byte-slice path.
func writeRemoteDiskSlot(fh *os.File, idx, slot int64, data []byte) error {
 var frame [(16<<10)+8]byte
 var buf []byte
 if len(data)+8 <= len(frame) {
  buf = frame[:len(data)+8]
 } else {
  buf = make([]byte,len(data)+8)
 }
 copy(buf,data)
 copy(buf[len(data):],remoteDiskMagic)
 binary.LittleEndian.PutUint32(buf[len(data)+4:],remoteDiskCRC(idx,data))
 _,err:=fh.WriteAt(buf,idx*slot)
 return err
}

'''+marker,1)
p.write_text(s)
