# LR696: Distinguish layout from read-path widening

- [Niu et al., FAST '26, DRBoost](https://www.usenix.org/conference/fast26/presentation/niu), §4.3: a layout can remove physical fragmentation without widening request intervals. Its MSR coding and inter-node reconstruction don't transfer to these ZeroS3 bundles. The comparable cost is page fragmentation after physically assembling the same immutable member packs.
- [Zou et al., FAST '21, AVAR](https://www.usenix.org/conference/fast21/presentation/zou): across-version arrangement can improve deduplicated restore locality. MA2214 explicitly includes three retained histories rather than pricing only the latest and preserves deduplication, pack identities, and bundle membership.
- [Cao et al., FAST '19](https://www.usenix.org/conference/fast19/presentation/cao): duplicate chunk rewriting can improve restores but changes the storage cost. MA2214's much narrower same-size reorder does not show a benefit on these measured bundles, so it does not justify expanding into duplication or physical rewrite.

The useful experiment after the MA2210 null result was to keep the actual page intervals and body identity fixed in a whole-read geometry model. Both archive histories prefer the original stock order; there is no evidence here for a storage layout change.
