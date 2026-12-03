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

## Rule 6: near seeds (frozen 2026-12-03 ~22:25Z, after the dev screen, before any held-out run of it)

Engine change after rules 1-5 were confirmed on their own holdout lanes (which ran without it).
6. **Near-seed residual copies** (`xdNearIndex`): a literal run of at least 32 bytes left after residual
   extension is nominated a base offset by sampled near seeds (16 bytes, the low byte of each 32-bit word
   masked; 1 in 16 positions, sparser above 64 MiB bases so the table stays at most 2^23 slots, 64 MiB).
   It becomes one residual copy when at least 3/4 of its residual bytes are zero or repeat the byte four
   back; each residual program (matcher copies, demoted copies) is coded with and without near copies and
   the smaller frame wins. In-memory frames index each envelope base per encode; windowed indexes build
   the table in the same pass as their anchors. `noNear` turns it off. Chosen on dev pairs only
   ([approx-probe](raw/approx-probe.jsonl), [gate](raw/approx-gate.jsonl), [sampling](raw/approx-sample.jsonl)):
   yq ×2, kubectl ×2, grep, TypeScript, mime pairs. Gate alternatives: zero >= 1/2 (negative on yq .5, grep,
   TypeScript), zero >= 3/4 (rejects every-word relocation, the motivating case), explained >= 3/4 (chosen).

Held out for rule 6: tf-elf, gosrc-tar, bb-elf, sed-tar, can-json (rules 1-5 holdout lanes did not
measure rule 6), plus fresh families helm-elf (Helm 3.16.0-.3, Go) and rg-elf (ripgrep 13.0.0-14.1.1, Rust).

Rule 6 adoption criterion (written 2026-12-03 ~22:40Z after the dev lanes, before reading any rule-6 holdout
result). Dev lanes (cold, after LZRC recode): archive yq -0.20%, kube -0.25%, SQLite -0.28%, text 0; mixed
yq -0.14%, kube -0.15%, SQLite +0.61%, text 0. Near stays default only if, on the rule-6 holdout:
(a) cold allocation summed over families with deltas decreases in both profiles; (b) no family grows more than
0.5% in either profile; (c) lane optimize wall is at most 1.15x the nn lane. Otherwise the default is off
(`noNear` becomes the default and the mechanism is reported as a negative or limited result).

**Rule 6 disposition: removed from the engine.** The holdout met (a)-(c): cold allocation -0.11% (archive)
and -0.10% (mixed) over seven families, largest growth +0.36% (ripgrep, mixed), optimize wall 1.08x. The
signed windowed panel, run afterwards, showed what the gate did not price: near copies jump to distant base
regions, and on terraform the windowed delta read cold through signed GETs slowed from 210 to 974 ms whole
(p50), 2.4 to 10.8 ms per 1 MiB range and 1.1 to 2.0 ms per 4 KiB range ([signed](raw/signed-windowed.jsonl)).
A -0.1% storage gain does not pay for that, so the mechanism was taken out rather than left as a switch
without an operating region. Every rule-6 receipt reproduces at `6d6a599`.
