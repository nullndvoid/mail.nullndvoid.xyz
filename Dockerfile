FROM golang:1.27.4-trixie AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

RUN --mount=type=bind,target=/app \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /server .

# Prod Image
FROM debian:trixie-slim AS prod

COPY --from=build /server /server

ENV SUPPRESS_DOTENV_ERROR=1
CMD [ "/server" ]
