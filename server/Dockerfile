FROM golang:1.23-alpine AS build

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /out/meshconnect-server .

FROM alpine:3.20

RUN apk add --no-cache sqlite-libs
RUN adduser -D -H meshconnect
USER meshconnect
WORKDIR /app
COPY --from=build /out/meshconnect-server /app/meshconnect-server
EXPOSE 8443
CMD ["/app/meshconnect-server"]
