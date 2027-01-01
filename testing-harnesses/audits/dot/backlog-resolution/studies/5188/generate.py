from pathlib import Path
import tempfile,subprocess,sys,hashlib
base=Path(sys.argv[1]);assert hashlib.sha1(b'blob '+str(base.stat().st_size).encode()+b'\0'+base.read_bytes()).hexdigest()=='49c31776dd95a403eaa76337a8838be9cd0aed27'
with tempfile.TemporaryDirectory() as d:
 p=Path(d)/'zeros3.go';p.write_bytes(base.read_bytes())
 subprocess.run(['patch','--fuzz=0','-p1'],cwd=d,input=Path('studies/5183/candidate.patch').read_bytes(),check=True,stdout=subprocess.DEVNULL)
 s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:110],s.count(a))
 s=s.replace(a,b)
i=s.index('type TypedParquetTreeRequest struct {');j=s.index('type typedPQTreeShard struct',i)
prefix=s[:i];tail=s[j:]
s=prefix+'''type TypedParquetTreeRequest struct {
 Source string
 Generation uint64
 SourceCommitment string
 Tree string
 TreeGeneration uint64
 PriorCommitment string
 From,To,Width uint64
 Fields []string
 Compression string
 MaxShards int
 ScanBytes int64
}
type TypedParquetTreeStats struct {
 Root *FileTreeRoot @TAG@json:"root"@TAG@
 Source *RecordsRoot @TAG@json:"source"@TAG@
 ScannedRows int64 @TAG@json:"scanned_rows"@TAG@
 ScanBytes int64 @TAG@json:"scan_bytes"@TAG@
 LiteralBytes int64 @TAG@json:"literal_bytes"@TAG@
 NamedBytes int64 @TAG@json:"named_bytes"@TAG@
 CopiedBytes int64 @TAG@json:"copied_bytes"@TAG@
 Reused int @TAG@json:"reused_shards"@TAG@
 Rewritten int @TAG@json:"rewritten_shards"@TAG@
}
'''.replace('@TAG@',chr(96))+tail
rep('''head := rd.Root()
	sc := rd.Schema()''','''head:=rd.Root()
 if req.SourceCommitment!="" {d,e:=decodeHexSHA256(req.SourceCommitment);if e!=nil||d!=head.commit{return res,typedPQTreeBad("source commitment differs")}}
 sc:=rd.Schema()''')
rep('''  check ID [-gen N]                 read and check every row of a generation
Types:''','''  check ID [-gen N]                 read and check every row of a generation
  parquet-tree ID -gen N -tree ID -tree-gen N -from U -to U -width U [-fields A,B] [-compression zstd|none|snappy]
                                    local incremental materialization of an explicit uint64 key range into a dedicated tree;
                                    -prior SHA is the verified previous output tree; without it, target must be empty
Types:''')
rep('''cmd := args[0]
	n, known := map[string]int{"create": 1, "schema": 1, "evolve": 2,''','''cmd:=args[0]
 if cmd=="parquet-tree"{runTypedParquetTree(args[1:]);return}
 n, known := map[string]int{"create": 1, "schema": 1, "evolve": 2,''')
s+='\n'+Path('studies/5188/cli.inc').read_text()
Path(sys.argv[2]).write_text(s)
