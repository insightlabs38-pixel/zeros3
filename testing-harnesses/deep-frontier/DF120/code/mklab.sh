#!/bin/sh
# Build the DF120 lab test binary for an engine tree: mklab.sh <engine-worktree> <out-binary>
# The lab files are copied next to zeros3.go under the df120lab tag (never routine discovery).
# For a baseline tree without DF120 (no manifest repair), the scoped prototype's manifest step is disabled.
set -e
here=${LAB:-$(cd "$(dirname "$0")" && pwd)}
cp "$here/zeros3_df120lab_test.go.txt" "$1/zeros3_df120lab_test.go"
cp "$here/zeros3_df120rep_test.go.txt" "$1/zeros3_df120rep_test.go"
if ! grep -q 'func (s \*Store) repairManifestsFromPeer' "$1/zeros3.go"; then
  sed -i -e 's/if len(rr.unreadManifests) > 0 {/if false {/' \
    -e 's/fixed, mfails := s.repairManifestsFromPeer(repairConfig{Peer: peer, Workers: workers}, rr.unreadManifests)/fixed, mfails := 0, []int(nil)/' \
    -e 's/ph.Bad += len(rr.unreadManifests)//' "$1/zeros3_df120rep_test.go"
fi
(cd "$1" && go test -tags df120lab -c -o "$2" .)
rm -f "$1/zeros3_df120lab_test.go" "$1/zeros3_df120rep_test.go"
