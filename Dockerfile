FROM alpine:3

WORKDIR /root/

# ca-certificates for HTTPS/Google Drive API, tzdata so cron honors TZ
RUN apk --no-cache add ca-certificates tzdata

COPY clonis /usr/bin/clonis
COPY static ./static
COPY templates ./templates

RUN chmod +x /usr/bin/clonis

EXPOSE 8080
ENV DATA_DIR=/config
VOLUME ["/config"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD sh -c 'wget -q --spider "http://127.0.0.1:${PORT:-8080}/login" || exit 1'

# Note: Runs as root by default so mounted /hostfs:ro directories are readable for backup.
CMD ["clonis"]
