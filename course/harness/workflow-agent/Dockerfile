# kagent v1.0.1 / ADK Go v2.9.0. Built and run on the kind platform 2026-12-07 (README, "Build and deploy"); the registry is a lab-local one.
#
# Build:  see build-push.sh (docker buildx build --build-context kagent=$KAGENT_SRC ...)
#   KAGENT_SRC = a checkout of kagent tag v1.0.1; its ./go module is the replace target in go.mod.
# Base images are pinned by digest, the same ones course/Day2/labs/L2.3-byo-harness-adk-go uses
# (read from the registries on 2026-11-15, observed; they are multi-arch index digests, re-read them if you rebuild later):
#   golang:1.27.3                    sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e
#   gcr.io/distroless/static:nonroot sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
FROM golang:1.27.3@sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e AS build
WORKDIR /src/workflow-agent
# go.mod has "replace github.com/kagent-dev/kagent/go => ./_kagent/go".
COPY --from=kagent /go ./_kagent/go
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/workflow-agent ./cmd/workflow-agent

FROM gcr.io/distroless/static:nonroot@sha256:aafe993665bf6200db38a02c11a9351e782a84b6a45e7f33b6695638c88e3931
# Not nonroot-only: the bootstrap step writes /config and /data; [UNVERIFIED] which uid the BYO workload
# runs as under Substrate. Run as root inside the sandbox until a test says otherwise (as L2.3 does).
USER 0:0
COPY --from=build /out/workflow-agent /workflow-agent
# Every example document ships in the image, so WORKFLOW_DOCUMENT=/etc/workflow/examples/<file> picks one
# without a rebuild.
COPY examples /etc/workflow/examples
# The document baked at build time: the fallback when no other channel delivers one (see README, "How the document gets in").
# Override the build argument to bake your own, a path inside this build context.
ARG WORKFLOW_DOCUMENT=examples/llm-router.yaml
COPY ${WORKFLOW_DOCUMENT} /etc/workflow/agent-system.yaml
ENTRYPOINT ["/workflow-agent"]
