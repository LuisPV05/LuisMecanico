FROM golang:alpine

ARG JUST_VERSION=1.59.0

RUN wget -qO- https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-$(uname -m)-unknown-linux-musl.tar.gz | tar -xz -C /usr/local/bin just

RUN adduser -D -u 1001 prueba

ENV GOCACHE=/tmp/go-cache

WORKDIR /app/test

USER 1001

CMD ["just", "test"]