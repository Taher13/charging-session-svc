FROM golang:1.22.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/charging-session-svc ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/charging-session-svc /app/charging-session-svc
COPY var ./var
COPY config ./config
EXPOSE 8081
ENTRYPOINT ["/app/charging-session-svc"]
