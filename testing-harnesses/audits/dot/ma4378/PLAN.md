# MA4378: avoid allocating rows for already-retired pack members

On DF117/118 the incremental tier selection still converts the
entire pack roster to usages, then compacts gone entries away.
Compare counting the masked gone bitmap then constructing just
live candidates, with a low-retirement stock threshold. Every
reported field, order, open/retired skip, tail mask and framing
must match. Measure native allocation/CPU for generated rosters
only, not placement latency or physical reclaimed bytes.
