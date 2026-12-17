FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY backend/cmd/demo-gateway/main.go ./main.go
RUN CGO_ENABLED=0 go build -trimpath -o /gateway ./main.go
FROM alpine:3.23
RUN adduser -D gateway
COPY --from=build /gateway /gateway
USER gateway
EXPOSE 8088
ENTRYPOINT ["/gateway"]
