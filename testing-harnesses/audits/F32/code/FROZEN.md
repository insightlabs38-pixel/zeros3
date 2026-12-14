# F32 frozen evaluation rules (committed before any held-out byte is fetched)

Frozen at UTC commit time of this file. Engine pin research/next 690e79c4d. Every rule change after this
commit is listed in README "Disclosures" with its reason.

## Held-out families (fetched only after this commit; never used for development)
- c-tgz: npm eslint 10.13.0, 10.14.0, 10.15.0, 10.16.0 (.tgz)
- c-sdist: PyPI pip 9.0.0, 9.0.1, 9.0.2, 9.0.3 (sdist .tar.gz)
- c-gotgz: npm lefthook-linux-x64 2.2.1, 2.2.2, 2.2.3, 2.3.1 (.tgz with a Go binary)
- c-goelf: the extracted lefthook Go ELF of the same four versions
- c-wheel: PyPI uv manylinux x86_64 wheels 0.9.4, 0.9.5, 0.9.6
- c-model: bert_uncased_L-2_H-128_A-2 (safetensors and pytorch .bin, same weights) + three tiny-BERT finetunes
- c-parquet: SQuAD rows, zstd parquet, 4 seeded edit versions (gen32.py seed 3301)
- c-sqlite: GSM8K rows, live sqlite file copied per version (gen32.py seed 3302)
- control: ctl-rand (3 random 4 MiB objects) as in development

## Arms (lab harness zeros3_f32lab_test.go, one run at a time, serial)
- A0 default    pin binary, policy default, stages ogsks
- A1 strong     pin binary, policy strong (archive + canonical/executables/splice/hard codecs), stages ogsks
- A2 strong+M1  lab binary, ZEROS3_AUTH_PACKED_OUTPUTS=1, policy strong, stages ogsks
- A3 default+M1 lab binary, ZEROS3_AUTH_PACKED_OUTPUTS=1, policy default, stages ogs
- A4 strong+M1+explicit headers: A2 plus ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1, stages ogs
- A5 strong+M1 pruned: A2 with stages oPgs (keep last version)
- External: ext32.py (per-object zstd-19, 256 KiB frames, xz -9e; solid xz -9e, solid zstd-19 long)
Metric for storage: phys_noplan of the F32SNAP after the named stage (s1 = online, s2 = after offline
compact); the plan cache is reported separately and in a total. Reads: 4 KiB ranges (64 per live version,
seed 3232) first and warm, whole reads, F32AMP read amplification; then verify -deep.

## Hypotheses and decision rules
- H1 realization gap: in A1, s1 exceeds s2 by >= 30% on every held-out family where strong applies a canonical
  or delta form (forms rep*/delta present).
- H2 M1 storage: A2 s1 <= 1.10 x A1 s2 on those families, and A2 s1 <= 1.01 x A1 s1 on every family;
  A3 s1 within 2% of A0 s1 on every family.
- H3 exactness: every arm reads every version exactly (whole and ranges) and verify -deep is ok.
- H4 same decisions: A2 records (F32OUT digest) equal A1 on every family.
- H5 access: A2 warm 4 KiB p50 <= 1.25 x A1 warm 4 KiB p50 (A1 read after compact).
- H6 frontier: A4 vs A2 cuts replay units per 4 KiB read by >= 40% and warm p50 by >= 30%, costing <= 2% of A2 s1.
A hypothesis that fails is reported as failed; no threshold is moved after this commit.
Timings are single runs on a shared 4-vCPU cloud VM (A/A repeat on one family is reported as the noise check).

## Amendment 1 (2026-12-14 ~00:05Z, before any held-out run started)
The development run d-wheel/strong spent over 45 minutes in its 4 KiB range reads (about 15 GB read for 512
reads of 12 MB wheels). For c-wheel only, every arm takes 32 range reads in total (F32_NREADS=32) instead of
64 per version, so the held-out queue finishes. No threshold or other rule changes. The slow read itself is
reported as a finding.

## Amendment 2 (2026-12-14 ~00:30Z, before any held-out run started): arm A6 and H7
Development found that served ranges of model (kind 8) representations, which the default policy selects for
model checkpoints, reconstruct the whole object per range (d-model default: 14.7 MB stored read and 66 ms per
4 KiB range). M2 (ZEROS3_MODEL_RANGES=1) routes them to the existing exact model range reader.
- A6 default+M2: lab binary f32lab.m2.test (M1 code present, its switch off), ZEROS3_MODEL_RANGES=1, policy
  default, stages ogsks, family c-model only (runs after the frozen queue).
- H7: on c-model, A6 warm 4 KiB p50 <= 0.10 x A0 warm p50 and stored bytes per 4 KiB read <= 0.10 x A0;
  every read exact and verify -deep ok; A6 s1 within 1% of A0 s1 (same decisions).
