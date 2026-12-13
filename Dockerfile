# syntax=docker/dockerfile:1

# ---[ BUILD ]---------------------------------------------------------------- #
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS builder

ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 \
    GOOS="$TARGETOS" \
    GOARCH="$TARGETARCH" \
    GOARM="${TARGETVARIANT#v}" \
    go build -trimpath -buildvcs=false \
      -ldflags="-s -w \
        -X main.Version=${VERSION} \
        -X main.Commit=${COMMIT} \
        -X main.Date=${DATE}" \
      -o /out/hyperuplink .

# ---[ RUNTIME ]-------------------------------------------------------------- #
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

RUN apk add --no-cache ca-certificates tzdata imagemagick imagemagick-jpeg imagemagick-webp \
    && addgroup -g 10001 hyperuplink \
    && adduser -D -H -u 10001 -G hyperuplink hyperuplink \
    && mkdir -p /var/lib/hyperuplink/media \
    && chown -R 10001:10001 /var/lib/hyperuplink

COPY --from=builder /out/hyperuplink /usr/local/bin/hyperuplink
COPY deploy/hyperuplink.toml /etc/hyperuplink.toml
COPY deploy/imagemagick/policy.xml /etc/ImageMagick-7/policy.xml

# Run rootless (numeric UID:GID works with Podman and arbitrary-UID remapping)
USER 10001:10001

# Non-privileged ports (web, API) so rootless Podman can bind them without extra capabilities
EXPOSE 3000 3001

ENTRYPOINT ["/usr/local/bin/hyperuplink"]
CMD ["-c", "file:///etc/hyperuplink.toml"]
