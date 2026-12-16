# DF118 ideas (beyond this batch)

- Server-side copy cleaning (UploadPartCopy of live ranges into a new object): saves carry transfer only
  where egress is charged and retrieval is not (F36 bound: 9-19 % in internet cells, nothing in-region,
  a loss on archive classes). Needs an authorized backend to verify copy semantics and pricing; the copied
  object would still need its own read-back under the current trust baseline.
- Rolling proof refresh and range proofs for long-lived remote objects (F36 proof economics): a proof
  policy and its export belong with DF119's backup proof identity.
