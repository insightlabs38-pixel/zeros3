#!/bin/bash
# batch.sh P: lines "ARM SET FAMILY SCEN N [KEEP]" from stdin, P at a time, two cores each
xargs -P$1 -L1 env GOMAXPROCS=2 $D/life.sh
