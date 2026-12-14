FROM golang:1.25-alpine AS builder
WORKDIR /src

COPY Backend/go.mod Backend/go.sum ./
RUN go mod download

COPY Backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /felis-api .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
    && addgroup -S felis \
    && adduser -S felis -G felis

WORKDIR /app
COPY --from=builder /felis-api /app/felis-api
COPY DataBase/seed.json /app/seed.json

ENV FELIS_ADDR=:8080 \
    FELIS_SEED=/app/seed.json

USER felis
EXPOSE 8080
CMD ["/app/felis-api"]
