#!/usr/bin/env python3
"""Keep the existing snapshot proof, vary only descriptor retention."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
a='func (s *Store) scanSnapshotsWithPages(notePage func([32]byte)) (valid []snapshotDescriptorV1, issues []VerifyIssue) {'
assert s.count(a)==1
s=s.replace(a,a+'''
 return s.scanSnapshotsVisitor113(notePage,nil)
}

// A nil visitor retains the original full scan result. A summary
// visitor only retains summary values; page and descriptor proofs run unchanged.
func(s *Store) scanSnapshotsVisitor113(notePage func([32]byte), visit func(snapshotDescriptorV1))(valid []snapshotDescriptorV1,issues []VerifyIssue){
''',1)
i=s.index('func(s *Store) scanSnapshotsVisitor113(')
j=s.index('type snapshotPagesGCReport',i)
p=s[i:j]
a='valid = append(valid, d)'
assert p.count(a)==1
p=p.replace(a,'if visit==nil{valid=append(valid,d)}else{visit(d)}',1)
s=s[:i]+p+s[j:]
sys.stdout.write(s)
