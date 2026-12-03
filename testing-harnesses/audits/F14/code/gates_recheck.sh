#!/usr/bin/env bash
# F14: recheck F11 gate findings at a pinned worktree. Usage: gates_recheck.sh <worktree>
set -u; cd "$1" || exit 2
echo "source $(git rev-parse --short HEAD); $(go version)"
echo "## gofmt -l ."; gofmt -l . ; echo "(end gofmt)"
echo "## go vet -tags 'b8bench b6bench b5locality b1rangeexperiment' ."; go vet -tags 'b8bench b6bench b5locality b1rangeexperiment' . 2>&1 | tail -1; echo "rc=${PIPESTATUS[0]}"
echo "## go vet -tags df15framing ."; go vet -tags df15framing . 2>&1 | tail -1; echo "rc=${PIPESTATUS[0]}"
echo "## go test -race -run TestFB08NativeWireSelection"; go test -race -count=1 -run 'TestFB08NativeWireSelection' . 2>&1 | grep -E 'did not improve|^(ok|FAIL|---)' | head -4
