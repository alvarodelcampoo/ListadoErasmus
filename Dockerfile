FROM alpine:latest

SHELL ["/bin/ash", "-eo", "pipefail", "-c"]

RUN apk add --no-cache make \
    && adduser -D pruebas

USER pruebas

ENV PATH=/home/pruebas/go/bin:$PATH \
    GOPATH=/home/pruebas/gopath

RUN wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /home/pruebas \
    && rm -rf /home/pruebas/go/test /home/pruebas/go/api /home/pruebas/go/doc

RUN --mount=type=bind,source=go.mod,target=/home/pruebas/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/pruebas/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/pruebas/proyecto/Makefile \
    make -C /home/pruebas/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]
