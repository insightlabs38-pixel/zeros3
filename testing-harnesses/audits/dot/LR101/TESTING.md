# LR101 qualification

Four native durable/replayed shapes passed all query/mode comparisons,
including empty result, zero page length and marker at the maximum.
The native mix of eight readers and one replacing writer passed at P2/P4
and under race (8.182 s), preserving exact part number and truncation
under replacement. The standalone preview passed 1,344 direct set/marker
comparisons under race, including extreme integer markers, and vet.
Patch reapplied exactly. No full-suite or signed endpoint benchmark claim.
