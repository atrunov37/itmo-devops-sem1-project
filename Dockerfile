FROM golang:1.26.0 AS build

WORKDIR /app

COPY go.mod ./

COPY go.sum ./

RUN go mod download

COPY . .

RUN go build -o go-api

CMD ["./go-api"]

#FROM alpine:latest

#WORKDIR /root/

#COPY --from=build /app/docker-api .

#CMD ["./docker-api"]