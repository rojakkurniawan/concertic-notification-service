FROM golang:1.27.0-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/concertic-notification-service \
	./app

FROM alpine:3.23.5 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S -G app app

WORKDIR /app

FROM runtime AS app

RUN apk add --no-cache wget

COPY --from=builder --chown=app:app /out/concertic-notification-service ./concertic-notification-service

USER app

EXPOSE 8083

ENTRYPOINT ["./concertic-notification-service"]
