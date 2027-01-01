"""Actual fixture preflight for V3 planner with exact native deflate Avro primitives.
Local fixture backend is deliberately not native FileTree/CAS; full native test separately required.
"""
from pathlib import Path
import subprocess,sys,hashlib
w=Path(sys.argv[1]);subprocess.run(['python','studies/5194/portable_avro_preflight.py',str(w)],check=True);(w/'reference_test.go').unlink();p=Path('owner251/zeros3.go');b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4';s=b.decode()
helpers=''
for a,z in [('func nsParseUUID(','func nsAppendUUID('),('func cmpErr(','// ---- bundles'),('type tableRef struct','func parseTableMetadata(')]:
 i=s.index(a);helpers+=s[i:s.index(z,i)]+'\n'
(w/'fixture_backend.go').write_text('''package main
import("crypto/sha256";"encoding/hex";"errors";"fmt";"io";"io/fs";"os";"path/filepath")
const tableMaxFile=512<<20
const bergObjectMax=1<<30
var errTable=errors.New("table")
func tableErr(f string,a ...any)error{return fmt.Errorf("%w: "+f,append([]any{errTable},a...)...)}
type FileTreeRoot struct{Tree string;Gen uint64;commit [32]byte}
type FileTreeInfo struct{Type fs.FileMode;Size int64}
type FileTreeReader struct{root *FileTreeRoot;dir string}
type FileTreeFileReader struct{Info FileTreeInfo;p string}
type Store struct{dir string}
func(s *Store) beginRead()func(){return func(){}}
func(s *Store) FileTreeOpenReader(id string,g uint64)(*FileTreeReader,error){return &FileTreeReader{&FileTreeRoot{id,1,sha256.Sum256([]byte(s.dir))},s.dir},nil}
func(r *FileTreeReader) Close()error{return nil}
func(r *FileTreeReader) Stat(p string)(FileTreeInfo,error){f,e:=os.Stat(filepath.Join(r.dir,filepath.FromSlash(p)));if e!=nil{return FileTreeInfo{},e};return FileTreeInfo{f.Mode().Type(),f.Size()},nil}
func(r *FileTreeReader) Open(p string)(*FileTreeFileReader,error){i,e:=r.Stat(p);if e!=nil{return nil,e};return &FileTreeFileReader{i,filepath.Join(r.dir,filepath.FromSlash(p))},nil}
func(f *FileTreeFileReader) ReadAt(p []byte,off int64)(int,error){r,e:=os.Open(f.p);if e!=nil{return 0,e};defer r.Close();return r.ReadAt(p,off)}
'''+helpers)
s=Path('studies/5208/native.inc').read_text();s=s[:s.index('func runTableV3LocalPlan(')];(w/'planner.go').write_text('package main\nimport("bytes";"cmp";"compress/gzip";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"errors";"fmt";"io";"math";"slices";"strconv";"strings";"unicode/utf8")\n'+s)
(w/'expect_test.go').write_bytes(Path('studies/5208/stock_oracle_test.go').read_bytes());(w/'portable_test.go').write_text('''package main
import("testing";"crypto/sha256";"encoding/hex")
func TestPortableFixtureV3Plan5208(t *testing.T){exerciseV35208(t,func(t *testing.T,dir string)openedV35208{s:=&Store{dir};h:=sha256.Sum256([]byte(dir));return openedV35208{1,hex.EncodeToString(h[:]),func(o IcebergV3LocalPlanOptions)(*IcebergV3LocalPlan,error){return s.TableV3LocalPlan("local-fixture-not-native-root",o)}}})}
''')
