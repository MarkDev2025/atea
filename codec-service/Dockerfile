FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o codec-service

FROM alpine:3.18
WORKDIR /app
COPY --from=build /app/codec-service .
EXPOSE 4000
CMD ["/app/codec-service"]
