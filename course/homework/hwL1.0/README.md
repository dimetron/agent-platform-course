## L1.0 - Check env and tools
## ./check-tools utility output evidence
```
./check-tools.sh 
--- needed by the Production install ---
docker      ok   Docker version 29.10.1, build c48360f
kind        ok   kind v0.34.0-alpha+b89bd211632684 go1.27.4 linux/amd64
kubectl     ok   Client Version: v1.36.3
git         ok   git version 2.53.0
jq          ok   jq-1.8.1
curl        ok   curl 8.18.0 (x86_64-pc-linux-gnu) libcurl/8.18.0 OpenSSL/3.5.5 zlib/1.3.1 brotli/1.2.0 zstd/1.5.7 libidn2/2.3.8 libpsl/0.21.2 libssh2/1.11.1 nghttp2/1.68.0 librtmp/2.3 mit-krb5/1.22.1 OpenLDAP/2.6.10
--- needed for the labs ---
go          ok   go version go1.27.5 linux/amd64
kubectl-ate ok   /home/sandbox/.local/bin/kubectl-ate
kagent      ok   {"build_date":"2026-11-12","git_commit":"558e3d7","kagent_version":"1.0.1"}
--- optional ---
task        ok   3.54.0
helm        ok   v4.2.4+g3900f43
target: kind v0.33.0 | kubectl v1.37.x | go >= 1.27.5 | kubectl-ate v1.0.1 | kagent v1.0.1 | task v3.54.0
port     8080 on 127.0.0.1 is in use (fine if your Platform cluster is already running)
```

