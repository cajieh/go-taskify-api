FROM docker.io/library/golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o /taskify .

FROM docker.io/library/alpine:3.22
COPY --from=builder /taskify /usr/local/bin/taskify
USER 65534:65534
ENV GIN_MODE=release
EXPOSE 8080
ENTRYPOINT ["taskify"]
