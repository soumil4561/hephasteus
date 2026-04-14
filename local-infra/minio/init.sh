#!/bin/sh
set -e

# Start MinIO in background
minio server /data --console-address ":9001" &
MINIO_PID=$!

echo "waiting for minio to start"

# Wait until MinIO is reachable
until mc alias set local "$MINIO_ENDPOINT" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"; do
  echo "still waiting..."
  sleep 2
done

echo "minio started. Running initialization..."

echo $(mc admin info local)

mc mb local/uploads || true
mc mb local/processed || true

# Set policies
mc anonymous set none local/uploads || true
mc anonymous set download local/processed || true

# Optional: create app user
mc admin user add local appuser apppassword || true
mc admin policy attach local readwrite --user appuser || true

echo "Initialization complete"

# Bring MinIO back to foreground
wait $MINIO_PID