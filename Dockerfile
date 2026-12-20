FROM fedora:latest

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

RUN dnf install -y make \
    && dnf clean all \
    && useradd pruebas \
    && chmod 755 /home/pruebas

USER pruebas

ENV PATH=/home/pruebas/go/bin:$PATH \
    GOPATH=/home/pruebas/gopath

RUN curl -fsSL "https://go.dev/dl/$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /home/pruebas \
    && rm -rf /home/pruebas/go/test /home/pruebas/go/api /home/pruebas/go/doc

RUN --mount=type=bind,source=go.mod,target=/home/pruebas/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/pruebas/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/pruebas/proyecto/Makefile \
    make -C /home/pruebas/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]