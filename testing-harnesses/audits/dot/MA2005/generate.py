from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func ma2002BuildRemoteReadIndex(');b=s.index('func parseRemoteReadIndex(',a)
v=s[a:b].replace('func ma2002BuildRemoteReadIndex(','func ma2005BuildRemoteReadIndex(',1)
x=v.index('	var cited map[[32]byte]bool');y=v.index('	var data, buf []byte',x)
v=v[:x]+'''	var cited map[[32]byte]bool
	var heads [][packBlockHeader]byte
	if slices.ContainsFunc(entries,func(e packEntry)bool{
		return e.codec==packCodecDict||e.codec==packCodecNativeDict
	}) && slices.ContainsFunc(entries,func(e packEntry)bool{return isBlockedCodec(e.codec)}){
		cited=map[[32]byte]bool{}
		heads=make([][packBlockHeader]byte,len(entries))
		for i,e:=range entries {
			if isBlockedCodec(e.codec)&&e.stored>=packBlockHeader {
				if _,err:=f.ReadAt(heads[i][:],int64(e.off));err!=nil{return nil,err}
				cited[[32]byte(heads[i][4:36])]=true
			}
		}
	}
'''+v[y:]
x=v.index('	count := 0');y=v.index('		case (e.codec == packCodecDict',x)
chunk=v[x:y]
chunk=chunk.replace('for _, e := range entries {','for i, e := range entries {',1)
start=chunk.index('			var bh [packBlockHeader]byte');end=chunk.index('			kind = remoteReadTable',start)
chunk=chunk[:start]+'''			var bh [packBlockHeader]byte
			if heads!=nil&&e.stored>=packBlockHeader {
			 bh=heads[i]
			}else if _,err:=f.ReadAt(bh[:],int64(e.off));err!=nil{return nil,err}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tableBytes:=packBlockHeader+n*packBlockEntry
			if tableBytes > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			data=slices.Grow(data,tableBytes)
			tbl:=data[len(data):len(data)+tableBytes]
			copy(tbl,bh[:])
			if len(tbl)>len(bh){
			 if _,err:=f.ReadAt(tbl[len(bh):],int64(e.off)+int64(len(bh)));err!=nil{return nil,err}
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			data=data[:len(data)+tableBytes]
'''+chunk[end:]
v=v[:x]+chunk+v[y:]
p.write_text(s[:b]+v+s[b:])
