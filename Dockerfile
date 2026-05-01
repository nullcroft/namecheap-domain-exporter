# syntax=docker/dockerfile:1

FROM golang:1.26.2-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/namecheap-domain-exporter .

FROM alpine:3.22
RUN apk --no-cache add ca-certificates=20260413-r0 \
    && addgroup -S exporter \
    && adduser -S -G exporter exporter

WORKDIR /app
COPY --from=build /out/namecheap-domain-exporter /app/namecheap-domain-exporter

USER exporter
EXPOSE 8080
ENTRYPOINT ["/app/namecheap-domain-exporter"]
