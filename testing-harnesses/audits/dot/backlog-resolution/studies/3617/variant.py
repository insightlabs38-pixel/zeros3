from pathlib import Path
s=Path('studies/3597/decoder.go.txt').read_text().replace('func DecodeXZSingleStream(', 'func decodeXZOneFilter3617(',1)
s=s.replace('if flags&0x3f != 0 {','if flags&0x3c != 0 || flags&3 > 1 {',1)
needle='\t\tfilter, e := xzStreamVLI(body)'
assert needle in s
s=s.replace(needle,'''        var prefilter int64
        var argument uint32
        if flags&3==1{
            id,e:=xzStreamVLI(body);if e!=nil{return res,e};plen,e:=xzStreamVLI(body);if e!=nil{return res,e}
            switch id{
            case 3:
                if plen!=1{return res,fmt.Errorf("XZ Delta properties")};b,e:=body.ReadByte();if e!=nil{return res,e};argument=uint32(b)+1
            case 4:
                if plen!=0&&plen!=4{return res,fmt.Errorf("XZ x86 BCJ properties")};if plen==4{var b [4]byte;if _,e:=io.ReadFull(body,b[:]);e!=nil{return res,e};argument=binary.LittleEndian.Uint32(b[:])}
            default:return res,fmt.Errorf("XZ unsupported prefilter")
            };prefilter=id
        }
'''+needle,1)
needle='q, e := workspace.decode(io.NewSectionReader(r, pos+hs, coded), out, raw, int(d64))'
assert needle in s
s=s.replace(needle,'''var bcj *bcjStream3614
        if prefilter==3{d,e:=newDeltaStream3615(out,argument);if e!=nil{return res,e};out=d}
        if prefilter==4{bcj=newBCJStream3614(out,argument);out=bcj}
        '''+needle,1)
needle='\t\tvar wantCheck [32]byte';assert needle in s;s=s.replace(needle,'\t\tif bcj!=nil{if e:=bcj.Finish();e!=nil{return res,e}}\n'+needle,1)
print(s)
