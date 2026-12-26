# srv.sh BIN STORE PORT : start a server in the background, print pid
export AWS_ACCESS_KEY_ID=lab AWS_SECRET_ACCESS_KEY=labsecret
$1 serve -store $2 -addr 127.0.0.1:$3 ${@:4} > $2.log 2>&1 &
echo $! > $2.pid; for i in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:$3/ && break; sleep .1; done
