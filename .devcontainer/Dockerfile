FROM mcr.microsoft.com/devcontainers/go:1.24

ENV TZ=Asia/Bangkok

RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN go install github.com/air-verse/air@latest
RUN go install github.com/4meepo/tagalign/cmd/tagalign@latest

CMD ["sleep", "infinity"]
