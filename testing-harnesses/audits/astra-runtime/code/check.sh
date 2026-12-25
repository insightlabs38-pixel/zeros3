#!/bin/bash
# Run only the explicitly listed checks. Pass a compiled test binary and a mode.
set -eu
bin=$1
case "$2" in
 unify) sel='^(TestAstraSpareAdmission|TestAstraOutputCredit|TestAstraServedOutput|TestDF134Spans|TestDF134SpanAdmission|TestDF134PurgePoints|TestDF125OverlappedReads)$'; n=7;;
 unify-retired) sel='^(TestAstraServedOutput|TestDF42ServedReadsExact)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 unify-race) sel='^(TestAstraOutputCredit|TestAstraSpareAdmission|TestAstraServedOutput|TestDF125OverlappedReads)$'; n=4; export ZEROS3_G1_RETIRE_ALL=1;;
 turn) sel='^(TestAstraSharedOffers|TestAstraDispatchTransition|TestAstraPipeBudget|TestAstraRunFlight|TestAstraWindowContention|TestAstraNestedDestinations|TestDF125OverlappedReads|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=8;;
 turn-retired) sel='^(TestAstraDispatchTransition|TestAstraPieceSteps|TestDF42ServedReadsExact)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 turn-race) sel='^(TestAstraSharedOffers|TestAstraDispatchTransition|TestDF125OverlappedReads|TestP2_PipeReaderCloseSemantics)$'; n=4;;
 fused) sel='^(TestAstraFusedPins|TestAstraPieceSteps|TestDF106RawFramesCorruptPiece|TestDF127ServedLongReads|TestDF127SparseUnits|TestAstraLiteralPieces)$'; n=6;;
 fused-retired) sel='^(TestAstraFusedPins|TestDF42ServedReadsExact|TestDF125OverlappedReads)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 fused-race) sel='^(TestAstraFusedPins|TestAstraPieceSteps|TestDF125OverlappedReads)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 directory) sel='^(TestAstraVerifiedDirectory|TestAstraPieceSteps|TestDF42ServedReadsExact|TestDF106RawFramesCorruptPiece|TestDF127ServedLongReads|TestDF134PurgePoints)$'; n=6;;
 directory-retired) sel='^(TestAstraVerifiedDirectory|TestDF42ServedReadsExact)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 directory-race) sel='^(TestAstraVerifiedDirectory|TestDF125OverlappedReads|TestDF134PurgePoints)$'; n=3;;
 quota-fixture) sel='^TestAstraPackedReservation$'; n=1;;
 quota) sel='^(TestAstraPackedReservation|TestAstraRunPool|TestAstraPipeBudget|TestAstraRunFlight|TestAstraSerialWindow|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_RangeReadsMatchReferenceOnEveryLayout)$'; n=7;;
 quota-retired) sel='^(TestAstraPackedReservation|TestAstraPipeWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 quota-race) sel='^(TestAstraPackedReservation|TestAstraRunFlight|TestAstraWindowContention|TestP2_PipeReaderCloseSemantics)$'; n=4;;
 verified) sel='^(TestAstraSpareAdmission|TestAstraOutputCredit|TestAstraServedOutput|TestDF134SpanAdmission|TestDF134PurgePoints|TestDF125OverlappedReads)$'; n=6;;
 verified-retired) sel='^(TestAstraServedOutput|TestDF42ServedReadsExact)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 verified-race) sel='^(TestAstraOutputCredit|TestAstraSpareAdmission|TestAstraServedOutput|TestDF125OverlappedReads)$'; n=4; export ZEROS3_G1_RETIRE_ALL=1;;
 routed) sel='^(TestAstraNestedDestinations|TestAstraWindowContention|TestAstraPieceSteps|TestDF127ServedLongReads|TestDF106RawFramesCorruptPiece)$'; n=5;;
 routed-retired) sel='^(TestDF42ServedReadsExact|TestAstraNestedDestinations)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 routed-race) sel='^(TestAstraNestedDestinations|TestAstraWindowContention|TestDF125OverlappedReads|TestAstraScratchLifetime)$'; n=4;;
 output) sel='^(TestAstraOutputCredit|TestDF134SpanAdmission|TestDF134PurgePoints|TestAstraWindowCredits|TestDF125OverlappedReads)$'; n=5;;
 output-retired) sel='^(TestAstraServedOutput|TestDF42ServedReadsExact|TestAstraLiteralPieces)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 output-fixture) sel="^TestAstraServedOutput$"; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 output-race) sel='^(TestAstraOutputCredit|TestAstraServedOutput|TestDF125OverlappedReads)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 project) sel='^(TestAstraNestedDestinations|TestAstraPieceSteps|TestAstraLongScratch|TestDF127ServedLongReads|TestDF127SparseUnits|TestDF106RawFramesCorruptPiece|TestDF125OverlappedReads)$'; n=7;;
 project-retired) sel='^(TestAstraNestedDestinations|TestDF42ServedReadsExact|TestAstraLiteralPieces)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 project-race) sel='^(TestAstraNestedDestinations|TestDF125OverlappedReads|TestAstraScratchLifetime)$'; n=3;;
 bridge) sel='^(TestAstraCheckedGaps|TestAstraServedGaps|TestAstraRepeatedEdges|TestAstraInteriorSpans|TestAstraPieceSteps|TestDF134Spans|TestDF134SpanAdmission|TestDF134PurgePoints|TestDF106RawFramesCorruptPiece)$'; n=9;;
 bridge-retired) sel='^(TestAstraCheckedGaps|TestDF42ServedReadsExact|TestDF125OverlappedReads)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 bridge-race) sel='^(TestAstraCheckedGaps|TestAstraServedGaps|TestDF125OverlappedReads)$'; n=3;;
 combined-race) sel='^(TestAstraRunFlight|TestAstraWindowContention|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=4;;
 combined) sel='^(TestAstraRunFlight|TestAstraWindowCredits|TestPackRun_HTTPCorruptionNeverReachesClient|TestPackRun_BadPackStopsFurtherRuns|TestP2_PipeliningIsAdaptiveToActiveStreams|TestDF125OverlappedReads)$'; n=6;;
 combined-retired) sel='^(TestAstraRunFlight|TestDF42ServedReadsExact)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 interest) sel='^(TestAstraRunFlight|TestAstraPipeBudget|TestAstraSerialWindow|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeReaderCloseSemantics|TestDF23RemoteSpanBlocked)$'; n=7;;
 interest-retired) sel='^(TestAstraRunFlight|TestAstraPipeBudget)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 interest-race) sel='^(TestAstraRunFlight|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=3;;
 runshare) sel='^(TestAstraRunFlight|TestAstraPipeBudget|TestAstraSerialWindow|TestPackRun_HTTPCorruptionNeverReachesClient|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeReaderCloseSemantics|TestDF23RemoteSpanBlocked|TestPackRun_BadPackStopsFurtherRuns)$'; n=9;;
 runshare-retired) sel='^(TestAstraRunFlight|TestAstraPipeBudget)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 runshare-race) sel='^(TestAstraRunFlight|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=3;;
 credit) sel='^(TestAstraWindowContention|TestAstraWindowCredits|TestAstraLongScratch|TestAstraScratchLifetime|TestDF125OverlappedReads|TestDF127ServedLongReads|TestDF127SparseUnits|TestAstraPieceSteps)$'; n=8;;
 credit-retired) sel='^(TestDF125OverlappedReads|TestDF42ServedReadsExact|TestAstraLiteralPieces)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 credit-race) sel='^(TestAstraWindowContention|TestAstraWindowCredits|TestDF127ServedLongReads|TestDF125OverlappedReads)$'; n=4;;
 independent) sel='^(TestAstraPieceSteps|TestAstraFrameRun|TestDF106RawFramesMalformed|TestDF106RawFramesCorruptPiece|TestDF127ServedLongReads)$'; n=5;;
 independent-retired) sel='^(TestAstraPieceSteps|TestDF42ServedReadsExact)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 independent-race) sel='^(TestAstraPieceSteps|TestDF125OverlappedReads)$'; n=2;;
 serialbatch) sel='^(TestAstraRawBatch|TestAstraSerialWindow|TestPackRun_HTTPCorruptionNeverReachesClient|TestPackRun_ConcurrentReadersAndHTTP|TestPackRun_BadPackStopsFurtherRuns|TestP2_ChunkCacheNeverMasksCorruptionFromDiagnostics|TestDF23RemoteSpanBlocked)$'; n=7;;
 serialbatch-retired) sel='^(TestAstraRawBatch|TestAstraSerialWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 serialbatch-race) sel='^(TestAstraRawBatch|TestPackRun_ConcurrentReadersAndHTTP)$'; n=2;;
 response) sel='^(TestAstraResponseBatch|TestAstraPipeBudget|TestPackRun_HTTPCorruptionNeverReachesClient|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeReaderCloseSemantics|TestDF23RemoteSpanBlocked)$'; n=7;;
 response-retired) sel='^(TestAstraResponseBatch|TestAstraPipeBudget)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 response-race) sel='^(TestAstraResponseBatch|TestPackRun_ConcurrentReadersAndHTTP|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=3;;
 ghost) sel='^(TestAstraProgramHistory|TestDF42Admission|TestDF42Flight|TestDF42KeyIdentity|TestDF42ScanAdmission|TestDF42VerifyIgnoresProgramCache|TestDF42ServedReadsExact)$'; n=7;;
 ghost-retired) sel='^(TestAstraProgramHistory|TestAstraFrameRun)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 ghost-race) sel='^(TestAstraProgramHistory|TestDF42Flight)$'; n=2;;
 direct) sel='^(TestAstraPieceSteps|TestAstraFrameRun|TestDF42ServedReadsExact|TestDF106RawFramesMalformed|TestDF106RawFramesCorruptPiece|TestDF127ApplyResidual|TestDF127ServedLongReads)$'; n=7;;
 direct-retired) sel='^(TestAstraPieceSteps|TestAstraLiteralPieces|TestAstraSerialWindow)$'; n=3; export ZEROS3_G1_RETIRE_ALL=1;;
 direct-race) sel='^(TestAstraPieceSteps|TestAstraFrameRun)$'; n=2;;
 frame-run) sel='^(TestAstraFrameRun|TestAstraLiteralPieces|TestDF127ServedLongReads|TestDF125OverlappedReads|TestDF127ApplyResidual|TestDF127SparseUnits)$'; n=6;;
 frame-run-retired) sel='^(TestAstraFrameRun|TestAstraSerialWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 frame-run-race) sel='^(TestAstraFrameRun|TestDF125OverlappedReads)$'; n=2;;
 literal) sel='^(TestAstraLiteralPieces|TestDF106RawFramesExecutedInPlace|TestDF106RawFramesMalformed|TestDF106RawFramesCorruptPiece|TestDF127ServedLongReads|TestDF127SparseUnits)$'; n=6;;
 literal-retired) sel='^(TestAstraLiteralPieces|TestAstraSerialWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 literal-race) sel='^(TestAstraLiteralPieces|TestDF127ServedLongReads)$'; n=2;;
 serial) sel='^(TestAstraSerialWindow|TestPackRun_RangesMatchOrdinaryReads|TestPackRun_BadPackStopsFurtherRuns|TestPackRun_CorruptionFallsBackOrFailsWithoutLeakingBytes|TestPackRun_NoncontiguousAndSingleChunk|TestPackRun_ConcurrentReadersAndHTTP|TestDF23RemoteSpanBlocked)$'; n=7;;
 serial-race) sel='^(TestAstraSerialWindow|TestPackRun_ConcurrentReadersAndHTTP)$'; n=2;;
 serial-retired) sel='^TestAstraSerialWindow$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 dispatch) sel='^(TestAstraHandoff|TestAstraPipeWindow|TestP2_PipeReaderCloseSemantics|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeliningIsAdaptiveToActiveStreams|TestP2_RangeReadsMatchReferenceOnEveryLayout)$'; n=6;;
 dispatch-race) sel='^(TestAstraHandoff|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=2;;
 dispatch-retired) sel='^TestAstraHandoff$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 frames) sel='^(TestAstraFrameTable|TestXDeltaRoundTripAndRejection|TestXDHeaderRejectsWrappedSizes|TestDF42CompileMatchesDecoder|TestDF42ServedReadsExact)$'; n=5;;
 frames-retired) sel='^TestAstraSerialWindow$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 retain) sel='^(TestAstraScratchLifetime|TestAstraLongScratch|TestDF127ServedLongReads|TestDF125OverlappedReads|TestDF127SparseUnits)$'; n=5;;
 retain-race) sel='^(TestAstraScratchLifetime|TestAstraLongScratch|TestDF127ServedLongReads)$'; n=3;;
 retain-retired) sel='^TestAstraSerialWindow$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 edge) sel='^(TestAstraRepeatedEdges|TestAstraInteriorSpans|TestDF134Spans|TestDF134Long|TestDF134SpanAdmission|TestDF134PurgePoints)$'; n=6;;
 edge-race) sel='^(TestAstraRepeatedEdges|TestAstraInteriorSpans|TestDF134Spans)$'; n=3;;
 edge-retired) sel='^(TestAstraRepeatedEdges|TestAstraInteriorSpans)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 helpers) sel='^(TestAstraPipeHelpers|TestAstraPipeBudget|TestAstraPipeWindow|TestDF29ParallelBlockDecode|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeReaderCloseSemantics|TestDF23RemoteSpanBlocked)$'; n=7;;
 helpers-race) sel='^(TestAstraPipeHelpers|TestDF29ParallelBlockDecode|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=3;;
 helpers-retired) sel='^TestAstraPipeHelpers$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 budget) sel='^(TestAstraPipeBudget|TestAstraPipeWindow|TestP2_PipeReaderCloseSemantics|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeliningIsAdaptiveToActiveStreams|TestP2_RangeReadsMatchReferenceOnEveryLayout|TestDF23RemoteSpanBlocked)$'; n=7;;
 budget-race) sel='^(TestAstraPipeBudget|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=2;;
 budget-retired) sel='^TestAstraPipeBudget$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 interior) sel='^(TestAstraInteriorSpans|TestDF134Long|TestDF134Spans|TestDF134PurgePoints|TestAstraLongTrial)$'; n=5;;
 interior-race) sel='^(TestAstraInteriorSpans|TestDF134Spans)$'; n=2;;
 interior-retired) sel='^(TestAstraInteriorSpans|TestAstraSerialWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 inflate) sel='^(TestAstraFrameInflation|TestDF42CompileMatchesDecoder|TestDF42PrimedAndResidualFrames|TestDF106FrameOpsSizedExactly|TestDF42ServedReadsExact)$'; n=5;;
 inflate-retired) sel='^(TestAstraSerialWindow|TestAstraPipeWindow)$'; n=2; export ZEROS3_G1_RETIRE_ALL=1;;
 normal) sel='^(TestAstraPipeWindow|TestP2_PipeReaderCloseSemantics|TestP2_PipelinedStreamsFailSafeAndLeakNothing|TestP2_PipeliningIsAdaptiveToActiveStreams|TestP2_RangeReadsMatchReferenceOnEveryLayout)$'; n=5;;
 race) sel='^(TestAstraPipeWindow|TestP2_PipeReaderCloseSemantics|TestP2_PipelinedStreamsFailSafeAndLeakNothing)$'; n=3;;
 buffers) sel='^(TestAstraLongScratch|TestDF127ServedLongReads|TestDF125OverlappedReads|TestDF127SparseUnits)$'; n=4;;
 buffers-race) sel='^(TestAstraLongScratch|TestDF127ServedLongReads)$'; n=2;;
 long) sel='^(TestAstraLongTrial|TestDF134Long)$'; n=2;;
 retired) sel='^TestAstraPipeWindow$'; n=1; export ZEROS3_G1_RETIRE_ALL=1;;
 *) exit 2;;
esac
list=$("$bin" -test.list "$sel")
echo "$list"
[[ $(echo "$list" | wc -l) -eq $n ]]
"$bin" -test.run "$sel" -test.v
