# UNTESTED draft 2026-11-15 — kagent v1.0.1 / agentgateway v1.7.0 (GA candidate, pending approval)
#
# Build:  docker buildx build --build-context kagent=$KAGENT_SRC --platform linux/amd64 ... (see build-push.sh)
#   KAGENT_SRC = a checkout of kagent tag v1.0.1; the Go module ./go in it is the replace target in go.mod.
# Base images are pinned by digest (read from the registries on 2026-11-15, observed):
#   golang:1.27.3                  sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e
#   gcr.io/distroless/static:nonroot sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
# The digests are the multi-arch index digests; re-read them if you rebuild later.
FROM golang:1.27.3@sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e AS build
WORKDIR /src
# go.mod has "replace github.com/kagent-dev/kagent/go => ../_kagent/go", so keep that relative layout.
COPY --from=kagent /go /src/_kagent/go
WORKDIR /src/byo
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/day2-adk-byo .

FROM gcr.io/distroless/static:nonroot@sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
# Not nonroot-only: the bootstrap step writes /config and /data; [UNVERIFIED] which uid the BYO workload
# runs as under Substrate. Run as root inside the sandbox until a test says otherwise.
USER 0:0
COPY --from=build /out/day2-adk-byo /day2-adk-byo
ENTRYPOINT ["/day2-adk-byo"]
