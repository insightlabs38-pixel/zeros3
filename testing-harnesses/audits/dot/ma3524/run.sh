#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3522/run.exit)" = 0
runtime='TestMA3524WideBucketDeleteDurable|TestDeleteBucket_(EmptySucceeds|MissingIsNoSuchBucket|NonEmptyFails|SurvivesRestartAndRecreate)|TestJournal_DeleteBucketReplay|TestConcurrency_DeleteBucketVsPutObjectResolvesCoherently|TestMultipart_DeleteBucketRefusedWithActiveUpload'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3524 wide-multipart-delete-namespace-release "^($runtime|TestDF45ProducerIdentity)$" 9 1
