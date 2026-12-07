FROM golang:1.27.4-alpine3.24 AS build
WORKDIR /src

COPY go.* ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/analyze ./cmd/analyze

FROM alpine:3.24.4
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app

COPY --from=build /out/analyze ./analyze

USER app
EXPOSE 8080
ENTRYPOINT ["/app/analyze"]
