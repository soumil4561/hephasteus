#!/usr/bin/env sh
set -e

#setup env vars
export PUBSUB_EMULATOR_HOST=localhost:8085
export GCP_PROJECT_ID=my-project

# pull the docker image 
echo "Pulling emulator image...."
docker pull gcr.io/google.com/cloudsdktool/google-cloud-cli:540.0.0-emulators

# configure and start the emulator
echo "Starting emulator with project id: $GCP_PROJECT_ID in background..."
docker run --rm -d \
  -p 8085:8085 \
  --name pubsub-emulator \
  gcr.io/google.com/cloudsdktool/google-cloud-cli:540.0.0-emulators \
  /bin/bash -c "gcloud beta emulators pubsub start \
  --project=$GCP_PROJECT_ID \
  --host-port='0.0.0.0:8085'"

#create and start venv
echo "Starting venv session..."
python3 -m venv venv
. venv/bin/activate

#install script requirements
echo "Installing script requirements..."
pip install -r ./scripts/requirements.txt

#create required pubsub topics and subscriptions
echo "Creating topics and subscriptions required"
python3 ./scripts/publisher.py $GCP_PROJECT_ID create my-topic-1
python3 ./scripts/subscriber.py $GCP_PROJECT_ID create my-topic-1 my-sub-1

#test that publish is working
echo "Sending test data"
python3 ./scripts/publisher.py $GCP_PROJECT_ID publish my-topic-1

#optional: drop venv
# echo "dropping venv"
# deactivate

echo "Local setup done
Created a pubsub emulator with project: $GCP_PROJECT_ID"
