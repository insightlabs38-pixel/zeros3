from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3455/generate.py'),str(a),str(b)],check=True)
s=b.read_text();i=s.index('func postNativeStream(');j=s.index('\nfunc ',i+5)
v=s[i:j]
x='var previous = seed'
y='sig := awsBodyChunkSignature(key, date, scope, previous, data)'
assert v.count(x)==v.count(y)==1
v=v.replace(x,'''var previous = seed
        var mac *ma3458ChunkMAC
        if ma3458SenderMAC.Load(){mac=ma3458NewChunkMAC(key,date,scope)}''')
v=v.replace(y,'''var sig string
            if mac!=nil{sig=mac.sign(previous,data)}else{sig=awsBodyChunkSignature(key,date,scope,previous,data)}''')
helper='''var ma3458SenderMAC atomic.Bool

type ma3458ChunkMAC struct {
    mac hash.Hash
    prefix,after []byte
    bodyHex [2*sha256.Size]byte
    sig [sha256.Size]byte
}

func ma3458NewChunkMAC(key []byte,date,scope string)*ma3458ChunkMAC {
    return &ma3458ChunkMAC{
        mac:hmac.New(sha256.New,key),
        prefix:[]byte("AWS4-HMAC-SHA256-PAYLOAD\\n"+date+"\\n"+scope+"\\n"),
        after:[]byte("\\n"+emptySHA256Hex+"\\n"),
    }
}

func (a *ma3458ChunkMAC) sign(predecessor string,data []byte)string{
    sum:=sha256.Sum256(data)
    hex.Encode(a.bodyHex[:],sum[:])
    a.mac.Reset()
    _,_=a.mac.Write(a.prefix)
    _,_=a.mac.Write([]byte(predecessor))
    _,_=a.mac.Write(a.after)
    _,_=a.mac.Write(a.bodyHex[:])
    return hex.EncodeToString(a.mac.Sum(a.sig[:0]))
}

'''
b.write_text(s[:i]+helper+v+s[j:])
