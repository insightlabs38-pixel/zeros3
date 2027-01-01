import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();needle='func pqFlatChunk(c *pqFlat, keep func(row int) bool, md *tcFields) ([]byte, *tcFields, error) {';assert s.count(needle)==1;s=s.replace(needle,needle+'\n return pqFlatChunkCodec(c,keep,md,repPQCodecNone)\n}\n\nfunc pqFlatChunkCodec(c *pqFlat, keep func(row int) bool, md *tcFields, codec int) ([]byte, *tcFields, error) {',1)
a=s.index('func pqFlatChunkCodec(');b=s.index('// ---- files of position deletes',a);x=s[a:b];x=x.replace('h.set(3, tcI32, int64(len(body)))','payload := body\n\t\tswitch codec { case repPQCodecSnappy: payload=pqEncodeSnappyFragments(body);case repPQCodecZstd:payload=arrayZstd(body,false) }\n\t\th.set(3, tcI32, int64(len(payload)))');x=x.replace('out = append(append(out, head...), body...)','out = append(append(out, head...), payload...)');x=x.replace('m.set(4, tcI32, int64(repPQCodecNone))','m.set(4, tcI32, int64(codec))');s=s[:a]+x+s[b:]
helper="""// pqEncodeSnappyFragments writes one standard raw Snappy block. The
// incumbent reference predictor has 16-bit fragment positions; its encoding
// commands are valid for <=64 KiB fragments, not a whole Parquet page.
// One decoded-length header followed by independent tag fragments preserves
// the standard stream with bounded match distances.
func pqEncodeSnappyFragments(src []byte) []byte {
    fragments := (len(src)+repSNMaxPredict-1)/repSNMaxPredict
    dst:=make([]byte,binary.MaxVarintLen64+len(src)+len(src)/6+64*fragments)
    n:=binary.PutUvarint(dst,uint64(len(src)))
    for frag:=range slices.Chunk(src,repSNMaxPredict) {n+=repSNencodeBlock(dst[n:],frag)}
    return dst[:n]
}
"""
s=s.replace('func pqFlatChunkCodec(',helper+'func pqFlatChunkCodec(',1)
needle='// TypedRowChange is a row that two generations hold differently.';assert s.count(needle)==1;s=s.replace(needle,pathlib.Path(__file__).with_name('writer.go.txt').read_text()+'\n'+needle,1);pathlib.Path(sys.argv[2]).write_text(s)
