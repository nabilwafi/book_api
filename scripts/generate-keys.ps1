# Generate RSA Private and Public Key Pair for JWT
# This script generates a 2048-bit RSA key pair for JWT signing

Write-Host "Generating RSA key pair for JWT..."

# Create keys directory if it doesn't exist
$keysDir = "keys"
if (!(Test-Path $keysDir)) {
    New-Item -ItemType Directory -Path $keysDir
    Write-Host "Created keys directory"
}

# Generate private key (2048-bit RSA)
Write-Host "Generating private key..."
openssl genrsa -out "$keysDir\jwt_private_key.pem" 2048

if ($LASTEXITCODE -eq 0) {
    Write-Host "Private key generated successfully: $keysDir\jwt_private_key.pem"
} else {
    Write-Error "Failed to generate private key"
    exit 1
}

# Generate public key from private key
Write-Host "Generating public key..."
openssl rsa -pubout -in "$keysDir\jwt_private_key.pem" -out "$keysDir\jwt_public_key.pem"

if ($LASTEXITCODE -eq 0) {
    Write-Host "Public key generated successfully: $keysDir\jwt_public_key.pem"
} else {
    Write-Error "Failed to generate public key"
    exit 1
}

Write-Host "\nKey pair generated successfully!"
Write-Host "Private key: $keysDir\jwt_private_key.pem"
Write-Host "Public key: $keysDir\jwt_public_key.pem"
Write-Host "\nIMPORTANT: Keep the private key secure and never commit it to version control!"
Write-Host "Add the keys directory to your .gitignore file."