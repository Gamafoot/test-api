FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src .

RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api/api.go


FROM alpine:3.19

WORKDIR /app

COPY config config
COPY --from=builder /out/api .

RUN addgroup -S nonrootgroup
RUN adduser -S nonroot -G nonrootgroup
RUN chown -R nonroot:nonrootgroup /app
USER nonroot

ENV CONFIG_PATH=/app/config/config.yaml

EXPOSE 8000

ENTRYPOINT ["./api"]
