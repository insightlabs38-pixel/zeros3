import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();here=pathlib.Path(__file__).parent;old=(here/'stock.go.txt').read_text().strip();assert s.count(old)==1
stock=old.replace('func encodeCompactManifest(', 'func encodeCompactManifestStock4954(',1);candidate=(here/'candidate.go.txt').read_text().strip()
hook='''var manifest4954Stock bool
var manifest4954Calls,manifest4954Single,manifest4954Multi,manifest4954NS atomic.Uint64
func encodeCompactManifest(m manifestV1)([]byte,error){
 start:=time.Now();defer func(){manifest4954Calls.Add(1);manifest4954NS.Add(uint64(time.Since(start).Nanoseconds()));if len(m.Chunks)==1{manifest4954Single.Add(1)}else if len(m.Chunks)>1{manifest4954Multi.Add(1)}}()
 if manifest4954Stock{return encodeCompactManifestStock4954(m)}
 return encodeCompactManifestCandidate4954(m)
}
'''
p.write_text(s.replace(old,stock+'\n'+candidate+'\n'+hook))
