# LR29 reproduction

Use the same Go 1.27.0 and Zstd 1.5.7 as MA40. Reproduce MA40's verified fixture directory, including its independent net/http encoder levels, and set LR29_FIXTURES appropriately. Recreate the LR29 stock source by applying MA40/patches/full-composition-from-df38.patch to immutable DF38 at 7a97e801e273c9a56317590a25b14cfd5549bb70. The qualified source SHA-256 before the LR29 changes is 45ef8bd7683a6f5f2b7dbf7c012278df8b1620667f1d0cd0ce942896b24502fc.

Create an empty scratch directory, copy code/ into it, and place the pinned source and go.mod under variants/stock. For requested, ring and sparse use code/range_variants.py with that source, the lane name and destination zeros3.go; gofmt the resulting source, copy go.mod everywhere, and run screen.sh then prefix_score.sh. The compact24 exploration builds atop ring via compact24.py. Summaries use summarize.py raw screen, prefix, or compact24, and raw samples retain each process. Reproduce packed-policy evidence with policy_test.go plus native_test.go, separately from timed tests.

For native construction and signed proof use the pinned DF38 test package/fixtures, replace its zeros3.go with the ring lane, overlay native_test.go/store_test.go and LR28 parse_test.go/signed_test.go, then run qualify.sh there. This tests normal exact proof and existing admission behavior in scratch, not changes to the default storage policy. See the explicit qualification results for any blocked or refused alternative.

To verify the external control's indexed reads, run seekable_index_proof.py on the fixture directory. It reconstructs the footer and cumulative compressed/plain offsets, then extracts ranges across frame boundaries using only selected frames. This is an independent portable framing reproduction, not a ZeroS3 engine format change.

To verify the extra mixed-frame control, use special_fixture.py and set LR29_HOLDOUT=mix-frames with LR29_FIXTURES pointing to the generated directory. The generator only concatenates verified frames and a standard skippable metadata segment, which tests restart across mode and frame boundaries without altering any original frame bytes.

For the modular candidate, apply ring-direct-df38.patch to raw DF38 instead of the MA40 composition. Run the direct differential harness (direct_dp.sh with the source staged in variants/ring-direct and native_test.go present). The direct lane independently matches the composed baseline's trace and output receipts; measured allocations and signed qualification remain attached to the exact composed source.
