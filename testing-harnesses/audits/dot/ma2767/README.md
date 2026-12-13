# MA2767: keep stock legacy directory listing

All 48 native arms matched sorted digest lists exactly, including
29 intentional case-variant duplicates, harmless unrelated entries
and nonmatching shards. Four paired rounds each compared stock,
unsorted per-shard reads, fixed-length digest comparison, and both.

- With 24,000 files, neither candidate reliably reduced allocation
  or elapsed work. Combined paired elapsed was 1.08×.
- In 256 empty post-regroup shards, raw unsorted reads lost all
  four elapsed pairs, with unchanged allocation.
- On a 2,077-entry compatibility roster, the combined treatment
  allocated about 2% less but was slower in every paired round
  (median elapsed 1.45×).

Keep the original directory reading and digest handling. Preserve
this exact failed performance probe rather than revisiting the
same obvious-looking sorts without new evidence.
