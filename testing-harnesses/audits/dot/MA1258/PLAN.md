# MA1258: qualify singleton cohort ownership with the guard already ported

Collect the first owning scope/bucket/key string inline per pack.
Promote on the first different root, then use the same bounded set,
sorted hash and shared-overflow convention as the incumbent. Leave
candidate order, eligibility, observer and layout unchanged. Layer
after MA1248 without any upload transport changes. Test exact empty,
singleton, small and over-cap cohort IDs, native repeated dry plans,
applied bundles and signed/deep proofs. Standalone and exact MA1248
add-on forms, normal/race and Linux builds.
