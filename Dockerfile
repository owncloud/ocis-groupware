# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:26.15.1-bookworm-slim@sha256:91800df00693b328158b9ed5ed77eb28d63afdba500fed37789eed57dc17e214 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /src
ENV CGO_ENABLED=0
# Set by buildx. The Go toolchain cross-compiles, so no emulation is needed.
ARG TARGETOS
ARG TARGETARCH
ENV GOOS=$TARGETOS GOARCH=$TARGETARCH

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY web/*.go ./web/
COPY --from=web /src/web/dist ./web/dist
RUN go build -trimpath -ldflags="-s -w" -o /out/ocis-groupware ./cmd/ocis-groupware
# Distroless has no shell, so the data directory is created here and copied over with its owner.
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/ocis-groupware /ocis-groupware
COPY --from=build --chown=65532:65532 /out/data /data
ENV GROUPWARE_DATA_DIR=/data
VOLUME /data
# The debug listener (/metrics, /healthz) binds to the loopback interface by
# default, which cannot be reached from outside a container. Listen on all
# interfaces here and do not publish this port beyond the monitoring network.
ENV GROUPWARE_DEBUG_ADDR=:9180
EXPOSE 8080 9180
ENTRYPOINT ["/ocis-groupware"]
