FROM golang:1.27.4-trixie AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

ARG VERSION=dev
RUN --mount=type=bind,target=/app \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /server .

# Prod Image
FROM debian:trixie-slim AS prod

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=build /server /server

USER 10001:10001
EXPOSE 3000
ENV SUPPRESS_DOTENV_ERROR=1
CMD [ "/server" ]