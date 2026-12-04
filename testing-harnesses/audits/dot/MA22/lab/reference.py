from pathlib import Path
s=Path('base.go.txt').read_text()
def fn(start, target):
    i=s.index(start); j=s.index('\n}',i)+2
    return s[i:j].replace(start,target,1)
pieces=[
fn('func (s *Store) computeChunkRootMembership','func (s *Store) ma22StockRoots'),
fn('func (srv *Server) handleReachabilityQuery','func (srv *Server) ma22StockReach').replace('.computeChunkRootMembership()', '.ma22StockRoots()'),
fn('func scanLocalFileForSync','func ma22StockScan'),
fn('func readPeerBody','func ma22StockPeer'),
fn('func newSnapshotIndex','func ma22StockSnapshot'),
fn('func (srv *Server) handleSyncNegotiate','func (srv *Server) ma22StockNeg')
]
Path('reference_test.go').write_text('package main\nimport("net/http";"fmt";"io";"os";"crypto/sha256";"encoding/hex";"encoding/json";"errors")\n'+'\n'.join(pieces)+'\n')
