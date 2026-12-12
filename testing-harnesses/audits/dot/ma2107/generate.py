from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def alter(start,stop,trans):
 global s
 a=s.index(start);b=s.index(stop,a)
 s=s[:a]+trans(s[a:b])+s[b:]
def replace(q,x,y):
 assert q.count(x)==1,(x,q.count(x))
 return q.replace(x,y)
def writer(q):
 q=replace(q,'func (s *Store) authWritePieces(ctx context.Context, blob []byte) ([]authPiece, error) {','''var ma2107Reuse atomic.Bool
var ma2107Cuts atomic.Int64

func (s *Store) authWritePieces(ctx context.Context, blob []byte) ([]authPiece, error) {
    return s.authWritePiecesKnownEnds(ctx,blob,nil)
}

// authWritePiecesKnownEnds either computes the cuts after the write gate or
// reuses the exact cut list already checked against reserve for this blob.
func (s *Store) authWritePiecesKnownEnds(ctx context.Context, blob []byte, ends []int) ([]authPiece, error) {''')
 return replace(q,'for _, end := range authPieceEnds(blob) {','''if ends==nil { ends=authPieceEnds(blob) }
    for _, end := range ends {''')
alter('func (s *Store) authWritePieces(', 'func chunkPieces(', writer)
s=replace(s,'func authPieceEnds(blob []byte) []int {','func authPieceEnds(blob []byte) []int {\n ma2107Cuts.Add(1)')
def projection(q):
 q=replace(q,'if err := s.checkAuthDiskReserve(reserve, uint64(len(blob)), uint64(len(authPieceEnds(blob)))); err != nil {','''ends:=authPieceEnds(blob)
 if err := s.checkAuthDiskReserve(reserve, uint64(len(blob)), uint64(len(ends))); err != nil {''')
 return replace(q,'pieces, err := s.authWritePieces(ctx, blob)','''if !ma2107Reuse.Load(){ends=nil}
 pieces, err := s.authWritePiecesKnownEnds(ctx, blob, ends)''')
alter('func (s *Store) publishZstdWindowProjection(', 'func (b *repBuilder) encodeZstd(', projection)
def numeric(q):
 q=replace(q, 'charge, parts := len(program), len(authPieceEnds(program))','''programEnds:=authPieceEnds(program)
 var anchorEnds []int
 charge, parts := len(program), len(programEnds)''')
 q=replace(q,'parts += len(authPieceEnds(anchor))','''anchorEnds=authPieceEnds(anchor)
 parts += len(anchorEnds)''')
 q=replace(q,'pieces, err := s.authWritePieces(ctx, anchor)','''if !ma2107Reuse.Load(){anchorEnds=nil}
 pieces, err := s.authWritePiecesKnownEnds(ctx, anchor, anchorEnds)''')
 return replace(q,'pieces, err := s.authWritePieces(ctx, program)','''if !ma2107Reuse.Load(){programEnds=nil}
 pieces, err := s.authWritePiecesKnownEnds(ctx, program, programEnds)''')
alter('func (s *Store) publishDetachedZN7(', '//', lambda r:r) if False else None
a=s.index('func (s *Store) publishDetachedZN7(')
b=s.index('\nfunc ',a+6)
s=s[:a]+numeric(s[a:b])+s[b:]
p.write_text(s)
