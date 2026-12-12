# Multipart audit handoff, DF84/85 pin

Base: `1e8387833974f850320e4300b07b1a7cdcfc0d91`. Publication only: `audit/dot`. These patches do not modify S3 protocols, storage formats, supported features, or production branches. Rebase and requalify before use on a newer tree.

| Piece | Qualified standalone source | Distinct evidence |
|---|---|---|
| Part and upload cursors | [MA2414](https://github.com/insightlabs38-pixel/zeros3/commit/9d2628d27fb3256971ae27dfa12fff2d880ce816) | [MA2417](https://github.com/insightlabs38-pixel/zeros3/commit/3801bbb54c493c5d67c87b8dd0b4779ccf8c504b) signed 1,536 raw-decoded replies: dense parts 961→337 µs and late upload pages 32.4→10.4 ms median p50. Small/sparse shapes are not blanket wins. |
| ETag batches | [MA2416](https://github.com/insightlabs38-pixel/zeros3/commit/654ad9d0e0abe5da4f1fb45ad5a858d975a14395) | Exact stock at ten cardinalities and error boundaries; isolated 10,000 part tags allocated roughly 160 KB→69 B. Normal multipart hash wire rule unchanged. |
| Scoped stats | [MA2428](https://github.com/insightlabs38-pixel/zeros3/commit/610fc9b55278c2850a7a5c64726482e58dac3f34) | No second small-map clone on narrow stats; independently instrumented wide/shared-lock controls. Exact signed totals, mutation and abort. |
| Direct response XML | [MA2435](https://github.com/insightlabs38-pixel/zeros3/commit/911d23c2fdb5740093fa37219e7cf81ac544780a) | [MA2430](https://github.com/insightlabs38-pixel/zeros3/commit/651477d64e4eba5665dd74c2bac47c0da1bc54e0) 3,840 byte-identical signed timed replies; 1,000 parts p50 1.25→0.62 ms. Same-host only. |
| Exact proven references | [MA2436](https://github.com/insightlabs38-pixel/zeros3/commit/e3fae2e919a6f042ad60fa242b8d028586a76c45) | Wide method 1.95 MB→393 KB allocated. Signed aligned proof still used zero payload reads on restart, with unchanged fallback handling. Existing opt-in feature only. |

## Separation matters

- Do not sum independent speedups. The signed cursor and XML measurements time different experiment baselines; only their exact correctness is compared inside the combined portfolio.
- The under-lock heap lost on writer wait. The scoped sorted roster helped stable walks but not constant local membership churn; its signed mutation probe is not a deployable default. No resident cache is included.
- Grouped prefix slicing and bounded/unbounded group selection are separate from the portfolio. An unrestricted map aggregate lost on nearly unique groups.
- A wide metadata snapshot's physical allocations, wait time, GC lifetime and writer concurrency are distinct measurements. Do not substitute cumulative allocated bytes for peak heap or physical pack bytes.
- Remote/whole verification preview notes use immutable active DF87 checkpoints, are not part of this bundle, and must not be applied to an active research lane without fresh verification.

Recovery: `run-tools/DF84-85-RESUME.md`, the 25-input multipart-active checkpoint, and `run-tools/df84-85-df87-portfolio-checkpoint.json`. All four audit input manifests agree at overlapping paths (140 unique checked inputs); an independent fresh restore verified the latter 29 paths directly from GitHub twice, without replaying completed Go phases.

## Combined patch

[MA2438](ma2438/README.md) supplies `df84-85-multipart-qualified-portfolio.patch`: zero-fuzz application, producer identity, 19 focused checks, seven targeted races, and both Linux builds. Engine blob `94f863c6a918a7189b24fbc6cda7b53d6e299da2`.

Later independent qualification: [MA2443](ma2443/README.md) supplies `df84-85-multipart-common-prefix-slice.patch`, keeping result bytes and cursors while removing repeated prefix allocations. It is not part of the original MA2438 engine blob.

Optional J2 storage follow-up: [MA2446](ma2446/README.md) qualifies metadata-page buffer reuse. [MA2445](https://github.com/insightlabs38-pixel/zeros3/commit/55bb1546c5ddacf22f089d218b1c66561a6c90e3) physically compares existing inline and paged layouts; whole-store differences remained below 0.4%. [MA2440](https://github.com/insightlabs38-pixel/zeros3/commit/3b56ef24ea406d1c49ad4b29632a3dbc017e43a2) shows historical pages remain needed by valid journal intervals; do not delete by active-upload reachability. [LR735](https://github.com/insightlabs38-pixel/zeros3/commit/badf0dc38f157a06cc9ad85cb6e20057856ccaea) rejected shadow page recuts on the authentic release pairs.

[MA2454](ma2454/README.md) is the separately verified optional metadata-page bundle, sharing comparison logic between multipart and snapshot publication. It is not part of MA2438 and is an alternative to applying both standalone MA2446 and MA2451 patches.
