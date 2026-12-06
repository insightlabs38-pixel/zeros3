from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
if mode!='base':
 a=s.index('func statPackFile(')
 b=s.index('// loadPackFile additionally',a)
 x=s[a:b]
 old='\tdefer f.Close()\n\tst, err := f.Stat()'
 assert x.count(old)==1
 x=x.replace(old,'''	defer f.Close()
	return statOpenedPack(path,f)
}

func statOpenedPack(path string,f *packFile)(packInfo,[]packEntry,error){
	st, err := f.Stat()''')
 s=s[:a]+x+s[b:]
 a=s.index('func verifyPackFileReport(')
 b=s.index('\tbody := sha256.New()',a)
 old=s[a:b]
 assert '"pack-layout"' in old and '"pack-read"' in old
 s=s[:a]+'''func verifyPackFileReport(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error)) (packInfo, []packEntry, error) {
	return verifyPackFileGate(path,nil,accept,damaged)
}

// The open file used for the bounded index reads is also the body source.
// Those index reads are positional and do not advance the stream cursor.
func verifyPackFileGate(path string, gate func(packInfo,[]packEntry)bool, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error)) (packInfo, []packEntry, error) {
	f,err:=openPackScan(path)
	if err!=nil {
		if damaged!=nil{damaged("pack-layout",-1,packEntry{},err)}
		return packInfo{},nil,err
	}
	defer f.Close()
	info,entries,err:=statOpenedPack(path,f)
	if err!=nil {
		if damaged!=nil{damaged("pack-layout",-1,packEntry{},err)}
		return info,nil,err
	}
	if gate!=nil && !gate(info,entries) { return info,nil,errPackNeedsRewrite }
'''+s[b:]
 if mode=='gate':
  a=s.index('\t\t\t_, entries, err := loadPackFile(paths[u.idx])')
  b=s.index('\n\t\t\tif err == nil && info.id == u.ID',a)
  old=s[a:b]
  assert old.count('res.PreflightReadBytes')==1
  s=s[:a]+'''			path:=paths[u.idx]
			info, _, err := verifyPackFileGate(path,func(info packInfo,entries []packEntry)bool{
				if filepath.Base(path)!=info.id+packFileSuffix || len(entries)!=len(batch){return false}
				for i,e:=range entries{
					if (e.codec!=packCodecRaw&&e.codec!=packCodecDeflate)||e.sha!=batch[i].sum||int64(e.logical)!=batch[i].size{return false}
				}
				return true
			},func(e packEntry,data,stored []byte)bool{
				res.PreflightReadBytes += int64(len(data))
				encoded, codec := comp.encode(data)
				return codec == e.codec && bytes.Equal(encoded, stored)
			},nil)'''+s[b:]
else:
 a=s.index('// verifyPackExact gates')
 s=s[:a]+'''// Test bridge for the original two-open verifier, not an installed path.
func verifyPackFileGate(path string, gate func(packInfo,[]packEntry)bool, accept func(packEntry,[]byte,[]byte)bool,damaged func(string,int,packEntry,error))(packInfo,[]packEntry,error){
	if gate!=nil {
		info, entries,err:=statPackFile(path)
		if err!=nil { return info,nil,err }
		if !gate(info,entries){ return info,nil,errPackNeedsRewrite }
	}
	return verifyPackFileReport(path,accept,damaged)
}

'''+s[a:]
Path(sys.argv[2]).write_text(s)
