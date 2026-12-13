FROM debian:latest

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

RUN apt-get update \
    && apt-get install -y --no-install-recommends make wget ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd -m pruebas \
    && chmod 755 /home/pruebas

USER pruebas

ENV PATH=/home/pruebas/go/bin:$PATH \
    GOPATH=/home/pruebas/gopath

RUN wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /home/pruebas

RUN --mount=type=bind,source=go.mod,target=/home/pruebas/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/pruebas/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/pruebas/proyecto/Makefile \
    make -C /home/pruebas/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]