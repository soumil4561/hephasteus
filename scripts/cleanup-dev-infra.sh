#!/usr/bin/env sh
set -e

export PUBSUB_EMULATOR_HOST=localhost:8085
export GCP_PROJECT_ID=my-project

echo "Cleaning up local dev environment..."

# deactivate venv if active
if [ -n "$VIRTUAL_ENV" ]; then
  echo "Deactivating venv..."
  deactivate || true
fi

# remove venv directory
if [ -d "venv" ]; then
  echo "Removing venv folder..."
  rm -rf venv
fi

# stop running docker emulator (if exists)
if docker ps --format '{{.Names}}' | grep -q '^pubsub-emulator$'; then
  echo "Stopping Pub/Sub emulator container..."
  docker stop pubsub-emulator
else
  echo "No emulator container running."
fi

# (optional) remove the docker image
# docker rmi gcr.io/google.com/cloudsdktool/google-cloud-cli:540.0.0-emulators || true

# unset emulator env vars
unset PUBSUB_EMULATOR_HOST
unset GCP_PROJECT_ID

echo "Cleanup complete!"
