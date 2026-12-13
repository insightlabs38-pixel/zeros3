# MA2797: offset-slice savings did not make a solid serving win

Scoped MA2790 uniform addressing to at least 128 pieces and a
positive equal stride with optional shorter tail. Irregular lists
keep exact offset arrays. Independent boundary oracle covered empty,
short, irregular, uniform and near-uniform sequences and EOF.

Two authentic 8 MiB, 128-piece signed libarchive objects use existing
native packs, format, and authority records; eight-piece archive roots
are the unaffected control. Stock and candidate ran in the same
binary with six reversed pairs per shape and cache budget. Deep
verify passed and all 4,896 signed whole/range responses were exact.
Pack and authority input files remained unchanged.

- Long range saved 97.8–99.0 KiB allocations per 96 reads, close to
  eliminating one 1 KiB slice per request. Total allocation saving
  only 0.4–0.6% of the full signed lane.
- Long cache-off range CPU/wall were 1.151/1.144× with five losses.
  Default-cache range point estimates were 0.888/0.883×, only four
  wins. Even the unaffected short catalog showed one noisy whole
  CPU lane. No reliable serving benefit under both budgets.

Keep stock. Pure lookup gains from MA2790 do not justify a new
fast-path branch at this scale. Preserve the guarded experiment.
