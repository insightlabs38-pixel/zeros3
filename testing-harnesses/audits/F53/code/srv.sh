#!/bin/bash
# srv.sh BIN STORE ADDR [flags]: a lab server with the example credentials (AWS_* of the environment ignored).
BIN=$1; STORE=$2; ADDR=$3; shift 3
exec env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_SESSION_TOKEN -u AWS_REGION $BIN serve -store $STORE -addr $ADDR \
  -access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 -region us-east-1 "$@"
