# Active Dec 12 multipart and independent DF87 preview stages

Source checkpoint only. Earlier portable recovery instructions still apply: restore the exact DF84/85 baseline, audited source inputs and fixtures, and use native phase receipts to resume; do not overwrite later results or rerun certified stages.

- MA2437: grouped prefix slice and preaggregation experiment. MA2439 uses its exact test product and is gated on its success; grouped top-K is not a product patch.
- MA2438: clean compositional qualification guarded by the completed MA2414, MA2416, MA2428, MA2435 and MA2436 gates. Its generated source and patch must not include any of the grouped experiments or roster cache.
- MA2440: actual native local filesystem lifecycle of opt-in J2 multipart part-page files. It does not delete them or infer a reclamation frontier.
- MA2441: exact opt-in page serializer buffer and duplicate comparison candidates, separate from retention.
- MA2442: isolated DF87 preview compact-job candidate. Recover its 353 root blobs with the same restore-pinned-root.py using its own manifest; this is the immutable `ead4660` checkpoint, not a READY or integrated branch. Native/race results are not claimed here. Do not write the DF87 branch.

Both stage families use the same native stage lock. Use the existing audited toolchain and receipt scripts, and only report measurements after their matching inputs and status verify.
