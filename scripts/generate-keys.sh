#!/bin/bash

# Generate RSA Private and Public Key Pair for JWT
# This script generates a 2048-bit RSA key pair for JWT signing

echo "Generating RSA key pair for JWT..."

# Create keys directory if it doesn't exist
KEYS_DIR="keys"
if [ ! -d "$KEYS_DIR" ]; then
    mkdir -p "$KEYS_DIR"
    echo "Created keys directory"
fi

# Generate private key (2048-bit RSA)
echo "Generating private key..."
openssl genrsa -out "$KEYS_DIR/jwt_private_key.pem" 2048

if [ $? -eq 0 ]; then
    echo "Private key generated successfully: $KEYS_DIR/jwt_private_key.pem"
else
    echo "Failed to generate private key" >&2
    exit 1
fi

# Generate public key from private key
echo "Generating public key..."
openssl rsa -pubout -in "$KEYS_DIR/jwt_private_key.pem" -out "$KEYS_DIR/jwt_public_key.pem"

if [ $? -eq 0 ]; then
    echo "Public key generated successfully: $KEYS_DIR/jwt_public_key.pem"
else
    echo "Failed to generate public key" >&2
    exit 1
fi

echo ""
echo "Key pair generated successfully!"
echo "Private key: $KEYS_DIR/jwt_private_key.pem"
echo "Public key: $KEYS_DIR/jwt_public_key.pem"
echo ""
echo "IMPORTANT: Keep the private key secure and never commit it to version control!"
echo "Add the keys directory to your .gitignore file."

# Make the script executable
chmod +x "$0"