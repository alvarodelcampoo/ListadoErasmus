FROM registry.access.redhat.com/ubi10/go-toolset:latest

RUN --mount=type=bind,source=go.mod,target=/opt/app-root/src/proyecto/go.mod \
    --mount=type=bind,source=go.sum,target=/opt/app-root/src/proyecto/go.sum \
    --mount=type=bind,source=Makefile,target=/opt/app-root/src/proyecto/Makefile \
    make -C /opt/app-root/src/proyecto installdeps

ENV GOCACHE=/tmp/cache

WORKDIR /app/test

CMD ["make", "test"]