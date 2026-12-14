# Pack audit portfolio

Pinned engine: `research/next@690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd`.
This branch holds audit artifacts, not production merges. Standalone
patches carry source metadata for that exact pin; do not stack their
generated stamps. Use a tested combination where available.

## Ready for independent integration review

1. [MA2831: empty retirement leaves the locator clean](ma2831/README.md).
   A tested correctness invariant with no changed pack bytes. To also
   take the large-inventory tier-local planner, use the independently
   qualified [MA2834 bundle](ma2834/README.md).
2. [MA2814: active-segment footer reserve](ma2814/README.md). No layout,
   write-count, or sync change; exact seals and five recovery points.
   The paired dense allocation improvement is not a universal 44%.
3. [MA2846: discard wide digest scratch for a narrow pack](ma2846/README.md).
   A 25% worker CPU result belongs to the measured wide-to-96-row mix,
   not generic startup or large-pack runs.
4. [MA2827: verify small all-raw pack payloads in place](ma2827/README.md).
   V1/V2 exact, focused race and remote recall/proof gates; only the
   full verifier in the bounded shape changes, not direct PUT or GET.
5. [MA2823: counted cold-carry dictionary groups](ma2823/README.md).
   Lower isolated CPU and allocation, strong native carry controls;
   no claim about total maintenance time or saved pack bytes.

## Keep separate or hold

- [MA2818](ma2818/README.md) combines the footer reserve and a separate
  dense writer change. [Ordinary pack geometry](PACK-THRESHOLD-SCOPE.md)
  cannot reach the latter's 8,192-row threshold.
- [LR806](lr806/README.md) and [MA2842](ma2842/README.md) proved compact
  byte and physical-block savings on tiny-record native packs, but
  retrieval and full locator results do not support format adoption.
- [MA2833](ma2833/README.md) held the reload-only speedup; the full
  workload did not reproduce the isolated no-op scan win.
- Current follow-through: [MA2848](ma2848/README.md) descriptor lookup amortization and
  [MA2849](ma2849/README.md) snapshot ownership. The initial
  prototype is superseded by the independently qualified [MA2853](ma2853/README.md).
  [MA2847](ma2847/README.md) rejected the word-decode gain after an
  applied identical-path placebo.
  [Recovery kit](recovery-pack-audit/README.md) restores exact inputs.

[MA2850](ma2850/README.md) confirmed the descriptor-column CPU gain
in real serial publication. The reusable [MA2853 patch](ma2853/README.md)
qualifies the closed-pack guard and immutable snapshot lifetime.
[MA2852](ma2852/README.md) holds eager initialization under segment churn.

[MA2864](ma2864/README.md) is the independently source-stamped dense
persisted-locator binder, for reuse as a standalone patch. Partial
coverage had near-parity whole reopen; [MA2869](ma2869/README.md) reproduced 7% less CPU and 8% less wall
at 1.114M naturally persisted rows on the default resident threshold.

[MA2875](ma2875/README.md) is the independent exact descriptor reserve
qualified on top of the dense fence. Its combined patch is the one
to replay against the raw base; the increment targets exact MA2864.

[MA2880](ma2880/README.md) is the independent large-run metadata
buffer patch layered on the dense fence. It excludes MA2875 and
workers; [MA2884](ma2884/README.md) explicitly composes the compatible
changes on the closed DF91 read-only pin and passes signed/race on ext4.

Performance scope: Go testing.T.TempDir used runtime tmpfs here.
Native byte/signed/race proof is unaffected; media timing and ext4
space claims require explicit workspace-backed fixtures.

[MA2887](ma2887/README.md) verifies the dense default-million reopen
on real ext4, including measured nonresident sampled pages. Warm wall
benefit reproduced; cold wall remains noisy.

[MA2889](ma2889/README.md) is the independent, source-stamped DF91
grouped-authority seal reservation patch. It is separate from the
combined locator patch; do not stack generated source seals.

[MA2896](ma2896/README.md) independently qualifies eliminating
repeated superseded-group sequence entries on DF91; no grouping or
retention semantics change and no source-stamp stacking.
