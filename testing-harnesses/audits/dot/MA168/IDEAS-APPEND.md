- Cross-check three terrain choices before any adoption: JSON for existing
  compatibility, current pages for repeated cross-record refs, compact
  inline for unique or internally repetitive records.
- Keep writer format scope separate from J2 grouping decisions. The
  one-record prototype doesn't change acknowledgement guarantees.
- For runtime performance next measure actual journal flush contribution
  and acknowledgement timing before proposing multipart group batching.
