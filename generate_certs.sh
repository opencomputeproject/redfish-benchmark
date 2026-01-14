#!/bin/bash
set -e

export IP="SERVER_IP_HERE"

# openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=company"
# openssl req -x509 -newkey rsa:2048 -keyout key.pem -out cert.pem -days 365 -nodes -subj "/CN=company"
openssl req -x509 -newkey rsa:2048 -keyout key.pem -out cert.pem -days 365 -nodes -addext "subjectAltName = IP:${IP}" -subj "/CN=company"

mv cert.pem key.pem certs/
