#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
# Root should invoke only once previous worker is absent. Preserve failed
# normal/compile receipts. Exact dependent checks gate all candidate runners.
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
# Older 3507/3513 failed; 3509/3510/3516/3523/3525/3534 depend on their superseding exact parents. Do not rerun old gates.
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel producer-update race-build race;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;if test -f "studies/$n/out/producer-update.exit" && ! grep -q qualify-independent-large-holdout-granular-resume-20261229.sh "$1";then echo "Inspect exact prefix $n before missing-stage resumption";return 0;fi;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 3696 recovery-support/run-3696-native-checked-xz-import-fix.sh
run 3697 recovery-support/run-3697-after-3546-meta-window-reference.sh
run 3520 recovery-support/run-3520-after-3461.sh
run 3522 recovery-support/run-3522-native-lzma2-ref.sh
run 3532 recovery-support/run-3532-native-sif.sh
run 3537 recovery-support/run-3537-after-3451.sh
run 3539 recovery-support/run-3539-native-squashfs.sh
run 3540 recovery-support/run-3540-native-android-sparse.sh

run 3541 recovery-support/run-3541-native-lzma2-ref.sh
run 3509 recovery-support/run-3509-after-3537.sh
run 3510 recovery-support/run-3510-after-3537.sh
run 3516 recovery-support/run-3516-after-3539.sh
run 3523 recovery-support/run-3523-after-3539.sh
run 3525 recovery-support/run-3525-after-3523-corrected.sh
run 3542 recovery-support/run-3542-nested-sif-reference.sh

run 3546 recovery-support/run-3546-native-nar.sh

run 3547 recovery-support/run-3547-native-nar-writer.sh

run 3548 recovery-support/run-3548-after-3540.sh

run 3549 recovery-support/run-3549-after-3546.sh

run 3552 recovery-support/run-3552-native-zstd-stream-ref.sh
run 3553 recovery-support/run-3553-native-narinfo.sh

run 3554 recovery-support/run-3554-after-3502.sh

run 3556 recovery-support/run-3556-after-3553.sh

run 3557 recovery-support/run-3557-nar-roundtrip-reference.sh
run 3558 recovery-support/run-3558-after-3553.sh

run 3560 recovery-support/run-3560-native-lzma2-stream-ref.sh

run 3562 recovery-support/run-3562-after-3553.sh
run 3564 recovery-support/run-3564-after-3553.sh

run 3568 recovery-support/run-3568-squash-cache-calibration.sh

run 3569 recovery-support/run-3569-native-nar-storage-reference.sh
run 3573 recovery-support/run-3573-native-zstd-stream.sh
run 3576 recovery-support/run-3576-xz-envelope-reference.sh
run 3578 recovery-support/run-3578-native-go-nar-lineage.sh
run 3579 recovery-support/run-3579-native-nix-closure-txn-ref.sh
run 3580 recovery-support/run-3580-native-wide-closure-tree-ref.sh
run 3583 recovery-support/run-3583-after-3540.sh
run 3584 recovery-support/run-3584-after-3502.sh
run 3589 recovery-support/run-3589-after-3546.sh
run 3591 recovery-support/run-3591-native-lzma2-workspace-ref.sh
run 3597 recovery-support/run-3597-native-checked-xz-stream.sh
run 3602 recovery-support/run-3602-after-3546-meta-window-ref.sh
run 3605 recovery-support/run-3605-after-3546-parser-scratch.sh
run 3609 recovery-support/run-3609-native-nar-repack-ref.sh
run 3611 recovery-support/run-3611-native-nar-chunk-reference.sh
run 3621 recovery-support/run-3621-after-3573-zstd-bound.sh
run 3623 recovery-support/run-3623-native-lr32-occupancy-ref.sh
run 3624 recovery-support/run-3624-native-lr32-digest-growth.sh
run 3625 recovery-support/run-3625-native-plan-segment-framing.sh
run 3626 recovery-support/run-3626-native-plan-cost-trace.sh
run 3627 recovery-support/run-3627-after-3525-xz-arch.sh
run 3629 recovery-support/run-3629-native-lr44-pack-reference.sh
run 3630 recovery-support/run-3630-native-lr44-compact-fallback.sh
run 3631 recovery-support/run-3631-native-legacy-translate-boundary.sh
run 3632 recovery-support/run-3632-native-lr44-preserve-legacy.sh
run 3633 recovery-support/run-3633-native-compiled-descriptor-reference.sh
run 3634 recovery-support/run-3634-native-compiled-root-descriptor.sh
run 3636 recovery-support/run-3636-native-bf16-fpe-byte-lane.sh
run 3637 recovery-support/run-3637-native-model-plane-shuffle.sh
run 3638 recovery-support/run-3638-native-lr51-physical-reference.sh
run 3639 recovery-support/run-3639-native-parquet-cold-admission.sh
run 3640 recovery-support/run-3640-native-parquet-ordered-spans.sh
run 3641 recovery-support/run-3641-native-parquet-fresh-metadata-reuse.sh
run 3642 recovery-support/run-3642-after-3632-3634-compact-descriptor.sh
run 3643 recovery-support/run-3643-native-parquet-header-scratch.sh
run 3645 recovery-support/run-3645-native-model-plane-child-holdout.sh
run 3646 recovery-support/run-3646-after-3636-lr51-physical-reference.sh
run 3644 recovery-support/run-3644-native-clr-private-key-spool.sh
run 3647 recovery-support/run-3647-native-parquet-ordered-gzip-fallback.sh
run 3648 recovery-support/run-3648-native-parquet-fresh-metadata-gzip-fallback.sh
run 3649 recovery-support/run-3649-native-repeat-fill-dag-reference.sh
run 3650 recovery-support/run-3650-native-parquet-gzip-page-reference.sh
run 3651 recovery-support/run-3651-native-volume-unique-full-closure.sh
run 3653 recovery-support/run-3653-native-volume-uniform-extents.sh
run 3656 recovery-support/run-3656-after-3548-native-mixed-graft-reference.sh
run 3658 recovery-support/run-3658-native-volume-mixed-state-summary.sh
run 3660 recovery-support/run-3660-native-volume-repeated-pair-diff.sh
run 3661 recovery-support/run-3661-native-volume-whole-clone-graft.sh
run 3666 recovery-support/run-3666-native-parquet-encoding-arena.sh
run 3669 recovery-support/run-3669-native-parquet-gzip-pack-reference.sh
run 3670 recovery-support/run-3670-native-wide-parquet-generic-reference.sh
run 3671 recovery-support/run-3671-after-3651-full-capture-closure.sh
run 3672 recovery-support/run-3672-native-repeat-volume-archive-reference.sh
run 3673 recovery-support/run-3673-native-volume-adjacent-repeat-read.sh
run 3674 recovery-support/run-3674-historical-alp-physical-reference.sh
run 3675 recovery-support/run-3675-after-3548-3651-giant-volume-lifecycle.sh
run 3677 recovery-support/run-3677-native-volume-mixed-state-deeper-admission.sh
run 3676 recovery-support/run-3676-after-3548-native-sparse-fill-graft.sh
run 3743 recovery-support/run-3743-after-3548-native-sparse-fill-graft-oracle.sh
run 3685 recovery-support/run-3685-after-3651-native-delta-pair-closure.sh
run 3687 recovery-support/run-3687-after-3564-3546-canonical-nix-ca.sh
run 3689 recovery-support/run-3689-after-3546-native-nar-git-identity.sh
run 3690 recovery-support/run-3690-after-3583-native-periodic-sparse-reference.sh
run 3692 recovery-support/run-3692-after-3584-native-fsverity-runs.sh
run 3694 recovery-support/run-3694-native-scheduler-attribution-reference.sh
# 3695 held: original MA18-02 already independently accepted planner #257/1322, source-lookup shortcut held by 1318. Do not repeat same 1024-pack qualification; preserve draft only.
run 3702 recovery-support/run-3702-after-3525-native-legacy-bcj.sh
run 3706 recovery-support/run-3706-after-3702-native-xz-multileading.sh
run 3707 recovery-support/run-3707-native-nix-zstd-transport.sh
run 3708 recovery-support/run-3708-native-journal-tail-stream.sh
run 3709 recovery-support/run-3709-native-group-growth-reference.sh
run 3710 recovery-support/run-3710-native-reachability-hint-reference.sh
# 3712 unexecuted reference superseded by 3715 (same actual panel + adaptive order).
run 3715 recovery-support/run-3715-native-placement-adaptive-reference.sh
run 3718 recovery-support/run-3718-native-workspace-physical-closure-reference.sh

run 3721 recovery-support/run-3721-native-nix-xz-transport.sh

run 3722 recovery-support/run-3722-after-3546-native-nar-meta-window.sh

run 3723 recovery-support/run-3723-native-volume-repeated-pair-deeper.sh

run 3726 recovery-support/run-3726-after-3661-native-relative-clone.sh

# 3729 unexecuted 32-credit draft superseded by 3732 actual wider heldout, preserve original evidence.
run 3732 recovery-support/run-3732-native-parquet-footer-credit.sh
run 3730 recovery-support/run-3730-native-parquet-gzip-pack-reference.sh

run 3741 recovery-support/run-3741-exact-reference-compile-reuse.sh
run 3734 recovery-support/run-3734-native-periodic-archive-summary-reference.sh

run 3736 recovery-support/run-3736-native-legacy-repeat-archive-fixture.sh
run 3735 recovery-support/run-3735-native-volume-repeat-archive.sh
run 3792 recovery-support/run-3792-native-repeat-archive-reader-oracle-correction.sh

run 3737 recovery-support/run-3737-after-3673-balanced-repeat-reference.sh

run 3738 recovery-support/run-3807-native-giant-volume-archive-receipt.sh

run 3739 recovery-support/run-3739-historical-alp-marginal-pack-reference.sh
run 3793 recovery-support/run-3793-historical-alp-transitive-closure-reference.sh
run 3763 recovery-support/run-3763-exact-reference-shared-compile.sh
run 3745 recovery-support/run-3745-native-puffer-index-snapshots.sh
run 3746 recovery-support/run-3746-after-3583-native-periodic-sparse-oracle.sh
run 3747 recovery-support/run-3747-native-sqlite-wal-capture-reference.sh
run 3748 recovery-support/run-3748-after-3584-native-fsverity-window.sh
run 3750 recovery-support/run-3750-native-scheduler-wake-envelope-reference.sh
run 3752 recovery-support/run-3752-native-mumbling-bitmap-reference.sh
run 3755 recovery-support/run-3755-native-v4-shaped-manifest-reference.sh
run 3759 recovery-support/run-3759-native-sequential-manifest-reference.sh
run 3762 recovery-support/run-3762-native-checkpoint-page-coalesce-reference.sh
run 3764 recovery-support/run-3764-native-wholly-dirty-read.sh
run 3765 recovery-support/run-3765-native-actual-transaction-group-growth.sh
run 3766 recovery-support/run-3766-native-reachability-verdict-admission.sh
run 3767 recovery-support/run-3767-native-protection-helper-attribution.sh
run 3768 recovery-support/run-3768-native-workset-possession-reference.sh
run 3804 recovery-support/run-3804-native-workset-possession-relative-path-oracle.sh
run 3770 recovery-support/run-3770-after-3708-native-sparse-quarantine.sh

run 3771 recovery-support/run-3771-after-3696-native-streaming-xz-leads.sh

run 3774 recovery-support/run-3816-native-filtered-nix-composition-reference.sh

run 3775 recovery-support/run-3775-after-3696-native-xz-concat.sh

run 3777 recovery-support/run-3777-after-3771-native-xz-x86-stream.sh

run 3801 recovery-support/run-3801-exact-unchanged-native-reference-compile-reuse.sh
run 3779 recovery-support/run-3779-native-checkpoint-parity-capture-reference.sh

run 3782 recovery-support/run-3782-native-checkpoint-closure-reference.sh

run 3786 recovery-support/run-3786-native-selected-descendant-reference.sh

run 3790 recovery-support/run-3790-native-volume-history-reference.sh

run 3791 recovery-support/run-3791-after-3732-native-parquet-page-directory-reference.sh

run 3795 recovery-support/run-3795-native-mumbling-manifest-api.sh

run 3796 recovery-support/run-3796-after-3583-native-periodic-sparse-export.sh

run 3798 recovery-support/run-3798-native-gated-scheduler-wake-reference.sh

run 3832 recovery-support/run-3832-native-dirty-read-attribution-helper-correction.sh

run 3802 recovery-support/run-3802-native-journal-group-scratch-growth.sh

run 3838 recovery-support/run-3838-native-protection-domain-oracle-correction.sh

run 3809 recovery-support/run-3809-native-alp-pareto.sh

run 3820 recovery-support/run-3820-exact-owner-workset-repeat-compile.sh
run 3812 recovery-support/run-3812-native-workset-subtree-reference.sh

run 3814 recovery-support/run-3814-after-3771-native-streaming-arch.sh

run 3815 recovery-support/run-3815-native-homogeneous-repeat-reference.sh

run 3817 recovery-support/run-3817-native-nix-concatenated-reference.sh

run 3819 recovery-support/run-3819-after-3775-native-xz-grouped-plan.sh

run 3821 recovery-support/run-3821-native-wide-remove-reference.sh

run 3824 recovery-support/run-3824-after-3775-native-xz-compact-plan.sh

run 3825 recovery-support/run-3825-native-parquet-physical-stream-reference.sh

run 3826 recovery-support/run-3826-after-3795-native-mumbling-rank-select.sh

run 3827 recovery-support/run-3827-after-3795-native-mumbling-combined.sh

run 3829 recovery-support/run-3829-after-3795-native-mumbling-adaptive-offsets.sh

run 3830 recovery-support/run-3830-after-3795-native-mumbling-encode.sh

run 3833 recovery-support/run-3833-after-3830-native-mumbling-builder.sh

run 3834 recovery-support/run-3834-native-stable-domain-placement-reference.sh

run 3839 recovery-support/run-3839-native-parquet-incremental-proof-reference.sh

run 3840 recovery-support/run-3840-native-bounded-ordinary-proof-reference.sh

run 3843 recovery-support/run-3843-native-paged-recursive-removal.sh

run 3845 recovery-support/run-3845-native-alp-restartable-control.sh

run 3847 recovery-support/run-3847-native-direct-workset-reference.sh

run 3853 recovery-support/run-3853-after-3824-native-benefit-gated-xz-metadata.sh

run 3857 recovery-support/run-3857-after-3829-native-mumbling-relative-wide.sh

run 3859 recovery-support/run-3859-native-region-compact-posting-spans.sh

run 3860 recovery-support/run-3860-after-3838-native-stable-domain-identity.sh

run 3861 recovery-support/run-3861-native-final-extent-page-reference.sh

run 3863 recovery-support/run-3863-native-alp-hybrid-restartable-reference.sh

run 3864 recovery-support/run-3864-native-selected-tree-projection.sh

run 3865 recovery-support/run-3865-after-3824-native-benefit-gated-xz-compile-correction.sh

run 3868 recovery-support/run-3868-root-proof-shared-reference.sh

run 3866 recovery-support/run-3866-native-batched-root-proof-reference.sh

run 3867 recovery-support/run-3867-native-cross-generation-proof-reference.sh

run 3875 recovery-support/run-3875-native-selected-tree-projection-build-correction.sh

run 3878 recovery-support/run-3878-temporal-native-shared-reference.sh

run 3871 recovery-support/run-3871-native-temporal-locator-reference.sh

run 3877 recovery-support/run-3877-native-merge-history-witness-reference.sh

run 3874 recovery-support/run-3874-native-final-extent-page-correction.sh

run 3876 recovery-support/run-3876-native-alp-real-column-range-reference.sh

run 3879 recovery-support/run-3879-native-explicit-filetree-range-proof.sh

run 3881 recovery-support/run-3881-after-3875-native-recursive-projection.sh

run 3882 recovery-support/run-3882-after-3843-native-extent-delete-page.sh

# 3883 joins same exact #814 source shared runner3892 below.

# 3892 retained compile failure unused bytes import; corrected test-only build below.

# 3888 initial draft superseded by 3890 strict superset, no duplicate qualification.
run 3884 recovery-support/run-3884-native-path-history-hint-reference.sh

run 3893 recovery-support/run-3893-after-3879-shared-proof-reference-build-fix.sh

run 3894 recovery-support/run-3894-native-explicit-volume-proof.sh

run 3895 recovery-support/run-3895-native-exact-entry-path-history-reference.sh

run 3897 recovery-support/run-3897-after-3879-native-streaming-proof-batches.sh

run 3898 recovery-support/run-3898-after-3879-native-historical-arrow-footer-reference.sh

run 3899 recovery-support/run-3899-native-exact-first-parent-path-history.sh

run 3900 recovery-support/run-3900-native-wide-path-history-postings-reference.sh

run 3901 recovery-support/run-3901-after-3894-native-volume-proof-cli.sh

run 3902 recovery-support/run-3902-native-identity-alias-history-reference.sh

run 3903 recovery-support/run-3903-after-3879-native-bounded-proof-transport.sh

run 3904 recovery-support/run-3904-after-3894-native-gpt-metadata-proof-reference.sh

run 3905 recovery-support/run-3905-after-3899-native-inverted-path-history.sh

run 3906 recovery-support/run-3906-after-3897-native-proof-closure-collection.sh

run 3907 recovery-support/run-3907-after-3894-native-volume-proof-state.sh

run 3908 recovery-support/run-3908-after-3897-native-filetree-metadata-proof-reference.sh







bash recovery-support/run-3910-3920-shared-reference-compile.sh || echo "Shared references incomplete; inspect exact receipts"

run 3921 recovery-support/run-3921-after-3897-native-metadata-proof.sh

run 3922 recovery-support/run-3922-native-parquet-cdc-compaction-reference.sh

run 3923 recovery-support/run-3923-after-3903-native-proof-cache-reference.sh

run 3924 recovery-support/run-3924-native-inode-alias-history.sh

run 3925 recovery-support/run-3925-after-3879-native-tree-proof-cli.sh

run 3926 recovery-support/run-3926-native-parquet-fair-repack-reference.sh

run 3927 recovery-support/run-3927-after-3903-native-proof-cache.sh

run 3928 recovery-support/run-3928-after-3921-native-metadata-proof-cli.sh

run 3930 recovery-support/run-3930-native-parquet-rowgroups-reference.sh

run 3931 recovery-support/run-3931-native-host-allocated-import.sh

run 3934 recovery-support/run-3934-after-3903-native-historical-proof-cache-reference.sh

run 3936 recovery-support/run-3936-after-3924-native-alias-history-cli.sh

run 3937 recovery-support/run-3937-after-3927-native-proof-cache-direct-validation.sh

run 3938 recovery-support/run-3938-after-3905-native-path-history-cli.sh

run 3940 recovery-support/run-3940-after-3927-native-same-tree-proof-cache-retarget.sh

run 3941 recovery-support/run-3941-after-3931-native-allocated-host-cli.sh

run 3945 recovery-support/run-3945-native-parquet-cross-writer-reference.sh

run 3948 recovery-support/run-3948-after-3163-native-noaa-alp-reference.sh

run 3951 recovery-support/run-3951-native-small-chunk-physical-reference.sh


# 3953 superseded before execution by latest exact #662 dependency.
run 3955 recovery-support/run-3955-after-3199-native-compressed-alp-batch.sh

run 3956 recovery-support/run-3956-native-host-rollback-capture-reference.sh

run 3958 recovery-support/run-3958-native-direct-root-pack-reference.sh

run 3959 recovery-support/run-3959-after-3955-native-alp-multipage-selection.sh

run 3964 recovery-support/run-3964-after-3955-native-alp-multipage-selection.sh
run 3962 recovery-support/run-3962-native-host-rollback-receipt.sh

run 3963 recovery-support/run-3963-native-direct-indexed-packs.sh

run 3965 recovery-support/run-3965-native-mixed-direct-pack-reference.sh

run 3970 recovery-support/run-3970-after-3963-native-mixed-indexed-reference.sh
run 3966 recovery-support/run-3966-native-cross-store-profile-reference.sh

run 3967 recovery-support/run-3967-after-3964-native-alp-column-selection.sh

run 3968 recovery-support/run-3968-native-detached-anchor-reference.sh

run 3969 recovery-support/run-3969-native-host-rollback-receipt.sh

run 3971 recovery-support/run-3971-native-direct-pack-cover-reference.sh

run 3973 recovery-support/run-3973-native-cross-history-candidate-reference.sh

run 3976 recovery-support/run-3976-native-release-root-reuse-reference.sh

run 3979 recovery-support/run-3979-after-3967-native-alp-selection-cli.sh
run 3980 recovery-support/run-3980-native-host-rollback-receipt.sh

run 3981 recovery-support/run-3981-after-2459-native-pressure-detach-anchor.sh

run 3982 recovery-support/run-3982-native-cross-history-candidate-reference.sh

run 3983 recovery-support/run-3983-native-held-root-plan.sh

run 3984 recovery-support/run-3984-native-release-shared-nodes-reference.sh

run 3989 recovery-support/run-3989-native-release-closure-classes-reference.sh

run 3997 recovery-support/run-3997-native-orc-physical-directory.sh

run 4001 recovery-support/run-4001-after-3983-held-root-plan-cli.sh

run 4005 recovery-support/run-4005-corrected-orc-directory-fixture.sh
run 4002 recovery-support/run-4002-native-orc-float-seek-reference.sh

run 4004 recovery-support/run-4004-native-orc-declared-cut-reference.sh

run 4010 recovery-support/run-4010-native-orc-stripe-compose-reference.sh

run 4013 recovery-support/run-4013-after-4005-native-orc-java-snappy.sh

run 4015 recovery-support/run-4015-after-4005-native-orc-float-group.sh

run 4016 recovery-support/run-4016-after-4005-native-orc-source-only-compose.sh

run 4017 recovery-support/run-4017-after-4013-native-orc-directory-cli.sh

run 4021 recovery-support/run-4021-after-4005-corrected-orc-compose.sh
run 4019 recovery-support/run-4019-after-4015-native-orc-snappy-float.sh
run 4020 recovery-support/run-4020-after-4015-native-orc-float-cli.sh

run 4029 recovery-support/run-4029-after-4021-native-mixed-orc-compose.sh

run 4032 recovery-support/run-4032-after-4015-corrected-snappy-float.sh

run 4034 recovery-support/run-4034-native-projection-scope-churn-reference.sh


run 4041 recovery-support/run-4041-after-4005-native-orc-calendar.sh

run 4042 recovery-support/run-4042-after-4029-native-java-orc-compose.sh

run 4043 recovery-support/run-4043-native-projection-cache-churn-reference.sh

run 4044 recovery-support/run-4044-native-sparse-projection-build.sh


run 4051 recovery-support/run-4051-after-4032-native-cross-producer-lz4.sh

run 4059 recovery-support/run-4059-native-normalized-orc-reference.sh

run 4063 recovery-support/run-4063-after-4044-native-sparse-build-holdout.sh

run 4062 recovery-support/run-4062-native-orc-lz4-predictor-reference.sh
