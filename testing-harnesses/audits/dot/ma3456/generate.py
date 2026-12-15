from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3455/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (srv *Server) handleNativeStream(');j=s.index('\nfunc ',i+5)
v=s[i:j]
x='var logical int64\n'
y='data, err := decodePackPayloadD(record.codec, payload, record.logical, record.sum, nil, nil, false)'
assert v.count(x)==v.count(y)==1
v=v.replace(x,x+"""    var decodeScratch []byte
    decodeMode:=ma3456DecodeMode.Load()
    if decodeMode==2{
       largest:=0
       for i:=range records{
           if records[i].codec==packCodecDeflate{largest=max(largest,int(records[i].logical))}
       }
       if largest!=0{decodeScratch=make([]byte,0,largest)}
    }
""")
v=v.replace(y,'''var dst []byte
        if decodeMode!=0&&record.codec==packCodecDeflate{
            if decodeMode==1{decodeScratch=slices.Grow(decodeScratch[:0],int(record.logical))}
            dst=decodeScratch
        }
        data, err := decodePackPayloadD(record.codec, payload, record.logical, record.sum, dst, nil, false)''')
b.write_text(s[:i]+'var ma3456DecodeMode atomic.Int32\n\n'+v+s[j:])
