FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /app ./cmd/app

FROM alpine:3.24

RUN adduser -D -u 10001 app
USER app

COPY --from=build /app /app

EXPOSE 8080

ENTRYPOINT ["/app"]
