# MA4432: same immutable pack snapshot with active placement flips
Do not rescan a pack roster against itself or rebuild the separate old
level set when a dirty mark keeps the exact packState pointer. Preserve all
flips, transients, density fallback, retirement/append checks and locator
verification. Compare actual changed-digest packs, identity/reconstructed
snapshot, retirement and append. Benchmark padded metadata separately;
independent from quiet class-map and pre-order patches.
