# Build stage
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/keuanganku ./cmd/server

# Runtime stage
FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/keuanganku /app/keuanganku
RUN mkdir -p /data && chown -R app:app /app /data
ENV APP_ENV=production
ENV DB_PATH=/data/keuanganku.db
EXPOSE 8080
USER app
ENTRYPOINT ["/app/keuanganku"]
