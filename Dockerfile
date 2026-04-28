FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /stresscli .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /stresscli /usr/local/bin/stresscli
ENTRYPOINT ["/usr/local/bin/stresscli"]
