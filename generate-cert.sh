#!/bin/bash

# Generate self-signed SSL/TLS certificates for development
# These are NOT suitable for production use

echo "Generating self-signed certificates for development..."

# Create certs directory if it doesn't exist
mkdir -p certs

# Generate private key and certificate
openssl req -x509 -newkey rsa:4096 -nodes \
    -keyout certs/server-key.pem \
    -out certs/server-cert.pem \
    -days 365 \
    -subj "/C=US/ST=State/L=City/O=Organization/CN=localhost" \
    -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

echo ""
echo "✓ Certificates generated successfully!"
echo "  Certificate: certs/server-cert.pem"
echo "  Private Key: certs/server-key.pem"
echo ""
echo "⚠️  These are self-signed certificates for DEVELOPMENT ONLY"
echo "⚠️  Your browser will show a security warning - this is expected"
echo "⚠️  For production, use certificates from a trusted CA (e.g., Let's Encrypt)"
echo ""
