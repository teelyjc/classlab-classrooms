FROM golang:1.24 AS builder
WORKDIR /app

COPY . .

# RUN apk add --no-cache make
RUN go mod download

RUN make build

FROM scratch AS runner
WORKDIR /app

COPY --from=builder /app/dist/server ./server

EXPOSE 80
CMD ["/app/server"]
