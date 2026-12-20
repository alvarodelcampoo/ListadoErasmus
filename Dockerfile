FROM alpinelinux/golang:latest

USER root

RUN apk add --no-cache make

USER build

ENV GOPATH=/home/build/gopath

RUN --mount=type=bind,source=go.mod,target=/home/build/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/build/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/build/proyecto/Makefile \
    make -C /home/build/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]