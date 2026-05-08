# Run as Administrator on the Azure Windows Server VM.

$ErrorActionPreference = "Stop"

$ProjectName = "meshconnect"
$WindowsProjectRoot = "C:\meshconnect"
$WslProjectRoot = "/mnt/c/meshconnect"
$DashboardUrl = "https://20.86.120.120:8443"

Write-Host "Starting MeshConnect setup on Azure Windows Server..." -ForegroundColor Green

Write-Host "Creating project directory: $WindowsProjectRoot" -ForegroundColor Yellow
New-Item -ItemType Directory -Force -Path $WindowsProjectRoot | Out-Null

Write-Host "Installing WSL2 with Ubuntu 22.04..." -ForegroundColor Yellow
wsl --install -d Ubuntu-22.04

Write-Host "WSL install was requested. If this is the first WSL install, reboot the VM, copy the project to $WindowsProjectRoot, then run this script again." -ForegroundColor Cyan

Write-Host "Installing Docker inside Ubuntu WSL..." -ForegroundColor Yellow
wsl bash -lc @"
set -e
sudo apt update
sudo apt upgrade -y
curl -fsSL https://get.docker.com | sudo sh
sudo apt install -y docker-compose-plugin git curl openssl
sudo usermod -aG docker `$USER || true
mkdir -p $WslProjectRoot/{certs,data/files,logs,backups}
cd $WslProjectRoot
sudo docker compose build
sudo docker compose up -d
sudo docker compose ps
"@

Write-Host "MeshConnect setup command completed." -ForegroundColor Green
Write-Host "Dashboard: $DashboardUrl" -ForegroundColor Cyan
