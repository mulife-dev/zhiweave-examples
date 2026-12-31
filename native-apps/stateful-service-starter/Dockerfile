# 有状态多组件原生应用参考 Dockerfile（仅非密默认值；凭据与地址由平台执行阶段隔离注入）
FROM alpine:3.22.0
WORKDIR /var/app
RUN mkdir -p /var/app/data && chown -R 65532:65532 /var/app/data

ENV LISTENPORT=8080
EXPOSE 8080/tcp
VOLUME ["/var/app/data"]

HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=6 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${LISTENPORT}/health/ready" || exit 1

USER 65532:65532
STOPSIGNAL SIGTERM
ENTRYPOINT ["/var/app/ledger-api"]
