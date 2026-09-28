FROM golang:1.25-bookworm AS build

WORKDIR /src
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/wallpaperd ./cmd/wallpaperd

FROM debian:bookworm-slim

COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /out/wallpaperd /usr/local/bin/wallpaperd
RUN mkdir -p /data && chown 65532:65532 /data
USER 65532:65532
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/usr/local/bin/wallpaperd"]
CMD ["-config", "/etc/wallpaper/config.toml"]
