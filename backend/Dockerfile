FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum* ./
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.20
RUN adduser -D app
USER app
WORKDIR /home/app
COPY --from=build /bin/api /usr/local/bin/api
EXPOSE 8080
CMD ["api"]
