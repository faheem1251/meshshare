FROM golang:1.27.5-alpine

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o /out/meshshare ./cmd/meshshare

RUN go build -o /out/tracker ./cmd/tracker