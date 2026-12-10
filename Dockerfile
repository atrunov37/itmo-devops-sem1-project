FROM golang:1.26.0 AS build

WORKDIR /app

COPY go.mod ./

COPY go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o go-api

FROM alpine:latest

WORKDIR /root/

COPY --from=build /app/go-api .

EXPOSE 8080

CMD ["./go-api"]