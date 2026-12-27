# serve.sh BIN STORE PORT  (BIN "-": stop the server on PORT)
p=/home/user/df216/pid.$3
if [ -f $p ]; then kill $(cat $p) 2>/dev/null; while kill -0 $(cat $p) 2>/dev/null; do sleep 0.05; done; rm -f $p; fi
[ "$1" = - ] && exit 0
unset $(env | grep -o "^AWS_[A-Z_]*"); ZEROS3_PPROF=${PPROF:-} $1 serve -store $2 -addr 127.0.0.1:$3 > /home/user/df216/serve.$3.log 2>&1 & echo $! > $p
for i in $(seq 100); do curl -s -o /dev/null http://127.0.0.1:$3/ && exit 0; sleep 0.1; done; echo "server did not start"; exit 1
