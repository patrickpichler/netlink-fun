FROM cgr.dev/chainguard/static

ARG TARGETARCH

COPY ./bin/netlink-fun-$TARGETARCH /usr/local/bin/netlink-fun

ENTRYPOINT ["netlink-fun"]
