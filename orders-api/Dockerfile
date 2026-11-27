FROM golang:1.23-bookworm
WORKDIR /app
COPY go.mod .
RUN go mod download
COPY main.go .
RUN CGO_ENABLED=1 go build -o orders-api . && mkdir -p /data
ENV DB_PATH=/data/orders.db
EXPOSE 8002
CMD ["./orders-api"]
