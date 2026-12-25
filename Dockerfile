FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

FROM alpine:3.24.4
COPY --from=build /api /usr/local/bin/api
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api"]
