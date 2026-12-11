# MA1228: native bounded reader-at upload preparation screen

Transfer LR451 geometry to Go. In a client-only proof, compare the
current two passes over immutable archive extents (whole hash, then
materialize each part and hash it) with a fused whole/part hash and
replayable section readers. Use the same immutable bytes, count every
source read, compare all digests and part boundaries including the
short final part, and measure process allocation in interleaved arms.
No HTTP, stubs or uploader changes. Transport and body ownership
remain separate qualification gates.
