#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df103.sh ma3378 directory-sync-roster-reuse '^(TestMA3378Roster|TestDF86DirSync(WindowsMatchPerFile|MutationFailsOnlyThatFile|SharedFailureFallsBackPerFile|WindowsShareDeliveredChunks|FailuresMatchPerFile)|TestDF88DirSync(ReleasesPlansUnderSkew|AmbiguousCommit|UploadFailureAccounting)|TestDF45ProducerIdentity)$' 10 1
