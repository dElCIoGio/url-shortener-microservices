# syntax=docker/dockerfile:1

FROM golang:1.25-bookworm AS build
WORKDIR /src

COPY src/shortener-service/go.mod src/shortener-service/go.sum ./
RUN go mod download

COPY src/shortener-service/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shortener-service ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot AS runtime

ENV URL_SHORTENER_SERVICE_ENV=PROD \
    URL_SHORTENER_SERVICE_PORT=8080 \
    URL_SHORTENER_SERVICE_BASE_URL=http://localhost:8080

COPY --from=build /out/shortener-service /shortener-service

EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/shortener-service"]
