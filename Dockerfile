FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o kvnode .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/kvnode .
EXPOSE 6379
ENV PORT=6379
ENV AOF=aof.log
ENV REPLICA=""
CMD ["./kvnode"]