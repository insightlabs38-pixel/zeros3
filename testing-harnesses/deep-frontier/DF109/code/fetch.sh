set -e
cd /tmp/df109c/gobin
for v in 1.25.0 1.25.4 1.26.0; do for p in linux-amd64.tar.gz windows-amd64.zip; do [ -s go$v.$p ] || curl -sSfL -o go$v.$p https://dl.google.com/go/go$v.$p; done; done
cd ../tf
for v in 1.9.0 1.9.1 1.10.0; do for p in linux_amd64 windows_amd64; do [ -s tf$v.$p.zip ] || curl -sSfL -o tf$v.$p.zip https://releases.hashicorp.com/terraform/$v/terraform_${v}_$p.zip; done; done
echo FETCHED
