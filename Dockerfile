FROM golang:1.24-alpine3.21 AS panic
ARG GOPROXY=https://proxy.golang.org,direct
RUN export GOPROXY=${GOPROXY}
RUN go install github.com/bugsnag/panic-monitor@latest

FROM golang:1.24-alpine3.21 AS builder
ARG GOPROXY=https://proxy.golang.org,direct
RUN export GOPROXY=${GOPROXY}

WORKDIR /go/src/app

RUN apk add -U upx

COPY go.mod go.sum ./

RUN go mod download

COPY . .

ARG VERSION

RUN echo ${VERSION} > ./version.txt
RUN go build -ldflags "-s -w" \
        -o /usr/local/bin/api \
        .
RUN upx /usr/local/bin/api

FROM alpine:3.21

ARG VERSION

ENV PORT=1323
ENV BUGSNAG_APP_VERSION=${VERSION}
# ENV BUGSNAG_RELEASE_STAGE=${RELEASE_STAGE}
ENV BUGSNAG_NOTIFY_RELEASE_STAGES="staging,live"

# HEALTHCHECK --interval=15s --timeout=5s --start-period=30s \
#  CMD curl --fail http://localhost:${PORT}/_internal/healthz || exit 1

# RUN apt-get update && apt-get install -y ca-certificates tzdata curl

RUN apk add -U tzdata

COPY --from=builder /usr/local/bin/api /usr/local/bin/api
COPY --from=panic /go/bin/panic-monitor /usr/local/bin/

# ENTRYPOINT [ "/usr/local/bin/panic-monitor" ]
ENTRYPOINT ["/usr/local/bin/api"]
