#!/usr/bin/env bash
set -euo pipefail
g='^Test(MA21|Range_|P2_(RangeReadsMatchReferenceOnEveryLayout|ChunkCacheBoundedAndScanResistant|PipeReaderCloseSemantics|PipeliningIsAdaptiveToActiveStreams|ChunkCacheAdmissionAdaptsToTheWorkingSet|ReadsDuringWritesSealsAndOverwrites)|PackRun_(RangesMatchOrdinaryReads|RangeFetchesOnlyNeededChunks|ConcurrentReadersAndHTTP)|DF22Remote(OffloadReadRecallCollect|MultipartAndCredentials|RetireThroughGC)|DF23(RemoteSpanRaw|NativeRemoteSpans)|FB08Native(NamespaceThousandObjects|NegotiationFallsBackToOldPeer|ResumeWaitsForMatchingStream|WireSelection)|SyncNegotiate_(BatchSizeBoundary|MultiBatchViaClient))'
case "$1" in
    print) printf '%s\n' "$g" ;;
    *) "$1" -test.v -test.timeout=5m -test.run "$g" ;;
esac
