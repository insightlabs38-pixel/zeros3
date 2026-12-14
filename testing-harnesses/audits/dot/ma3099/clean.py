from pathlib import Path
import sys
s = Path(sys.argv[1]).read_text()
start = s.index('func (s *Store) submitRootCommits(')
end = s.index('// txnGroupMaxBytes', start)
part = s[start:end]
def once(a, b):
    global part
    assert part.count(a) == 1, a
    part = part.replace(a, b)
once('\tbatch := q.q\n\tif n := s.rootGroupCut(batch); n < len(batch) {',
     '\tbatch := q.q\n\tcut := s.rootGroupCut(batch)\n\tif n := cut; n < len(batch) {')
once('\t\tq.mu.Lock()\n\t\tif len(q.q) > 0 {',
     '\t\tif cut < capForRootBatch {\n\t\t\t// The pending suffix shares the queue array. Release its finished prefix.\n\t\t\tclear(batch)\n\t\t}\n\t\tq.mu.Lock()\n\t\tif len(q.q) > 0 {')
part = part.replace('cut := s.rootGroupCut(batch)\n\tif n := cut; n < len(batch) {',
                    'cut := s.rootGroupCut(batch)\n\tsharedTail := cut < len(batch)\n\tif sharedTail {')
part = part.replace('batch[:n:n], batch[n:]', 'batch[:cut:cut], batch[cut:]')
part = part.replace('cut < capForRootBatch', 'sharedTail')
assert 'capForRootBatch' not in part
Path(sys.argv[2]).write_text(s[:start] + part + s[end:])
