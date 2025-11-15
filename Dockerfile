FROM golang:1.22-bookworm as builder

RUN mkdir -p app
WORKDIR /app

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ./project -tags=jsoniter .

FROM debian:12-slim

RUN mkdir -p app
WORKDIR /app

COPY --from=builder /app/project ./project

RUN mkdir -p api/docs
COPY api/docs/ ./api/docs/

RUN mkdir -p library/cert
COPY library/cert/ap-southeast-1-bundle.pem ./library/cert
RUN chmod -R 777 library/cert/ap-southeast-1-bundle.pem

RUN mkdir -p internal/migrations
COPY internal/migrations/ ./internal/migrations/

CMD ["./project", "server"]