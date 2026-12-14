# MA3046 · Qualified independent audit portfolio for DF94

Apply [one patch](sealed-df94-independent-audit-portfolio.patch) to
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`,
engine blob `5b26f4bbe9120694084db55cb7cb761681b8af66`.
It includes the qualified MA3039 portfolio and MA3040's shared-base
reader, not the held incoming import or session layout variants.

All 42 focused and the same 42 race groups passed. That includes
DF94's matcher, cache cap and table identity, packed and inline corrupt
delta bases, portable restore, exact signed archive queries/ranges,
and abrupt publication. The semantic patch inverted exactly to DF94
before restamping, producer closures unchanged; exact final reapply
and both Linux builds passed. No full fast-suite rerun. The
pre-existing flaky inventory test is tracked separately in MA3045.
