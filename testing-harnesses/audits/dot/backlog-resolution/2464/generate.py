from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('2460','2464').replace('import "encoding/binary"\n','').replace('import (\n\t"encoding/binary"\n)\n','')
s=s.replace('slots6 [][6]byte','lo32 []uint32\n\thi16 []uint16')
assert 'lo32 []uint32' in s
s=s.replace('len(x.slots6)','len(x.lo32)').replace('x.slots6 = make([][6]byte, 1<<n)','x.lo32 = make([]uint32, 1<<n)\n x.hi16 = make([]uint16, 1<<n)')
s=s.replace('touch += x.slot6(m >> x.tshift)','touch += uint64(x.lo32[m >> x.tshift])')
s=s.replace('e := x.slot6(slot)','e := x.lo32[slot]').replace('if e>>dwDcore_posBits == tag {','if uint64(e>>24) == tag&0xff && uint64(x.hi16[slot]) == tag>>8 {').replace('v := int64(e&dwDcore_posMask) - 1','v := int64(e&0xffffff) - 1')
s=s.replace('e := x.slots6[i]\n\tlo := uint64(binary.LittleEndian.Uint32(e[:4]))\n\thi := uint64(binary.LittleEndian.Uint16(e[4:]))','lo := uint64(x.lo32[i])\n hi := uint64(x.hi16[i])')
s=s.replace('e := &x.slots6[i]\n\tbinary.LittleEndian.PutUint32(e[:4], uint32(pos|tag<<24))\n\tbinary.LittleEndian.PutUint16(e[4:], uint16(tag>>8))','x.lo32[i]=uint32(pos|tag<<24)\n x.hi16[i]=uint16(tag>>8)')
assert 'slots6' not in s and 'binary.' not in s
Path(sys.argv[2]).write_text(s)
