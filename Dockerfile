# arc-hub 이미지. 저장소 루트에서 만든다: docker build -f Dockerfile -t arc-hub .
FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS web
WORKDIR /web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY web/ ./
COPY graphics/arc-reactor.* /graphics/
RUN pnpm run typecheck && pnpm run build && chmod -R a+rX dist

FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS go
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
ARG VERSION=dev
RUN go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/arc-hub ./cmd/arc-hub \
 && go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/arc ./cmd/arc
# 이름 있는 볼륨은 처음 붙을 때 이 폴더의 소유자를 물려받는다.
COPY workflows/ /dirs/workflows/
RUN mkdir -p /dirs/data /dirs/tools /dirs/run/arc /dirs/tmp && chmod -R a+rX /dirs

FROM scratch
COPY --from=go --chown=1000:1000 /dirs/ /
COPY --from=go /out/ /
COPY --from=web /web/dist/ /web/
USER 1000:1000
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=5s --start-period=20s CMD ["/arc-hub", "-ping"]
ENTRYPOINT ["/arc-hub"]
