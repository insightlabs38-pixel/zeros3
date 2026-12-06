# MA164 qualification

42 existing/added native top-level tests passed, and the same 42 passed
under race (4.889 s). Signed part listing after replay included sparse
heads, dense tails, an overwritten part, max-parts 0/1/16/48/1000 and
markers through 10,000. Existing signed upload listing covered same-key
pairs, delimiters, restart, removed uploads and read-only behavior.
The 10,000-active-upload mixed test used eight readers and concurrent
durable upload creation. Paired elapsed ratio 0.399×; reader tail ratio
0.237×, writer median and tail ratios 1.196× and 1.037×. This is a local
burst, not a production percentile. The mixed test passed under race.
Exact compatibility fallback test, standalone build/vet and patch reapply
passed. No full-suite or remote service claim.
