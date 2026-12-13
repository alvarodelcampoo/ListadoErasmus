FROM ubuntu:latest

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

RUN apt-get update \
    && apt-get install -y --no-install-recommends make wget ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && chmod 755 /home/ubuntu

USER ubuntu

ENV PATH=/home/ubuntu/go/bin:$PATH \
    GOPATH=/home/ubuntu/gopath

RUN wget -qO- "https://go.dev/dl/$(wget -qO- 'https://go.dev/VERSION?m=text' | head -n 1).linux-amd64.tar.gz" \
    | tar -xz -C /home/ubuntu

RUN --mount=type=bind,source=go.mod,target=/home/ubuntu/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/ubuntu/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/ubuntu/proyecto/Makefile \
    make -C /home/ubuntu/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]