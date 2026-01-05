# --- Build Stage ---
FROM golang:1.24 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o app .

# --- Runtime Stage ---
FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /src/app /app/app

EXPOSE 53/tcp
EXPOSE 53/udp
EXPOSE 8080
EXPOSE 853

ENTRYPOINT ["/app/app"]
