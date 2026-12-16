# MA4094: raw literal volume is a poor deferred-builder guard

All six shapes retain exact frames, references, copy layout and
reconstruction under ordinary and race. Five order-rotated ordinary rounds.

| Shape | Matched ops | Literal bytes | Stock allocated | Always deferred allocated |
|---|---:|---:|---:|---:|
| Relocation | 58,645 | 124,576 | 93,119,104 | 89,809,256 |
| JSON records | 7,743 | 12,304 | 7,237,488 | 7,078,040 |
| Unrelated 1 MiB | 1 | 1,048,576 | 12,717,608 | 12,717,592 |
| Real OLMo slices | 1 | 786,432 | 9,432,600 | 9,432,600 |
| Real Pythia slices | 1 | 786,432 | 8,734,384 | 8,734,360 |
| Real SmolLM2 slices | 1 | 786,432 | 9,448,080 | 9,448,352 |

Both predeclared guards skip relocation (the only multi-MB
allocation improvement) and trigger on all-literal shapes that
save no meaningful memory. The real OLMo and Smol encoder cases
slowed in ordinary median under both guards. The pure byte matcher
found no COPY shares in these actual training slices; this is not
an appraisal of ZN7's aligned numeric prediction.

Hold deferred construction and both literal-share guards from
production. A future selector should distinguish fragmented matched
programs from one large literal, but prove it on a genuinely
fragmented held-out archive first. The separate qualified MA4092
lane/envelope patch is not part of this experiment.
