FROM golang:1.26-alpine AS build
LABEL author="Nikhil Borgave"
WORKDIR /app
COPY go.mod go.sum /app/
RUN go mod download
COPY . /app/
RUN go build -o app .


FROM alpine:latest
WORKDIR /app
COPY --from=build /app/app .
EXPOSE 3000
CMD ["./app"]