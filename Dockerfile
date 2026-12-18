FROM golang:1.26-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/orders-api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/orders-api /orders-api
EXPOSE 8080
ENTRYPOINT ["/orders-api"]
