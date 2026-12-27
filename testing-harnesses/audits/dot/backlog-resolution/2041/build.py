from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
a=s.index('func repIXSplitComp(');b=s.index('// Port source: zeros3-z3/idxref/idxref.go',a)
old=s[a:b]
# Shared parser fills caller-owned descriptor storage, preserving all existing validation order.
h=old.replace('func repIXSplitComp(c []byte, n int) (payload []byte, streams [][]byte, err error) {','func repIXSplitCompInto(c []byte, ls []uint64, streams [][]byte) (payload []byte, err error) {',1)
h=h.replace('return nil, nil,','return nil,').replace('\tls := make([]uint64, n)\n','').replace('\tstreams = make([][]byte, n)\n','').replace('return payload, streams, nil','return payload, nil')
assert h.count('make(')==0
p=s[:b]+h+s[b:]
a=p.index('func repCLDecodeFrom(');b=p.index('// Port source: zeros3-z3/clrz3/',a)
native=p[a:b]
assert native.count('repIXSplitComp(component, repCLNumStreams)')==2
native=native.replace('var expectedStreams [repCLNumStreams]int','var expectedStreams [repCLNumStreams]int\n var splitLens [repCLNumStreams]uint64\n var splitStreams [repCLNumStreams][]byte',1)
native=native.replace('payload, streams, err := repIXSplitComp(component, repCLNumStreams)','payload, err := repIXSplitCompInto(component,splitLens[:],splitStreams[:])',1)
native=native.replace('for k, b := range streams {\n\t\t\texpectedStreams[k] += len(b)\n\t\t}','for k,b := range splitStreams {expectedStreams[k]+=len(b)}\n clear(splitStreams[:])',1)
native=native.replace('part, streams, err := repIXSplitComp(component, repCLNumStreams)','part, err := repIXSplitCompInto(component,splitLens[:],splitStreams[:])',1)
native=native.replace('for k := range streams {\n\t\t\tif len(streams[k]) > expectedStreams[k]-len(in[k]) {','for k := range splitStreams {\n\t\t\tif len(splitStreams[k]) > expectedStreams[k]-len(in[k]) {',1).replace('in[k] = append(in[k], streams[k]...)','in[k] = append(in[k], splitStreams[k]...)',1)
native=native.replace('in[k] = append(in[k], splitStreams[k]...)\n\t\t}\n\t}', 'in[k] = append(in[k], splitStreams[k]...)\n\t\t}\n clear(splitStreams[:])\n\t}',1)
assert 'repIXSplitComp(component' not in native and native.count('clear(splitStreams[:])')==2
p=p[:a]+native+p[b:]
p=subprocess.run(['gofmt'],input=p,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),p.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
a=s.index('func repCLDecodeFrom(');b=s.index('// Port source: zeros3-z3/clrz3/',a)
(d/'stock-oracle.txt').write_text(s[a:b].replace('func repCLDecodeFrom(', 'func repCLDecodeStock2041(',1))
