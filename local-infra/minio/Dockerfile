FROM quay.io/minio/minio 

COPY init.sh /init.sh
COPY --from=minio/mc /usr/bin/mc /usr/bin/mc

RUN chmod +x /init.sh

ENTRYPOINT ["/init.sh"]