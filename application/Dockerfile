# syntax=docker/dockerfile:1.6
FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/application ./cmd/application
# Install goose for migrations (used by initContainer)
RUN --mount=type=cache,target=/go/pkg/mod go install github.com/pressly/goose/v3/cmd/goose@latest && \
    cp /go/bin/goose /out/goose

FROM gcr.io/distroless/static:nonroot
USER nonroot:nonroot
WORKDIR /app
COPY --from=build /out/application /app/application
COPY --from=build /out/goose /usr/local/bin/goose
COPY migrations /app/migrations
ENV HTTP_PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/application"]

