# DF6 preregistration

Baseline `64fbd993020c86dcc1513357b2012d59a6221807`. Select Zstandard.
DF3 provides the native exact-candidate and physical-placement interfaces.
DF5 establishes independent physical and logical recovery tests for compiled
closures. The pinned Arch Linux Archive histories in `fixtures.tsv` are
the producers' original `.pkg.tar.zst` streams. The six development files
are valid single-frame XXH64 streams according to the reference Zstandard
1.5.7 CLI. The two confirmation families were downloaded and SHA-checked
only. Independently download them again before frozen confirmation.

## Question and mechanisms

Can an exact Zstandard representation retain materially less physical data
across version histories while still serving ranges of the original
compressed bytes at bounded native cost?

Z3-25 already provided a strict independent exact-replay parser, with a
standard-lib-only native successor in `zeros3.go`. It showed that storing
whole wire blocks alone could be worse than CDC and that plaintext plus
a reconstruction program could save space on large synthetic layers.
Binary-heavy input and high-effort encoding increased side information.
Z3-25's R-series and local Go re-exports are regression controls. They are
not the new authentic package comparisons.

Zstandard's literals and sequence streams differ materially. Literal
Huffman tables can be inherited. FSE symbol encoding is reverse-state
dependent, so equal symbol substrings need not have equal compressed
bits under different tables or incoming states. Repeat offsets and an
earlier decoded window affect semantic reconstruction. An exact output
prototype cannot substitute a fresh encoding of equivalent plaintext.

1. Characterize the actual native frame/block and symbol decisions,
   including table inheritance, checksum, restart distance, literal and
   match counts, decoded offsets and direct compressed reuse. Validate the
   native parser against reference Zstandard output and exact replay.
2. Compare compressed-domain block or section alignment plus byte/bit COPY
   and literal residual against strong native arbitrary-wire bit patch,
   CDC and standalone Zstandard patch-from. Target independent sparse
   output. Quantify how cross-version alignment and wire-state churn
   affect physical savings. Preserve any raw fallback.
3. Compare native modeled or explicit Zstandard replay against
   representation sharing below the unit boundary. Use explicit normalized
   sequence records to separate entropy-table state from token decisions.
   Seek exact reusable sequence runs or predict target decisions from a
   basis and encode residuals. Compare raw residual size, immutable
   dependency accounting, pack placement, index and access costs.
   Prefer existing exact replay and virtual component paths where possible.
   A byte-replay oracle using the original base is a ceiling, not a shipped
   representation. Check whether source window access, inherited entropy
   state or physical per-unit references dominate.
4. Run promising candidates as actual native bodies. Match range and whole
   signed requests and physical retained history against archive and CDC
   plus the strongest existing zstd representation and CLI control.
   Compare two targets and all three versions, then snapshot retention,
   prune, GC and reopen. Price additional bases and state, selected extent
   width, stage writes, post-prune physical allocation and decoder work.
   Verify fast reads against exact original wire bytes and independent
   reference plaintext hashes.
5. Qualify bounded updates, entropy-state damage, skippable/concatenated
   frames and dictionary refusal as applicable. Gate any new format and
   test old-reader refusal. Existing optimized behavior remains the default.
   Freeze finalist and query corpus before independent confirmation.
   Distinguish an algorithmic limit from immature matching or encoding.

The comparator set includes the actual native authority/archive planner,
its existing seekable exact Zstandard body, standard CDC, generic exact
wire bit patch and independent Zstandard CLI patching. No new threshold
for stores, minimum gain, or development duration is preregistered.
Report non-dominance or a measured structural limitation with all cost
components and the tested eligibility envelope.
