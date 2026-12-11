from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1299/src/zeros3.go').read_text()
def cut(src,a,b):
 i=src.index(a);j=src.index(b,i);return src[i:j]
code=cut(s,'func nsHistoryTextAt(','type nsHistoryWire struct')
code+=cut(s,'type nsHistoryCursor struct','func (w *nsHistoryWire) binaryID()')
code+=cut(s,'func (g *nsGen) decodeHistory(','// skipRef skips')
naming=[('nsHistoryTextAt','ma1310FastTextAt'),('nsHistoryCursor','ma1310FastCursor'),('newNSHistoryCursor','ma1310NewFastCursor'),('decodeHistory','ma1310DecodeFast')]
for a,b in naming:code=code.replace(a,b)
code=code.replace('r *nsReader) nsHistoryText','r *ma1310FastReader) nsHistoryText')
code=code.replace('r     nsReader','r     ma1310FastReader')
code=code.replace('r: nsReader{b: payload, strs: strs}','r: ma1310FastReader{nsReader{b: payload, strs: strs}}')
assert 'r: ma1310FastReader{' in code and 'r     ma1310FastReader' in code
source=(p.parent/'ma1294/src/ma1294_test.go').read_text()
setup=cut(source,'func ma1294Names(', 'func TestMA1294ProjectedPruneDirect').replace('ma1294','ma1310')
fixture=(p/'fixture.go.txt').read_text().replace('// INSERT FAST CURSOR AND SETUP',code+'\n'+setup)
(p/'src/ma1310_test.go').write_text(fixture)
