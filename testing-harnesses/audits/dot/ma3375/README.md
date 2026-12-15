# MA3375: guarded repeated-prefix CDC, exact DF103 candidate

Standalone engine `fd7fd1f9ccdd26d1f7c91b86e8644d100656a39f`. Admit the repeated-byte
scanner only in eligible pipelined ingest buffers. Inside
the scanner, only sufficiently long uniform prefixes and
low masks qualify; early cuts are checked normally and
continuation state is unchanged. Scalar ingest, CDC format,
ordinary object chunk identities and other code paths stay.

Seven focused normal/race groups passed, including exact
cut tuples/masks, fresh signed repetitive/random ingest,
incumbent boundary equivalence, and pipeline cleanup.
Producer identity, exact inverse and both Linux builds
passed. No profiling syscalls, explicit thread controls,
counters or user-facing knobs are part of the clean patch.

[LR915](../lr915/README.md) is the splitter CPU measurement;
[LR914](../lr914/README.md) shows why not to claim a general
full-process speedup from that. This is a narrowly supported
portable candidate, not a persistent format change.
