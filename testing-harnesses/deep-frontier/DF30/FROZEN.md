# DF30 frozen rules (fixed before the held-out families were run)

Frozen at the engine of commit `514f980` plus the F9-006 canonical cache (no rule depends on it).

1. **ZW3 windowed records** (objects above 32 MiB): every segment is an XD frame program over the one base,
   coded by `xdFramePayload` exactly as an in-memory frame (no dictionaries). Default on; `noWindowCoding`
   writes ZW2. Store feature `zw3` is raised before the first ZW3 record.
2. **Residual copies** in ZW3 segments as in DF25 (default on; `noResidual` turns them off everywhere).
3. **Demoted copies** (`xdDemote`): in every frame that holds literals, one extra residual candidate in which
   copies shorter than **64 bytes** that leave the previous copy's diagonal (base, off - tpos) are literal.
   The smaller coded program wins, ties keep the incumbent. Applies to in-memory XD frames and ZW3 segments.
   `noDemote` turns it off. L = 64 chosen on dev (yq, kubectl, caniuse SQLite pairs) from {16, 32, 64, 128}.
4. **LZRC segments** at publish (`dwDcoreWLZRCRecode`), DF29's rule unchanged: a segment takes LZRC when
   the bytes saved pay for 25 ns per program byte at the profile's whole and sparse read rates; never in the
   hot and warm tiers; every LZRC payload is decoded back before use. The planner prices DEFLATE segments.
5. No anchor density, window, segment or locality parameter changed.

Held out until frozen: gosrc-tar (Go 1.23.0-.3 source tars, 132 MB each, streamed above 128 MiB) and
tf-elf (terraform 1.9.0-.3, 89 MB), plus DF25's holdout families (caniuse JSON, sed tar, .tgz, .tar.xz).
Dev (opened while choosing): yq-elf, kube-elf (kubectl 1.31.0-.3, 56 MB), can-sqlite (40-44 MB), the
rest of DF25's dev families.
