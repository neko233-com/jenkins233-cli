#!/bin/bash
set -e

JENKINS_URL="http://localhost:8080"
JENKINS_USER="admin"
JENKINS_PASS="admin123"

echo "Starting Jenkins..."
docker-compose -f docker/docker-compose.yml up -d

echo "Waiting for Jenkins to be ready..."
for i in $(seq 1 60); do
    if curl -s -o /dev/null -w "%{http_code}" "$JENKINS_URL/login" | grep -q "200"; then
        echo "Jenkins is ready!"
        break
    fi
    if [ $i -eq 60 ]; then
        echo "Jenkins failed to start"
        docker-compose -f docker/docker-compose.yml logs
        exit 1
    fi
    sleep 2
done

echo "Running tests..."
go test ./... -tags=integration -v

echo "Stopping Jenkins..."
docker-compose -f docker/docker-compose.yml down