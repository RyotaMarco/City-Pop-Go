FROM golang:1.24-bookworm AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN GOWORK=off go mod tidy
RUN GOWORK=off CGO_ENABLED=0 go build -trimpath -o /out/city-pop ./cmd/bot

FROM python:3.12-slim-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg ca-certificates && rm -rf /var/lib/apt/lists/* \
 && pip install --no-cache-dir yt-dlp
COPY --from=builder /out/city-pop /usr/local/bin/city-pop
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/city-pop"]
