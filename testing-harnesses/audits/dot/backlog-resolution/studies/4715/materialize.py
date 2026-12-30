import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
once('func ReadLevelDBLegacyVisible(ctx context.Context,state *LevelDBLegacyManifestState,open LevelDBLegacyOpenSource,maxTotal,maxRecord,maxKey int64,maxFiles,maxRows,maxEntries,maxBlocks int)(LevelDBLegacyVisibleReceipt,error){','''func ReadLevelDBLegacyVisible(ctx context.Context,state *LevelDBLegacyManifestState,open LevelDBLegacyOpenSource,maxTotal,maxRecord,maxKey int64,maxFiles,maxRows,maxEntries,maxBlocks int)(LevelDBLegacyVisibleReceipt,error){
 return readLevelDBLegacyVisible(ctx,state,open,maxTotal,maxRecord,maxKey,maxFiles,maxRows,maxEntries,maxBlocks,nil)
}
func readLevelDBLegacyVisible(ctx context.Context,state *LevelDBLegacyManifestState,open LevelDBLegacyOpenSource,maxTotal,maxRecord,maxKey int64,maxFiles,maxRows,maxEntries,maxBlocks int,view *LevelDBLegacyPointView)(LevelDBLegacyVisibleReceipt,error){''')
once('for _,t:=range state.Tables{','for tableIndex,t:=range state.Tables{')
once('out.DataBlocks++\n    _,e=repSSWalkBlock(decoded,lim,func','''out.DataBlocks++
    synopsis:=levelDBLegacyBlockSynopsis{Table:tableIndex,Handle:b}
    if view!=nil{h:=sha256.New();h.Write(rb.Payload);h.Write(rb.Trailer[:]);copy(synopsis.StoredSHA[:],h.Sum(nil))}
    _,e=repSSWalkBlock(decoded,lim,func''')
once('lastTrailer=trailer;var sum [32]byte;','''lastTrailer=trailer;if view!=nil{if synopsis.Rows==0{synopsis.First=append([]byte(nil),uk...)};synopsis.Last=append(synopsis.Last[:0],uk...);synopsis.MaxSeq=max(synopsis.MaxSeq,seq);synopsis.Rows++};var sum [32]byte;''')
once('});if e!=nil{return e}\n   };if !bytes.Equal(first,t.Smallest)','});if e!=nil{return e};if view!=nil&&synopsis.Rows>0{view.blocks=append(view.blocks,synopsis)}\n   };if !bytes.Equal(first,t.Smallest)')
once('if e=add(x.Key,x.Sequence,x.Type,x.ValueBytes,x.ValueSHA);e!=nil{return e}}};return nil','''if e=add(x.Key,x.Sequence,x.Type,x.ValueBytes,x.ValueSHA);e!=nil{return e};if view!=nil{key:=string(x.Key);a,ok:=view.wal[key];if !ok||a.Sequence<x.Sequence{view.wal[key]=x}}}};return nil''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
