# DF6 checkpoint

Status OPEN. The [preregistration](PREREGISTRATION.md) is committed at
`c53808f`, with six development and six untouched confirmation archives.
Current work establishes the codec and native access mechanisms.

## First evidence

- The six authentic development packages pass reference Zstandard 1.5.7.
  They declare 32 MiB windows, beyond the native exact-reader intake cap
  of 16 MiB. The largest decoded tar in the development set is 1,638,400 B.
- A bounded wide diagnostic decoder matched reference plaintext. It
  measured maximum real back-references of 444,928 to 1,620,480 B.
- A test-only projection of one header byte admitted all six packages
  to the existing native exact pipeline. Restoring that byte reproduced
  the exact original wire stream. All 48 checked restart reads returned
  the exact source slice. The original intake refusals are preserved.
- Explicit sequences used more packed metadata than the modeled units
  but avoided all history reads in the sampled range restarts. Explicit
  complete replay consumed approximately 10–20 ms process CPU in the
  projected tests, versus 36–62 ms modeled. No block fell back.

## Continuation

Investigate the smallest legal window implied by exact distances and
qualify a native opt-in projection via the existing authority graph and
range-capable proof system. Compare the generic wire patch with aligned
compressed blocks and exact symbol-level residuals. Separate candidate
generation updates from archive and CDC economics. Measure real stored
history, stage cost, signed access and retention. Confirmation histories
remain unopened until a candidate and controls are frozen.
