"""Test-only reuse of two staging slots across a single carry operation."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()


def sub(old,new,n=1):
    global s
    assert s.count(old)==n,old
    s=s.replace(old,new)


sub('borrow ...func([32]byte, []byte) ([]byte, error))','borrow ...*ma1833RawWindows)',2)
sub('func (s *Store) stageRecordsParallel(','''var ma1833AcrossOutputs bool
type ma1833RawWindows struct {
 read func([32]byte, []byte) ([]byte, error)
 slabs [2][]byte
}
func (s *Store) stageRecordsParallel(''')
sub('var slabs [2][]byte\n\tprepare', '''var local [2][]byte
 slabs:=&local
 if ma1833AcrossOutputs && len(borrow)>0 && borrow[0]!=nil {
  slabs=&borrow[0].slabs
 }
 prepare''')
sub('r.data, r.err = borrow[0](batch[lo+k].sum, buf)','r.data, r.err = borrow[0].read(batch[lo+k].sum, buf)')
sub('var stageBorrow func([32]byte, []byte) ([]byte, error)','var stageBorrow *ma1833RawWindows')
sub('stageBorrow = func(sum [32]byte, buf []byte) ([]byte, error) {','stageBorrow = &ma1833RawWindows{read:func(sum [32]byte, buf []byte) ([]byte, error) {')
sub('return s.casReadH(sum, nil, &h)\n\t\t\t\t}\n\t\t\t}\n\t\t\tread =', 'return s.casReadH(sum, nil, &h)\n   }}\n   }\n   read =')
sub('\tif bad != nil && len(*bad) > 0 {',''' if stageBorrow!=nil{
  stageBorrow.slabs=[2][]byte{}
 }
 if bad != nil && len(*bad) > 0 {''')
p.write_text(s)
