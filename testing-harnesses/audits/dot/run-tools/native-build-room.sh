# Call after dedicated compiler-cache reclaim, while serial native locks
# are held and before running a pressure-prone phase.
native_build_room() {
    local target="${1:-760}" avail scratch stage lane a b
    avail="$(df -m . | awk 'NR==2{print $4}')"
    scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
    if (( scratch < 620 )) && [[ -f run-tools/pack-checked-test-scratch.py ]]; then
        for lane in race focus; do
            if ! python3 run-tools/pack-checked-test-scratch.py --lane "$lane"; then
                printf 'Scratch archive retained original %s executable on mismatch\n' "$lane" >&2
            fi
            scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
            if (( scratch >= 620 )); then break; fi
        done
    fi
    if (( scratch >= 180 && scratch < 480 )) &&
       [[ -f run-tools/pack-closed-go-scratch.py ]]; then
        for lane in build small; do
            if [[ "$lane" == build ]]; then
                [[ -d /tmp/zs-cross-reader.VQF8za/go-build2880852467 ]] || continue
            else
                [[ -d /tmp/zs-cross-reader.VQF8za/small ]] || continue
            fi
            if ! python3 run-tools/pack-closed-go-scratch.py --tree "$lane"; then
                printf 'Closed scratch archive preserved original on mismatch: %s\n' "$lane" >&2
            fi
            scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
            if (( scratch >= 480 )); then break; fi
        done
    fi
    if (( scratch >= 125 && scratch < 540 )) &&
       [[ -f run-tools/pack-sealed-cross-2305.py ]]; then
        local set marker
        for set in 2305 2219 2208; do
            case "$set" in
                2305) marker=/tmp/zeros3-sealed-2305.xLBmYT/ma4452-amd64 ;;
                2219) marker=/tmp/zeros3-sealed-2219.U7j8uY/ma4422-amd64 ;;
                2208) marker=/tmp/zeros3-sealed-2208.OrtEcW/ma4390-amd64 ;;
            esac
            [[ -x "$marker" ]] || continue
            if ! python3 run-tools/pack-sealed-cross-2305.py --set "$set"; then
                printf 'Old cross-build archive retained binaries on mismatch (%s)\n' "$set" >&2
            fi
            scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
            if (( scratch >= 600 )); then break; fi
        done
    fi
    if (( scratch >= 125 && scratch < 530 )) &&
       [[ -f run-tools/pack-checked-cross-scratch.py ]]; then
        if ! python3 run-tools/pack-checked-cross-scratch.py; then
            printf 'Checked scratch cross archive kept original after failed verification\n' >&2
        fi
        scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
    fi
    if (( scratch >= 190 && scratch < 430 )) &&
       [[ -d /tmp/zs-vx-vendor && -d /tmp/zs-vx-wheels &&
          -f run-tools/pack-closed-go-scratch.py ]]; then
        if ! python3 run-tools/pack-closed-go-scratch.py --tree vendor; then
            printf 'Inactive vendor archive kept originals after failed verification\n' >&2
        fi
        scratch="$(df -m /tmp | awk 'NR==2 {print $4}')"
    fi
    if (( avail >= target || avail < 60 || scratch < 120 )); then return 0; fi

    if (( avail >= 75 && avail < 300 )) && [[ -f run-tools/pack-closed-panel-binaries.py &&
       ! -e run-tools/closed-ma2498-2526.test.archive.json ]]; then
        for stage in ma2498 ma2526; do
            if [[ -f "run-tools/closed-$stage.test.archive.json" ]]; then continue; fi
            if [[ "$stage" == ma2498 && ! -x "$stage/tmp/zeros3.test" ]];then continue;fi
            if [[ "$stage" == ma2526 && (! -x "$stage/tmp/baseline.test" || ! -x "$stage/tmp/candidate.test") ]];then continue;fi
            if ! python3 run-tools/pack-closed-panel-binaries.py --set "history-$stage"; then
                printf 'Historical panel archive preserved originals on failed verification\n' >&2
            fi
            avail="$(df -m . | awk 'NR==2 {print $4}')"
        done
    fi
    for stage in ma4760 ma4764 ma4768 ma4774 ma4780 ma4782 ma4846 ma4848 ma4858 ma4866 ma4868 ma4874 ma4878 ma4880 ma4882 ma4884 ma4886 ma4888 ma4890 ma4892 ma4894 ma4898 ma4908 ma4912 ma4914 ma4916 ma4918 ma4920 ma4924 ma4926 ma4928 ma4930 ma4934 ma4936 ma4942 ma4944 ma4948 ma4950 ma4954 ma4956 ma4960 ma4962 ma4964 ma4910 ma4982; do
        [[ -f "$stage/run.exit" ]] && grep -qx 0 "$stage/run.exit" || continue
        for lane in focus race; do
            a="$stage/tmp/owner-$lane.test"; b="$stage/tmp/$lane.test"
            # No native original means nothing to reclaim. Rehydration still
            # verifies the entire archive using the existing explicit tool.
            if [[ ( -f "$a" && ! -L "$a" ) || ( -f "$b" && ! -L "$b" ) ]]; then
                if ! python3 run-tools/pack-completed-test-binaries.py --lane "$lane" "$stage"; then
                    printf 'Capacity archive retained originals for %s %s\n' "$stage" "$lane" >&2
                fi
                avail="$(df -m . | awk 'NR==2{print $4}')"
            fi
            if (( avail >= target )); then break 2; fi
        done
    done
    for stage in ma4848 ma4858 ma4866 ma4868 ma4874 ma4910 ma4934 ma4982 ma4996 ma5000 ma5016 ma5038; do
        if (( avail >= target )); then break; fi
        [[ -f "$stage/accepted-phases.json" ]] && grep -qx 0 "$stage/run.exit" || continue
        for lane in linux-amd64 linux-arm64; do
            a="$stage/tmp/build-${lane#linux-}"
            if [[ -f "$a" && ! -L "$a" ]]; then
                if ! python3 run-tools/pack-completed-test-binaries.py --lane "$lane" "$stage"; then
                    printf 'Capacity archive retained %s %s original\n' "$stage" "$lane" >&2
                fi
                avail="$(df -m . | awk 'NR==2{print $4}')"
            fi
            if (( avail >= target )); then break; fi
        done
    done
    for stage in lr1188 lr1190 lr1194 lr1196 lr1198; do
        if (( avail >= target )); then break; fi
        a="$stage/tmp/probe.test"
        if [[ -f "$a" && ! -L "$a" && -f "$stage/run.exit" ]] && grep -qx 0 "$stage/run.exit"; then
            if ! python3 run-tools/pack-completed-test-binaries.py --lane probe "$stage"; then
                printf 'Capacity archive retained %s probe original\n' "$stage" >&2
            fi
            avail="$(df -m . | awk 'NR==2{print $4}')"
        fi
    done
    if (( avail < target )) && [[ -f run-tools/pack-closed-stamp-precursors.py ]]; then
        if ! python3 run-tools/pack-closed-stamp-precursors.py --min-free "$((target << 20))"; then
            printf 'Capacity archive retained the nonmatching precursor original\n' >&2
        fi
        avail="$(df -m . | awk 'NR==2{print $4}')"
    fi
    if (( avail < target && avail >= 65 )) && [[ -f run-tools/pack-closed-engines.py ]]; then
        # A small bounded set of prior even-owner stages. Never archive the
        # active owner input or today's test subject; exact patches and
        # accepted production stamps are prerequisites of this helper.
        for stage in ma4750 ma4760 ma4772 ma4778 ma4786 ma4794 ma4800 ma4810 ma4818 ma4822 ma4828 ma4846 ma4848 ma4858 ma4866 ma4868 ma4874 ma4880 ma4886 ma4894 ma4896 ma4900 ma4910 ma4934; do
            if (( avail >= target )); then break; fi
            if [[ ! -f "$stage/src/zeros3.go" || ! -f "$stage/run.exit" ]]; then continue; fi
            if ! python3 run-tools/pack-closed-engines.py "$stage"; then
                printf 'Closed engine archive retained source after failed verification: %s\n' "$stage" >&2
            fi
            avail="$(df -m . | awk 'NR==2 {print $4}')"
        done
    fi
    if (( scratch < 400 && avail >= 245 )) && [[ -f run-tools/rehome-closed-cross-archives.py ]]; then
        if ! python3 run-tools/rehome-closed-cross-archives.py; then
            printf 'Cross archive placement preserved original on failed verification\n' >&2
        fi
        avail="$(df -m . | awk 'NR==2{print $4}')"
    fi
    printf 'Native ext4 capacity before build: %s MiB\n' "$avail" >&2
}
