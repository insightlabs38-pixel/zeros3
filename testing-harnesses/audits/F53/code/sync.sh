#!/bin/bash
# sync.sh ENDPOINT DIR DEST
exec env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY -u AWS_REGION /home/user/bin/zeros3-pin sync -endpoint $1 -access-key AKIAZEROS3EXAMPLE01 -secret-key zeros3exampleSecretKeyForM1TestingOnly01 "$2" "$3"
