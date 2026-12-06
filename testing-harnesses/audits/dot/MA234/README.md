# MA234: Native bundles and snapshots survive a mixed page source

**PROMISING preview.** Install a private test reader in the actual
Store, ahead of its loose-page reader, for pages present in a
verified directory. Unmapped pages still come from ordinary loose
files. Stock walker CRC/SHA, ordering and portable digest checks
remain in force. No on-disk engine feature or default changes.

520 real native objects, three paged snapshots, and six of twelve
raw snapshot pages physically packed. The stock A/A export was
byte-identical. Mixed summary, full snapshot bytes, exported
bundle (306,652 B in initial run; 306,666 B in the race repeat),
and import into an ordinary destination matched stock exactly
within both runs. Fixture UUID issuance explains the inter-run
bundle difference; no cross-process equality is claimed.

Deep object verification and 12 simultaneous catalog/frame reads
passed under race. Reopen works after reinstating the checked provider.
Without it the store cannot return a catalog; a missing authoritative
slab also fails even with a loose copy present. This is not an
automatic-open implementation or a license to retire loose pages
with the existing store marker. A persisted feature must fence
older binaries and initialize the reader before use.

See [reproduction](REPRODUCE.md). Next MA235 verifies that exact
marker gate, automatic open, mixed reachability and loose-only GC.
