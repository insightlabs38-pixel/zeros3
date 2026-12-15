#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df103.sh ma3337 loose-prefix-idle-deadline '^(TestMA3337MaturePrefixWake|TestDF101(LooseChunksPacked|LooseRentTiming|LooseKeptBesideWarmCopy|RedundantLooseAfterDeferral|LoosePackConcurrentIO)|TestDF85IdleGateWakesWhenDue|TestDF45ProducerIdentity)$' 8 1
