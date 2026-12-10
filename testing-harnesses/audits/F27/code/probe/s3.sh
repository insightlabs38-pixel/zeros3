# source me: s3 METHOD PATH [curl args...]
: ${EP:=http://127.0.0.1:19000}
s3() { local m=$1 p=$2; shift 2; curl -sS -o /dev/null -w '%{http_code}\n' --aws-sigv4 "aws:amz:us-east-1:s3" --user "AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01" -X "$m" "$EP$p" "$@"; }
s3o() { local m=$1 p=$2; shift 2; curl -sS --aws-sigv4 "aws:amz:us-east-1:s3" --user "AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01" -X "$m" "$EP$p" "$@"; }
