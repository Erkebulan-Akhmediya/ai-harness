FROM debian:12.15-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends git gh ca-certificates curl tree \
 && rm -rf /var/lib/apt/lists/*
