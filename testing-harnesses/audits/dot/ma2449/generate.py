from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) buildSnapshotPages(')
b=s.index('func (s *Store) decodeStoredSnapshot(',a)
x=s[a:b].replace('buildSnapshotPages(', 'ma2449BuildSnapshotPages(',1)
a=x.index('\tb := newMetadataTree(')
b=x.index('\n\tfor _, e := range entries',a)
prior=x[a:b]
assert prior.count('readBoundedFile(path, metaPageLimit)')==1
x=x[:a]+'''	var scratch []byte
	b := newMetadataTree(key, func(sum [32]byte, body []byte) error {
		path := filepath.Join(dir, hex.EncodeToString(sum[:]))
		f,err:=os.Open(path)
		if os.IsNotExist(err) { return writeFileDurable(filepath.Join(s.root,"tmp"),path,body) }
		if err!=nil { return err }
		defer f.Close()
		if cap(scratch)<len(body)+1 {scratch=make([]byte,0,metaPageLimit+1)}
		buf:=scratch[:len(body)+1]
		n,err:=io.ReadFull(f,buf)
		if err!=nil&&!errors.Is(err,io.EOF)&&!errors.Is(err,io.ErrUnexpectedEOF){return err}
		if n!=len(body)||!bytes.Equal(buf[:n],body){return fmt.Errorf("%w: existing shared snapshot page differs",errSnapshotCorrupt)}
		return nil
	})
'''+x[b:]
header='package main\nimport ("bytes";"crypto/sha256";"encoding/hex";"errors";"fmt";"io";"os";"path/filepath";"strings";"unicode/utf8")\n'
Path(sys.argv[2]).write_text(header+x)
