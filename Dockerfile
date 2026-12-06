FROM golang:1.27-alpine3.24 as builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/pwgen .

FROM alpine:3.25 as base
RUN adduser -S -h /app pwgen
COPY --from=builder /out/pwgen /app/pwgen
RUN chown -R pwgen: /app
USER pwgen
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/app/pwgen"]
