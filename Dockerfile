FROM golang:1.25-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /
COPY --from=builder /out/server /server
EXPOSE 8080
USER nobody
ENTRYPOINT ["/server"]
