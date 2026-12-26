from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''// encodeRootIntent: "ZRP1" | uvarint end of the journal | uvarint roots | per root uvarint length, bytes | SHA-256 of all before.
func encodeRootIntent'''
b='''// rootIntentMaxBytes follows the existing parser limits, not a new
// participant/storage limit. Charge maximal varints conservatively.
const rootIntentMaxBytes = len(rootTxnMagic)+2*binary.MaxVarintLen64+rootTxnMax*(binary.MaxVarintLen64+volRootMaxSize)+sha256.Size

func readRootIntentFile(path string)([]byte,error) {
	b,err:=readBoundedFile(path,int64(rootIntentMaxBytes))
	if err!=nil{return nil,err}
	if len(b)>rootIntentMaxBytes{return nil,errors.New("root intent exceeds its format bound")}
	return b,nil
}

// encodeRootIntent: "ZRP1" | uvarint end of the journal | uvarint roots | per root uvarint length, bytes | SHA-256 of all before.
func encodeRootIntent'''
assert s.count(a)==1;s=s.replace(a,b)
a=s.index('func (s *Store) recoverRootTxns()')
b=s.index('// =============================================================================\n// 16zx2.',a)
f=s[a:b]
assert f.count('os.ReadFile(name)')==2
s=s[:a]+f.replace('os.ReadFile(name)','readRootIntentFile(name)')+s[b:]
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
