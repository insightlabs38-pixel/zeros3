import pathlib,sys,subprocess
s=pathlib.Path(sys.argv[1]).read_text();i=s.index('func (b *repBuilder) encodeStructured(');j=s.index('\n}\n',i)+2
f=s[i:j].replace('encodeStructured(src io.ReaderAt, size int64, k repKind)','encodeStructured2488(src io.ReaderAt,size int64,k repKind,st *emitCensus2488)',1)
q='emit := func(_ string, id [32]byte, data []byte) error {'
assert f.count(q)==1;f=f.replace(q,q+'\n st.calls++;st.bytes+=int64(len(data))',1)
q='''if _, ok := sizes[id]; ok {
			return nil
		}'''
assert f.count(q)==1;f=f.replace(q,'''if _,ok:=sizes[id];ok{
            st.duplicates++;st.duplicateBytes+=int64(len(data));return nil
        }''',1)
q='got, err := b.putBlob(data)'
assert f.count(q)==1;f=f.replace(q,'st.putCalls++;st.putBytes+=int64(len(data))\n '+q,1)
p=pathlib.Path(sys.argv[2]);p.write_text('package main\nimport("crypto/sha256";"encoding/binary";"fmt";"io")\ntype emitCensus2488 struct{calls,duplicates,putCalls int;bytes,duplicateBytes,putBytes int64}\n'+f+'\n')
subprocess.run(['gofmt','-w',str(p)],check=True)
