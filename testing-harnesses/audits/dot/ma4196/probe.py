from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4172","MA4196").replace("ZEROS3_MA4106_DIR","ZEROS3_MA4196_DIR")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put("if len(manifest) != 27","if len(manifest) != 18")
put('[]string{"smol", "pythia", "olmo"}','[]string{"pythia","olmo"}')
put('len(b) > 512<<10','len(b) > 2<<20')
put('[]string{"stock", "piece8", "piece16", "window16", "both"}','[]string{"cdc","stock","window32","window16"}')
i=s.index('var sz, win int32')
j=s.index('ma4172Piece.Store(sz)',i)
s=s[:i]+'''var sz,win int32
                  if mode=="window32"{win=32<<10}
                  if mode=="window16"{win=16<<10}
                  '''+s[j:]
put('trials := 12','trials := 8')
i=s.index('if family == "smol" && containers != 0')
j=s.index('t.Logf("MA4196 family=',i)
s=s[:i]+'''if mode=="cdc"&&(opts!=0||containers!=0){t.Fatal("CDC control changed")}
                  '''+s[j:]
put('func ma4172RealHistory(t *testing.T, warm bool) {',
'''func TestMA4196Warm(t *testing.T){
        t.Setenv("ZEROS3_CHUNK_CACHE_MIB","32")
        ma4172RealHistory(t,true)
    }
    func ma4172RealHistory(t *testing.T,warm bool){''')
put('t.Logf("MA4196 family=%s mode=%s','t.Logf("MA4196 family=%s warm=%t mode=%s')
put('family, mode, rep.Nodes, rep.Options, rep.Applied, opts, containers','family,warm,mode,rep.Nodes,rep.Options,rep.Applied,opts,containers')
put('componentIDs := map[[32]byte]bool{}','componentIDs := map[[32]byte]bool{}\n var shadow *ma4196ContainerShadow')
put('ps := newPieceSeq(c, rec.Pieces)','ps := newPieceSeq(c, rec.Pieces)\n shadow=ma4196Shadow(t,ps)\n shadow.pieces=rec.Pieces')
put('acc := ma4172Reads{container: componentIDs}','acc := ma4172Reads{container: componentIDs}\n var shadowBytes,uniformBytes int64')
put('var got []byte','a,b:=shadow.bytes(int64(o),int64(width));shadowBytes+=a;uniformBytes+=b\n var got []byte')
put(' other_payload=%d",',' other_payload=%d shadow_logical=%d uniform_logical=%d",')
put('acc.otherPacked.Load())','acc.otherPacked.Load(),shadowBytes,uniformBytes)')
b.write_text(s)
