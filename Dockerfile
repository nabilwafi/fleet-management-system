### Builder Image
FROM golang:1.21-alpine AS builder


WORKDIR /app


RUN apk add --no-cache git ca-certificates


COPY go.mod go.sum ./


RUN go mod download


COPY . .


RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main -mod=mod .


RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mock-publisher -mod=mod ./scripts/publish/mock_publisher.go


RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o geofence-worker -mod=mod ./scripts/workers/geofence_worker.go

### Runtime Image

FROM alpine:latest


RUN apk --no-cache add ca-certificates tzdata


RUN cp /usr/share/zoneinfo/UTC /etc/localtime && echo "UTC" > /etc/timezone


WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/mock-publisher .
COPY --from=builder /app/geofence-worker .

COPY .env .

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./main"]