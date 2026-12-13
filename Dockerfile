FROM openeuler/go:latest

RUN dnf install -y make shadow \
    && dnf clean all \
    && useradd pruebas

USER pruebas

RUN --mount=type=bind,source=go.mod,target=/home/pruebas/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/pruebas/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/pruebas/proyecto/Makefile \
    make -C /home/pruebas/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]