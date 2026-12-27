# Beyond DF228
- The pool's catalog (16zk) decided by a register instead of its home's If-Match: the value would name the catalog's digest and
  sequence, the catalog itself stays a content-addressed object at the members (so the decision is small, as XLL argues).
- Changing a register's membership by a decided value (joint configurations, CASPaxos section 2.3), instead of a new register.
- A server that refuses writes to roots whose register names another writer (a local fence beside the decided one), so that a
  replaced writer cannot even publish locally.
- A leader per register with a lease would let one proposer skip the peek of reads, at the price of relying on clocks.
