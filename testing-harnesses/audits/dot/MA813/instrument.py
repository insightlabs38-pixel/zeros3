from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('func repZSscanBlock(st *repZScodingState, c []byte, bmax int) (*repZSblockHdr, error) {','''var ma813Mode int
type ma813BlockProof struct {
 tree *repZShuffTable
 modes byte
 tabBytes []byte
 prev, tables [3]*repZSfseTable
 hasTables bool
}
func repZSscanBlock(st *repZScodingState,c []byte,bmax int)(*repZSblockHdr,error){
 return ma813ScanBlock(st,c,bmax,nil)
}
func ma813ScanBlock(st *repZScodingState, c []byte, bmax int, proof *ma813BlockProof) (*repZSblockHdr, error) {''')
rep('repZSscanLiterals(st, c, bmax, &h.lit)','repZSscanLiterals(st, c, bmax, &h.lit,proof)')
rep('repZSscanSeqs(st, c[used:], bmax, &h.seq)','repZSscanSeqs(st, c[used:], bmax, &h.seq,proof)')
rep('l *repZSlitHdr) (int, error) {','l *repZSlitHdr, proof *ma813BlockProof) (int, error) {')
rep('s *repZSseqHdr) error {','s *repZSseqHdr, proof *ma813BlockProof) error {')
rep('''		t, n, err := repZSreadHuffTree(sec)
		if err != nil {''','''		var t *repZShuffTable
		var n int
		var err error
		if proof!=nil && proof.tree!=nil && bytes.HasPrefix(sec,proof.tree.desc){
			t,n=proof.tree,len(proof.tree.desc)
		}else{
			t,n,err=repZSreadHuffTree(sec)
		}
		if err != nil {''')
rep('''	tabs, used, err := repZSparseSeqTables(s.modes, c[p+1:], st.fse)
	if err != nil {''','''	var tabs [3]*repZSfseTable
	var used int
	var err error
	if proof!=nil && proof.hasTables && proof.modes==s.modes && proof.prev==st.fse && bytes.HasPrefix(c[p+1:],proof.tabBytes){
		tabs,used=proof.tables,len(proof.tabBytes)
	}else{
		tabs,used,err=repZSparseSeqTables(s.modes,c[p+1:],st.fse)
	}
	if err != nil {''')
rep('func repZSbuildCompressed(st *repZScodingState, k *repZSBlockRec, plain []byte, trip []repZSseqRec) ([]byte, error) {','''func repZSbuildCompressed(st *repZScodingState,k *repZSBlockRec,plain []byte,trip []repZSseqRec)([]byte,error){
 return ma813BuildCompressed(st,k,plain,trip,nil)
}
func ma813BuildCompressed(st *repZScodingState, k *repZSBlockRec, plain []byte, trip []repZSseqRec, proof *ma813BlockProof) ([]byte, error) {''')
rep('\t\t\tdesc = k.TreeDesc','\t\t\tdesc = k.TreeDesc\n\t\t\tif proof!=nil&&ma813Mode&1!=0{proof.tree=tree}')
rep('stream, err := repZSencodeSeqs(tabs, trip, k.Rank)','''if proof!=nil&&ma813Mode&2!=0{
		proof.modes,proof.tabBytes,proof.prev,proof.tables,proof.hasTables=k.Modes,k.TabBytes,st.fse,tabs,true
	}
	stream, err := repZSencodeSeqs(tabs, trip, k.Rank)''')
rep('''	switch k.Type {
	case repZSBlockRaw:
		return plain, repZSBlockRaw, nil''','''	var evidence ma813BlockProof
	var proof *ma813BlockProof
	if ma813Mode!=0 {proof=&evidence}
	switch k.Type {
	case repZSBlockRaw:
		return plain, repZSBlockRaw, nil''')
rep('repZSbuildCompressed(&rf.st, k, plain, trip)','ma813BuildCompressed(&rf.st, k, plain, trip,proof)')
rep('repZSscanBlock(&rf.st, content, rf.bmax)','ma813ScanBlock(&rf.st, content, rf.bmax,proof)')
p.unlink();p.write_text(s)
