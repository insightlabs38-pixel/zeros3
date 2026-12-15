# MA3772: test seeker detachment at the actual default cache budget

The natural wheel proof used deliberately small caches. At the current
96 MiB default, a single ZIP table is limited to 24 MiB admission.
Preserve an official wheel's existing compressed entries and append
synthetic legal ZIP metadata to cross that limit. Verify exact ranges,
prove independent table rejection / seeker admission, and measure
live heap after collection with only the seeker's cache retained.

This is default-budget reachability on a controlled unusually wide
archive, not evidence of real-world prevalence. Preserve the tested
on-disk formats, byte checks, index validation, and the exact clean
MA3770 stamp. No additional change to admission or feature flags.
