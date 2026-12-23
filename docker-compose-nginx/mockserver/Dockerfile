FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mockserver .

FROM alpine:3
RUN apk add --no-cache wget
COPY --from=build /mockserver /usr/local/bin/mockserver
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/mockserver"]
