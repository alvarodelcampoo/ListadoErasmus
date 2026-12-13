FROM dhi.io/golang:1-dev

USER nonroot

ENV GOPATH=/home/nonroot/gopath

RUN --mount=type=bind,source=go.mod,target=/home/nonroot/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/home/nonroot/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/home/nonroot/proyecto/Makefile \
    make -C /home/nonroot/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]