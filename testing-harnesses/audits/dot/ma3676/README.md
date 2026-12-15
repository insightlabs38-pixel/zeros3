# MA3676: singleton LZRC prefetch was doing unused work

On an actual verified envelope with one eligible LZRC frame,
the original speculative helper fetched 114,315 bytes into
its piece context and allocated about 257 KB, despite
returning without decoding any frame. The roster-first
route did neither. When one of two frames was already
decoded, it likewise avoided 114,331 fetched piece bytes
and about 259 KB of allocation. These are helper/request
counters, not device I/O or whole-request latency.

The zero-candidate route still reads nothing. The real
two-candidate route decoded both, fetched the same 228,646
piece bytes and remained in the timing spread of both
stocks. Entire native object payloads, including all
controls, matched in ordinary/race. The real decoder still
verifies and reads required bytes normally when serving a
solo frame. MA3702 is the clean signed-serving gate.
