FROM jitesoft/go:latest

RUN apk add --no-cache make \
    && adduser -D pruebas

USER pruebas

ENV GOPATH=/home/pruebas/gopath

COPY --chown=pruebas go.mod go.sum Makefile /home/pruebas/proyecto/

RUN make -C /home/pruebas/proyecto installdeps \
    && rm -rf /home/pruebas/proyecto

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]