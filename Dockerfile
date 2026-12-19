FROM golang:1.26.12-bookworm AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# -tags=nomsgpack отключает ненужную тяжелую зависимость Gin
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build \
    -tags=nomsgpack \
    -mod=readonly \
    -o /bug-tracker ./cmd/server

FROM alpine:3.24

WORKDIR /app

COPY --from=builder /bug-tracker ./bug-tracker

EXPOSE 8080

USER 10001:10001

ENTRYPOINT [ "./bug-tracker" ]