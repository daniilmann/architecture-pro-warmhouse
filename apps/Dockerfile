FROM golang:1.24-alpine AS builder

ARG SERVICE

WORKDIR /src

COPY ${SERVICE}/go.mod ${SERVICE}/go.sum ./
RUN go mod download

COPY ${SERVICE}/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM alpine:3.21

RUN apk --no-cache add ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/service ./service

USER app

EXPOSE 8080 8081 8082

CMD ["./service"]
