from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
def r(x,y):
 global s
 assert s.count(x)==1,(s.count(x),x[:140]);s=s.replace(x,y,1)
r('''	checksum bool  // zstd
	shard    *arrayShard''','''	checksum bool  // zstd
	shard    *arrayShard
	blosc    *arrayBloscOptions''')
r('''		case "gzip", "zstd", "crc32c":
			switch c.Name {''','''		case "gzip", "zstd", "crc32c", "blosc":
			switch c.Name {
			case "blosc":
				var conf struct {
					CName string `json:"cname"`
					CLevel *int `json:"clevel"`
					Shuffle string `json:"shuffle"`
					TypeSize *int `json:"typesize"`
					BlockSize *int `json:"blocksize"`
				}
				if err:=arrayConf(c,&conf);err!=nil{return nil,err}
				cfg:=&arrayBloscOptions{cname:conf.CName,shuffle:conf.Shuffle,typesize:1}
				if conf.CLevel==nil || *conf.CLevel<0 || *conf.CLevel>9{return nil,errors.New("blosc: clevel needs 0 to 9")}
				cfg.level=*conf.CLevel
				if cfg.cname!="lz4" && cfg.cname!="lz4hc" && cfg.cname!="zstd" {return nil,fmt.Errorf("blosc: compressor %q is not understood",cfg.cname)}
				if cfg.shuffle!="noshuffle" && cfg.shuffle!="shuffle" && cfg.shuffle!="bitshuffle" {return nil,fmt.Errorf("blosc: shuffle %q",cfg.shuffle)}
				if conf.TypeSize!=nil {cfg.typesize=*conf.TypeSize}
				if (cfg.shuffle!="noshuffle"&&conf.TypeSize==nil)||cfg.typesize<1||cfg.typesize>255{return nil,errors.New("blosc: typesize needs 1 to 255")}
				if conf.BlockSize!=nil{cfg.blocksize=*conf.BlockSize}
				if cfg.blocksize<0||int64(cfg.blocksize)>arrayMaxChunk{return nil,errors.New("blosc: blocksize out of range")}
				x.blosc=cfg''')
r('''	case "zstd":
		conf["level"], conf["checksum"] = c.level, c.checksum
	case "sharding_indexed":''','''	case "zstd":
		conf["level"], conf["checksum"] = c.level, c.checksum
	case "blosc":
		b:=c.blosc
		conf["cname"],conf["clevel"],conf["shuffle"],conf["typesize"],conf["blocksize"]=b.cname,b.level,b.shuffle,b.typesize,b.blocksize
	case "sharding_indexed":''')
r('''		case "zstd":
			b = arrayZstd(b, c.checksum)
		case "crc32c":''','''		case "zstd":
			b = arrayZstd(b, c.checksum)
		case "blosc":
			var err error
			b,err=arrayBloscEncode(b,*c.blosc)
			if err!=nil{return nil,err}
		case "crc32c":''')
r('''		case "zstd":
			out, err := arrayUnzstd(b, w)
			if err != nil {
				return nil, fmt.Errorf("%w: zstd: %v", errArrayDamaged, err)
			}
			b = out
		}''','''		case "zstd":
			out, err := arrayUnzstd(b, w)
			if err != nil {
				return nil, fmt.Errorf("%w: zstd: %v", errArrayDamaged, err)
			}
			b = out
		case "blosc":
			out,err:=arrayBloscDecode(b,w)
			if err!=nil{return nil,err}
			b=out
		}''')
# Independently authored bounds-checked normal-fixture decoder from 2099.
ref=Path('/tmp/zs-resume/studies/2099/regression_test.go').read_text()
start=ref.index('func bloscRead2099(');end=ref.index('func TestBacklogZarrV2NativeReference2099',start)
decoder=ref[start:end].replace('func bloscRead2099(b []byte, want int)','func arrayBloscDecode(b []byte, want int64)').replace('fmt.Errorf("Blosc reference: %s", s)','fmt.Errorf("%w: blosc: %s", errArrayDamaged, s)').replace('if n != want || n <= 0 || n > arrayMaxChunk || block <= 0 || block > n || cbytes != len(b) {','if (want>=0 && int64(n)!=want) || n<=0 || n>arrayMaxChunk || block<=0 || block>n || cbytes!=len(b) {')
assert 'n != want' not in decoder
enc='''// ---- Blosc, an ordinary bytes-to-bytes container ----------------------
type arrayBloscOptions struct {
	cname, shuffle string
	level, typesize, blocksize int
}

// arrayBloscShuffle makes the byte plane or bit plane order of one
// ordinary Blosc1 block; its inverse is in the checked reader.
func arrayBloscShuffle(p []byte,ts int,mode string) []byte {
	elems:=len(p)/ts
	switch {
	case mode=="shuffle" && ts>1:
		b:=make([]byte,len(p))
		for i:=0;i<elems;i++{for j:=0;j<ts;j++{b[j*elems+i]=p[i*ts+j]}}
		copy(b[elems*ts:],p[elems*ts:])
		return b
	case mode=="bitshuffle" && elems%8==0:
		b:=make([]byte,len(p))
		for j:=0;j<ts;j++{for bit:=0;bit<8;bit++{for i:=0;i<elems/8;i++{
			var v byte
			for k:=0;k<8;k++{v|=(p[(i*8+k)*ts+j]>>bit&1)<<k}
			b[(j*8+bit)*(elems/8)+i]=v
		}}}
		copy(b[elems*ts:],p[elems*ts:])
		return b
	default:return p
	}
}

// arrayBloscEncode writes an ordinary Blosc1 buffer of independently
// compressed nonsplit blocks. Raw blocks and memcpy frames are valid
// fallbacks; no external library or new storage feature is required.
func arrayBloscEncode(p []byte,o arrayBloscOptions)([]byte,error) {
	n:=len(p);if n==0||int64(n)>arrayMaxChunk{return nil,arrayErr("blosc: invalid chunk size")}
	ts:=o.typesize
	block:=o.blocksize
	if block==0{block=32<<10}
	block=min(n,max(ts,block/ts*ts))
	comp:=byte(1)
	if o.cname=="zstd"{comp=4}
	flags:=comp<<5|16
	switch o.shuffle{case "shuffle":flags|=1;case "bitshuffle":flags|=4}
	header:=func(b []byte, flag byte) []byte{
		b[0],b[1],b[2],b[3]=2,1,flag,byte(ts)
		binary.LittleEndian.PutUint32(b[4:],uint32(n))
		binary.LittleEndian.PutUint32(b[8:],uint32(block))
		binary.LittleEndian.PutUint32(b[12:],uint32(len(b)))
		return b
	}
	if o.level==0{return header(append(make([]byte,16,len(p)+16),p...),flags|2),nil}
	blocks:=(n+block-1)/block
	out:=make([]byte,16+4*blocks)
	for i:=0;i<blocks;i++{
		plain:=arrayBloscShuffle(p[i*block:min(n,(i+1)*block)],ts,o.shuffle)
		var coded []byte
		switch o.cname{
		case "lz4":
			coded,_=hcLz4z3PredictBlock(hcLz4z3PredDefault,plain,max(1,10-o.level))
		case "lz4hc":
			if seq,ok:=hcLz4z3HCSeqs(plain,max(3,o.level+2));ok{coded,_=hcLz4z3Build(plain,seq)}
		case "zstd":coded=arrayZstd(plain,false)
		}
		if len(coded)==0||len(coded)>=len(plain){coded=plain}
		binary.LittleEndian.PutUint32(out[16+4*i:],uint32(len(out)))
		out=binary.LittleEndian.AppendUint32(out,uint32(len(coded)))
		out=append(out,coded...)
		if len(out)>=n+16{return header(append(make([]byte,16,n+16),p...),flags|2),nil}
	}
	return header(out,flags),nil
}

'''
anchor='// ---- zstd ---------------------------------------------------------------------------'
r(anchor,enc+decoder+'\n'+anchor)
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/"native.patch").write_bytes(a.stdout)
