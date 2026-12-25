#!/bin/bash
# srv.sh BIN STORE PORT [flags]: starts a server, prints its process ID, returns once it answers
b=$1 s=$2 p=$3; shift 3
AWS_ACCESS_KEY_ID=AKIATEST AWS_SECRET_ACCESS_KEY=secretsecret nohup $b serve -store $s -addr 127.0.0.1:$p "$@" >$s.log 2>&1 &
echo $!
for i in $(seq 200); do curl -s -o /dev/null http://127.0.0.1:$p/ && exit 0; sleep .02; done; exit 1
