FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG SERVICE
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/service ./cmd/${SERVICE}_app

FROM scratch
WORKDIR /app
COPY --from=build /out/service /app/service
COPY config.docker.yaml /app/config.yaml
USER 65532:65532
CMD ["/app/service"]
