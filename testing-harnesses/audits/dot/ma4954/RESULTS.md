# MA4954: pre-size the exact decision map, hold linked members

Pinned Go selector and pricing; the harness provides synthetic registry, physical usage and stat-time callbacks. Every arm looked up the same usage paths; the stat routine asserted the exact original order and count, including missing/future times. Both test binaries passed seven sizes/mixes, eight rounds with two flanking stock controls.

On 32,478 registered members in eight-member bundles the output-map hint cut normal allocations 2.080→1.471 MB and normal wall 10.792→8.663 ms (7/8 wins); race allocations 2.113→1.504 MB, but race wall 47.315→48.725 ms (3/8 wins). At 8,119 in 13-member bundles, allocations 0.465→0.312 MB and normal wall 1.849→1.432 ms. At sparse 248 of 32,768 the absolute saving was just ~4 KB; the hint sizes to actual membership, not inventory length. Singleton 32,478 race timing was also mixed. No full maintenance speedup claim.

A fallback linked roster regressed allocation in all three bundled geometries (e.g. 2.080→2.337 MB), and several CPU/wall cells. Hold it. Presizing only is a small candidate that leaves stub-age reads and registration order untouched; qualify independently on real remote selectors before publication as a clean patch.
