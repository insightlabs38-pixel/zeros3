import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('MA4478','MA4486').replace('n, calls int64','n, calls, sizes int64')
s=s.replace('func (s *source4478) DirectVerified', '''func (s *source4478) Size(i [32]byte)(int64,error){s.sizes++; return s.repSource.Size(i)}
func (s *source4478) DirectVerified''')
s=s.replace('(int64, int64, int64) {','(int64, int64, int64,int64) {')
s=s.replace('var got bytes.Buffer','cnt.sizes=0\nvar got bytes.Buffer')
s=s.replace('return cnt.n, cnt.calls, st.Bytes','return cnt.n, cnt.calls, st.Bytes,cnt.sizes')
s=s.replace('b, n, v := get(a)','b, n, v, sizes := get(a)')
s=s.replace('calls=%d auth=%d", name, a.name, a.o, a.n, b, n, v)', 'calls=%d auth=%d sizes=%d", name, a.name, a.o, a.n, b, n, v,sizes)')
s=s.replace('if a.o >= table.DataEnd && (v', '''if a.o>=table.DataEnd && n==1 && sizes!=int64(want4486){t.Fatal("member length lookup",a,sizes,want4486)}
if a.o >= table.DataEnd && (v''')
b.write_text(s)
