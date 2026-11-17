FROM pgsty/minio:RELEASE.2026-08-04T00-00-00Z

COPY init.sh /init.sh
COPY --from=pgsty/mc:RELEASE.2026-08-04T00-00-00Z /usr/bin/mc /usr/bin/mc

RUN chmod +x /init.sh

ENTRYPOINT ["/init.sh"]