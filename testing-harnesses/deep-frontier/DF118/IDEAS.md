# DF118 ideas (beyond this batch)

- Server-side copy cleaning (UploadPartCopy of live ranges into a new object): saves carry transfer only
  where egress is charged and retrieval is not (F36 bound: 9-19 % in internet cells, nothing in-region,
  a loss on archive classes). Needs an authorized backend to verify copy semantics and pricing; the copied
  object would still need its own read-back under the current trust baseline.
- Rolling proof refresh and range proofs for long-lived remote objects (F36 proof economics): a proof
  policy and its export belong with DF119's backup proof identity.
- Pricing the carry from DF23 disk-cache pages actually present (the rule now assumes a full download),
  and a minimum-duration-aware collect that defers deleting a just-retired object until its minimum
  storage duration has passed when that is free (archive classes charge it anyway).
