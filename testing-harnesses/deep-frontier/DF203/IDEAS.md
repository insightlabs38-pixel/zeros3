# Beyond DF203

1. **Rules by tag.** Tags are S3's other filter, and backup and data tools set them (`x-amz-tagging`). They would be metadata beside the manifest that can change without a new version; rules, copies and
   lists would then have to read them. It needs a row form of its own.
2. **Rules for typed roots.** Volumes, trees, streams, captures and checkpoints each have a `keep` of their own, by count. One vocabulary of ages, carried out by the same runner, would let a server end nightly
   generations after 30 days without a client that remembers to.
3. **Transitions as placement.** The store has tiers and a remote, chosen by policy file. `Transition` after N days to a storage class could be the S3 spelling of that policy, once ages count in it.
