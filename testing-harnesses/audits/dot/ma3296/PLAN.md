# MA3296: Multipart mark work after unlocking

Keep this independent of changing capture allocation or the signed
writer admission lock. The common part merge eagerly constructs a
diagnostic, copies every accepted chunkRef and decodes every accepted
SHA twice, even with no observer. Test diagnostics-on-demand alone,
then add one-pass digest folding only with no observer. Keep observer
input ownership, order, live/direct membership and all malformed
issues identical, including empty and repeated references.

Profile actual reachability scans on native roots: seeded valid
parts cloned to create dense/sparse byte-sized work; retain a mixed
malformed and all-invalid control. Record allocations and full scan
elapsed time independently from snapshot lock timing and writer latency.
