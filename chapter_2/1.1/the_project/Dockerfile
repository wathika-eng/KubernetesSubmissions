FROM golang:1.27.5-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /main-cli .

FROM scratch
COPY --from=builder /main-cli /main-cli
ENTRYPOINT [ "/main-cli" ]