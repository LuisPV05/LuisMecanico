FROM golang:alpine

RUN apk add --no-cache just

RUN adduser -D -u 1001 prueba

ENV GOCACHE=/tmp/go-cache

WORKDIR /app/test

USER 1001

CMD ["just", "test"]