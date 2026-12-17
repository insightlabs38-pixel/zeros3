# Call after the dedicated compiler cache reclaim, while both native locks are
# held and before building. Only archive exact completed older test binaries.
native_build_room() {
    local target="${1:-760}" avail scratch stage
    avail="$(df -m . | awk 'NR==2{print $4}')"
    scratch="$(df -m /tmp | awk 'NR==2{print $4}')"
    if (( avail >= target || avail < 60 || scratch < 120 )); then return 0; fi
    for stage in ma4760 ma4764 ma4768 ma4774 ma4780 ma4782 ma4846 ma4848 ma4858 ma4866 ma4868 ma4874 ma4878 ma4880 ma4882 ma4884 ma4886 ma4888 ma4890 ma4892 ma4894 ma4898 ma4908 ma4912 ma4910; do
        [[ -f "$stage/run.exit" ]] && grep -qx 0 "$stage/run.exit" || continue
        if ! python3 run-tools/pack-completed-test-binaries.py "$stage"; then
            printf 'Capacity archive retained originals for %s\n' "$stage" >&2
        fi
        avail="$(df -m . | awk 'NR==2{print $4}')"
        if (( avail >= target )); then break; fi
    done
    if (( avail < target )) && [[ -f ma4910/accepted-phases.json ]] && grep -qx 0 ma4910/run.exit; then
        if ! python3 run-tools/pack-completed-test-binaries.py --lane linux-amd64 --lane linux-arm64 ma4910; then
            printf 'Capacity archive retained remaining cross-build originals
' >&2
        fi
        avail="$(df -m . | awk 'NR==2{print $4}')"
    fi
    printf 'Native ext4 capacity before build: %s MiB\n' "$avail" >&2
}
