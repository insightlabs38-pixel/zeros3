# MA4800: qualified bounded snapshot restore index

Pristine DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd;
one standalone stamp ec2e6ffd2843b02d64e4f9de6eb18894d4a665ec. The lookahead pointer
array now tracks the pipeline width, not every snapshot entry.
The previously launched witness stays the same descriptor. Commit
order, fallback/rewitness, batching, server paths and on-disk or
wire format are unchanged.

Eight ordinary and eight race groups passed, including DF89
legacy/paged sequential equivalence with mid-run deletion and
conflict, DF100 inline/reissued witnesses, DF121 session/batching
differentials, and FB02 session compatibility/deletion. Three
focused retire-all, Linux amd64/arm64 and exact forward/inverse
also passed. The ARM build used a checked regular alternate path.

Six synthetic million-slot allocations measured 48,021,504 bytes
for each stock control versus 384 bytes with width eight, both
normal and race. This isolates only the lookahead pointer index:
full snapshot entries, prepared descriptors and transferred data
are unaffected, and no total RSS or restore latency claim follows.
