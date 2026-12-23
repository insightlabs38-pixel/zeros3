# Held-out plan, fixed before any of these inputs was read by the lab

Engine blob e81a1e84100831fb02836ec3c0a5ac274677cc7e. Development input: ten redis releases (7.2.0 to 8.0.1), one round.

- **Authentic:** curl, the last 30 tags of `^curl-(7_8|8_)[0-9_]*$`; nginx, the last 40 tags of `^release-1\.2[0-9]\.[0-9]*$`, once with
  every version kept and once pruned to one. Each release puts the files that changed, then one online pass runs.
- **Synthetic, labelled so:** small overwrites (20 x 3000), large objects (6 x 64 MiB), a 64 MiB volume with scattered 8 KiB writes (10 x 520).
- **Arms:** coded, copies (k=1, the same guarantee), each incremental and written whole every time; packs only, twice (A/A). Six domains, m=2.
  Rounds rotate the arm order: 3 for nginx, 2 for curl, 1 for the synthetic ones. Foreground: 4 rounds of packs / coded / packs.
- **Expected, else said so:**
  1. every last generation restores from four of six domains and equals the source's state;
  2. coded allocates at most 0.6 of copies, incremental writes at most half of full, on both authentic histories;
  3. a generation's root stays under 16 KB, and metadata packs under 12;
  4. generations add at most 10% CPU to ingest and maintenance on the authentic histories;
  5. foreground p50 and p99 of PUT stay within the A/A spread.

# Second set, fixed after the first and before any of its inputs was read

The first set (raw/holdout1.jsonl, engine above) missed 4 and 5, and 2 on curl. On the development input alone the coder went from DEFLATE 6
to 1 and the merge rule from twice to once the smaller packs. Engine blob 87425f97fae38b0098f13bd7bc938b61a9b0b898. New inputs: libuv, the last 40 tags of
`^v1\.[0-9.]*$`; openssh-portable, the last 25 tags of `^V_[0-9_]*_P[0-9]*$`; every version kept. Arms coded, coded-full, copies, packs, packs;
3 rounds each; foreground 4 rounds. The expectations stay as they were.
