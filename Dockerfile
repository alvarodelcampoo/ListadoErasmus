FROM cgr.dev/chainguard/go:latest

RUN adduser -D pruebas

USER pruebas

ENV GOPATH=/home/pruebas/gopath

RUN --mount=type=bind,source=go.mod,target=/home/pruebas/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/pruebas/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/pruebas/proyecto/Makefile \
    make -C /home/pruebas/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

ENTRYPOINT []

CMD ["make", "test"]