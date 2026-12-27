from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,repr(a)
 s=s.replace(a,b,1)
rep('''	remoteSidecarVersion = 1''','''	remoteSidecarVersion = 1
    remoteSidecarSealedVersion=2
    remoteSidecarDigestFeature="remotesidecar2"''')
rep('''	ReadIndexSHA256 string `json:"read_index_sha256,omitempty"`
}''','''	ReadIndexSHA256 string `json:"read_index_sha256,omitempty"`
    Sum string `json:"sha256,omitempty"`
}''')
rep('''	case c.Version != remoteSidecarVersion:
		return fmt.Errorf("unsupported sidecar version %d", c.Version)''','''	case c.Version != remoteSidecarVersion && c.Version != remoteSidecarSealedVersion:
		return fmt.Errorf("unsupported sidecar version %d", c.Version)
    case c.Version==remoteSidecarVersion && c.Sum!="":
        return errors.New("legacy sidecar carries a sealed digest")
    case c.Version==remoteSidecarSealedVersion && !isLowerHex(c.Sum,64):
        return errors.New("sidecar digest is malformed")''')
i=s.index('func (c remoteSidecar) validate()');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	return nil
}'''
b='''    if c.Version==remoteSidecarSealedVersion{
        want:=c.Sum
        c.Sum=""
        raw,err:=json.Marshal(c)
        if err!=nil{return err}
        if hex.EncodeToString(sha256.Sum256(raw)[:])!=want {
            return errors.New("sidecar digest mismatch")
        }
    }
	return nil
}'''
# Go array values are not sliceable when returned directly.
b=b.replace('if hex.EncodeToString(sha256.Sum256(raw)[:])!=want','sum:=sha256.Sum256(raw)\n        if hex.EncodeToString(sum[:])!=want')
assert f.count(a)==1;f=f.replace(a,b,1);s=s[:i]+f+s[j:]
a='''func readRemoteSidecar(path string) (remoteSidecar, error) {
	var c remoteSidecar
	data, err := readBoundedFile(path, 64<<10)
	if err == nil {
		err = json.Unmarshal(data, &c)
	}
	if err == nil {
		err = c.validate()
	}
	if err != nil {'''
b='''func parseRemoteSidecar(data []byte)(c remoteSidecar,err error){
    if err=json.Unmarshal(data,&c);err!=nil{return c,err}
    if err=c.validate();err!=nil{return c,err}
    if c.Version==remoteSidecarSealedVersion{
        raw,err:=json.Marshal(c);if err!=nil{return c,err}
        if !bytes.Equal(raw,data){return c,errors.New("sealed sidecar is not canonical")}
    }
    return c,nil
}
func readRemoteSidecar(path string) (remoteSidecar, error) {
	var c remoteSidecar
	data, err := readBoundedFile(path, 64<<10)
	if err == nil {
		c,err=parseRemoteSidecar(data)
	}
	if err != nil {'''
rep(a,b)
rep('''side := remoteSidecar{Version: remoteSidecarVersion, ID: m.info.id,''','''side := remoteSidecar{Version: remoteSidecarSealedVersion, ID: m.info.id,''')
rep('''		data, err := json.Marshal(side)
		if err != nil {''','''		data, err := sealJSON(&side,&side.Sum)
		if err != nil {''')
rep('''	if err := s.ensureFeature(remotePackFeature); err != nil {
		return err
	}
	dir := tierPackDir''','''	if err := s.ensureFeature(remotePackFeature); err != nil {
		return err
	}
    if err:=s.ensureFeature(remoteSidecarDigestFeature);err!=nil{return err}
	dir := tierPackDir''')
rep('''x != remotePackFeature && x != remoteManagedFeature''','''x != remotePackFeature && x != remoteSidecarDigestFeature && x != remoteManagedFeature''')
rep('''		var c remoteSidecar
		if err := json.Unmarshal(b, &c); err != nil {
			return err
		}
		if err := c.validate(); err != nil {
			return err
		}
		id, _, _ := strings.Cut(base, ".")''','''		c,err:=parseRemoteSidecar(b)
        if err!=nil{return err}
		id, _, _ := strings.Cut(base, ".")''')
Path(sys.argv[2]).write_text(s)
