FROM golang:1.27.4-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /pressdesk .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    chromium chromium-sandbox ca-certificates fonts-dejavu-core fonts-liberation curl \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 pressdesk \
    && useradd --uid 10001 --gid 10001 --create-home pressdesk \
    && mkdir -p /var/lib/pressdesk \
    && chown pressdesk:pressdesk /var/lib/pressdesk
COPY --from=build /pressdesk /usr/local/bin/pressdesk
USER pressdesk
ENV PRESSDESK_CHROMIUM_PATH=/usr/bin/chromium
ENTRYPOINT ["/usr/local/bin/pressdesk"]
