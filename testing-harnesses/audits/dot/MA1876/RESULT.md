# MA1876: Integrated ordering does not support a default radix switch

Pinned DF79, 36 identical reports and 108 exact signed checks.
On 65,536 chunks in striped pack order, pure radix reduced median ordering
wall time 15.27→6.61 ms but whole Verify CPU only 275.89→271.05 ms.
On grouped packs whole CPU moved from 257.51 to 298.76 ms. A gate using
>=1/8 offset descents or adjacent pack switches selected neither layout;
the striped trace had only 1,919 descents and 4,095 switches. Whole CPU
with this gate was 283.76 ms grouped and 281.44 ms striped. Retain the
default comparator; adjacency is not a reliable predictor here.
