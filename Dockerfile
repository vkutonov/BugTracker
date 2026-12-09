FROM golang:1.26.12-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -mod=readonly -o /bug-tracker ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /bug-tracker ./bug-tracker
COPY web/ ./web/

EXPOSE 8080

USER 10001:10001

ENTRYPOINT [ "./bug-tracker" ]