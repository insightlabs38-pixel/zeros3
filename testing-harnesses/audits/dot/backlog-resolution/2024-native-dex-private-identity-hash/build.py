from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
i=s.index('func repDXnewOffCoderAt(');j=s.index('// Port source: zeros3-z3/dexz3/offset_at.go',i);old=s[i:j]
p=old.replace('repDXnewOffCoderAt(f *repDXFile, w *repDXWalked, masked io.ReaderAt','repDXnewOffCoderBytes(f *repDXFile, w *repDXWalked, masked []byte',1).replace('scratch := make([]byte, 64<<10)','h:=sha256.New()',1)
a='\t\t\t\th := sha256.New()\n\t\t\t\th.Write([]byte{\'O\', byte(t), byte(t >> 8)})\n\t\t\t\tif _, err := io.CopyBuffer(h, io.NewSectionReader(masked, o, end[i]-o), scratch); err != nil {\n\t\t\t\t\treturn nil, err\n\t\t\t\t}'
assert p.count(a)==1
p=p.replace(a,'\t\t\t\tif o<0||end[i]<o||end[i]>int64(len(masked)){return nil,repDXbad("private masked offset identity bounds")}\n h.Reset();h.Write([]byte{\'O\',byte(t),byte(t>>8)});h.Write(masked[o:end[i]])')
o=s[:j]+p+s[j:];a='oc, err := repDXnewOffCoderAt(f, w, bytes.NewReader(buf), k0)';assert o.count(a)==1;o=o.replace(a,'oc, err := repDXnewOffCoderBytes(f,w,buf,k0)',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
i=o.index('func repDXnewOffCoderAt(');j=o.index('func repDXnewOffCoderBytes(',i);assert old.strip()==o[i:j].strip()
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
a=s.index('func repDXDecodeFrom(');b=s.index('// Port source: zeros3-z3/dexz3/rep.go\n// putSlot',a)
oracle=s[a:b].replace('func repDXDecodeFrom(', 'func repDXDecodeStock2024(',1)
(d/'stock-oracle.txt').write_text(oracle)
