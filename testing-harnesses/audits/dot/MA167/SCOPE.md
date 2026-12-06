# MA167 next: test bounded recipe reuse in actual J2 replay

Price the existing one-entry recipe witness against small bounded sets,
a hot repeated table, and file-read/verified decode cost. Use rotated
native recipes with many logical writes, exact independent replay and
failure controls. Keep the same current-replay lifetime, authenticated page
reads on each miss, and no changes to persisted bytes. Compare an
allocation-only hex/ref reuse control on related recipes. Preserve negative
results and include fully distinct and single-recipe fixtures.
