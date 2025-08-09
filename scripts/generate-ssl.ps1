# Generate SSL certificates for development
# This script creates self-signed certificates for local development on Windows

param(
    [string]$Domain = "localhost",
    [int]$Days = 365
)

$SSLDir = "config\nginx\ssl"
$CertFile = "$SSLDir\cert.pem"
$KeyFile = "$SSLDir\key.pem"

Write-Host "Generating self-signed SSL certificate for development..." -ForegroundColor Blue

# Create SSL directory if it doesn't exist
if (!(Test-Path $SSLDir)) {
    New-Item -ItemType Directory -Path $SSLDir -Force | Out-Null
}

# Check if OpenSSL is available
$opensslPath = Get-Command openssl -ErrorAction SilentlyContinue
if ($opensslPath) {
    Write-Host "Using OpenSSL to generate certificates..." -ForegroundColor Green
    
    # Generate private key
    & openssl genrsa -out $KeyFile 2048
    
    # Generate certificate
    & openssl req -new -x509 -key $KeyFile -out $CertFile -days $Days -subj "/C=US/ST=State/L=City/O=Organization/CN=$Domain"
    
    Write-Host "SSL certificate generated successfully using OpenSSL!" -ForegroundColor Green
} else {
    Write-Host "OpenSSL not found. Using PowerShell to generate certificates..." -ForegroundColor Yellow
    
    # Create certificate using PowerShell (Windows 10/Server 2016+)
    try {
        $cert = New-SelfSignedCertificate -DnsName $Domain -CertStoreLocation "cert:\LocalMachine\My" -NotAfter (Get-Date).AddDays($Days)
        
        # Export certificate to PEM format
        $certBytes = $cert.Export([System.Security.Cryptography.X509Certificates.X509ContentType]::Cert)
        $certPem = "-----BEGIN CERTIFICATE-----`n" + [System.Convert]::ToBase64String($certBytes, [System.Base64FormattingOptions]::InsertLineBreaks) + "`n-----END CERTIFICATE-----"
        $certPem | Out-File -FilePath $CertFile -Encoding ASCII
        
        # Export private key (this is more complex and requires additional steps)
        Write-Host "Certificate generated and exported to: $CertFile" -ForegroundColor Green
        Write-Host "Note: Private key export requires manual steps in Windows Certificate Manager" -ForegroundColor Yellow
        Write-Host "Alternatively, install OpenSSL for complete certificate generation" -ForegroundColor Yellow
        
        # Clean up certificate from store
        Remove-Item "cert:\LocalMachine\My\$($cert.Thumbprint)" -Force
        
    } catch {
        Write-Error "Failed to generate certificate: $($_.Exception.Message)"
        Write-Host "Please install OpenSSL for certificate generation" -ForegroundColor Red
        Write-Host "Download from: https://slproweb.com/products/Win32OpenSSL.html" -ForegroundColor Yellow
        exit 1
    }
}

Write-Host ""
Write-Host "Certificate: $CertFile" -ForegroundColor Cyan
Write-Host "Private Key: $KeyFile" -ForegroundColor Cyan
Write-Host ""
Write-Host "Note: This is a self-signed certificate for development only." -ForegroundColor Yellow
Write-Host "For production, use certificates from a trusted CA." -ForegroundColor Yellow
Write-Host ""
Write-Host "To install OpenSSL on Windows:" -ForegroundColor Magenta
Write-Host "1. Download from: https://slproweb.com/products/Win32OpenSSL.html" -ForegroundColor White
Write-Host "2. Or use Chocolatey: choco install openssl" -ForegroundColor White
Write-Host "3. Or use Scoop: scoop install openssl" -ForegroundColor White