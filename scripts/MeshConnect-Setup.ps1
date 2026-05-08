<#
.SYNOPSIS
    MeshConnect System - One-Click Setup for Azure VM
.DESCRIPTION
    Complete setup script for MeshConnect on Azure Windows Server VM.
    Run as Administrator on the Azure VM.
.NOTES
    Requires: Azure VM with Windows Server and Administrator PowerShell.
#>

#Requires -RunAsAdministrator

$ADMIN_PASSWORD = "Admin@123!"
$VPS_IP = "20.86.120.120"
$DOMAIN = "srvos-2526s2-ammarnajjar-b513e.westeurope.cloudapp.azure.com"
$PROJECT_ROOT = "C:\meshconnect"
$WSL_PROJECT_ROOT = "/mnt/c/meshconnect"

function Write-ColorOutput($ForegroundColor) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    if ($args) {
        Write-Output $args
    }
    $host.UI.RawUI.ForegroundColor = $fc
}

function Write-Step($message) {
    Write-ColorOutput Green "`n========================================"
    Write-ColorOutput Green "  $message"
    Write-ColorOutput Green "========================================`n"
}

function Write-Info($message) {
    Write-ColorOutput Yellow "INFO: $message"
}

function Write-Success($message) {
    Write-ColorOutput Green "OK: $message"
}

function Write-Failure($message) {
    Write-ColorOutput Red "ERROR: $message"
}

function Step1-OpenAzurePorts {
    Write-Step "Step 1: Open local Windows firewall ports"

    try {
        New-NetFirewallRule -DisplayName "MeshConnect-HTTPS" -Direction Inbound -Protocol TCP -LocalPort 443 -Action Allow -ErrorAction SilentlyContinue | Out-Null
        New-NetFirewallRule -DisplayName "MeshConnect-Dashboard" -Direction Inbound -Protocol TCP -LocalPort 8443 -Action Allow -ErrorAction SilentlyContinue | Out-Null
        New-NetFirewallRule -DisplayName "MeshConnect-WebSocket" -Direction Inbound -Protocol TCP -LocalPort 5000 -Action Allow -ErrorAction SilentlyContinue | Out-Null

        Write-Success "Local firewall ports opened: 443, 8443, 5000"
        Write-Info "Also open these ports in Azure Portal: Networking -> Add inbound port rule -> 443,8443,5000"
    } catch {
        Write-Failure "Failed to open local ports: $_"
    }
}

function Step2-InstallWSL {
    Write-Step "Step 2: Install WSL2"

    $wslInstalled = Get-Command wsl -ErrorAction SilentlyContinue

    if (-not $wslInstalled) {
        Write-Info "Installing WSL2 with Ubuntu 22.04..."
        wsl --install -d Ubuntu-22.04
        Write-Success "WSL install requested"
        Write-Info "If this is the first WSL install, reboot the VM and run this script again."
    } else {
        Write-Success "WSL is already installed"
        wsl --version
    }
}

function Step3-InstallDocker {
    Write-Step "Step 3: Install Docker inside WSL"

    New-Item -ItemType Directory -Force -Path $PROJECT_ROOT | Out-Null

    $dockerScript = @'
#!/bin/bash
set -e

echo "Updating packages..."
sudo apt update -y

echo "Installing Docker..."
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER || true

echo "Installing Docker Compose plugin..."
sudo apt install -y docker-compose-plugin git curl openssl

docker --version
docker compose version
'@

    $dockerScript | Out-File -FilePath "$PROJECT_ROOT\install-docker.sh" -Encoding UTF8
    wsl bash "$WSL_PROJECT_ROOT/install-docker.sh"

    Write-Success "Docker install command completed"
}

function Step4-PrepareProject {
    Write-Step "Step 4: Prepare MeshConnect project directories"

    $folders = @(
        "$PROJECT_ROOT\certs",
        "$PROJECT_ROOT\data",
        "$PROJECT_ROOT\data\files",
        "$PROJECT_ROOT\logs",
        "$PROJECT_ROOT\backups",
        "$PROJECT_ROOT\server",
        "$PROJECT_ROOT\dashboard",
        "$PROJECT_ROOT\dashboard\public",
        "$PROJECT_ROOT\client-windows"
    )

    foreach ($folder in $folders) {
        New-Item -ItemType Directory -Force -Path $folder | Out-Null
    }

    Write-Success "Project directories are ready"
    Write-Info "Copy the MeshConnect repository files into $PROJECT_ROOT before building."
}

function Step5-BuildAndRun {
    Write-Step "Step 5: Build and run MeshConnect"

    $buildScript = @"
#!/bin/bash
set -e
cd $WSL_PROJECT_ROOT

echo "Building containers..."
sudo docker compose build

echo "Starting containers..."
sudo docker compose up -d

echo "Status:"
sudo docker compose ps
"@

    $buildScript | Out-File -FilePath "$PROJECT_ROOT\build.sh" -Encoding UTF8
    wsl bash "$WSL_PROJECT_ROOT/build.sh"

    Write-Success "Build and run command completed"
}

function Step6-ShowResults {
    Write-Step "MeshConnect setup complete"

    Write-Host ""
    Write-Host "Dashboard:" -ForegroundColor Yellow
    Write-Host "  https://$VPS_IP`:8443" -ForegroundColor White
    Write-Host "  https://$DOMAIN`:8443" -ForegroundColor White
    Write-Host ""
    Write-Host "API:" -ForegroundColor Yellow
    Write-Host "  https://$VPS_IP`:443/api" -ForegroundColor White
    Write-Host ""
    Write-Host "WebSocket:" -ForegroundColor Yellow
    Write-Host "  wss://$VPS_IP`:443/ws" -ForegroundColor White
    Write-Host ""
    Write-Host "Login:" -ForegroundColor Yellow
    Write-Host "  username: admin" -ForegroundColor White
    Write-Host "  password: change-me" -ForegroundColor White
    Write-Host ""
}

Clear-Host

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  MeshConnect System - One-Click Setup" -ForegroundColor Green
Write-Host "  Azure VM Edition" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "IP: $VPS_IP" -ForegroundColor Gray
Write-Host "Domain: $DOMAIN" -ForegroundColor Gray
Write-Host "Project: $PROJECT_ROOT" -ForegroundColor Gray
Write-Host ""

$continue = Read-Host "Continue? (y/n)"
if ($continue -ne 'y') {
    exit
}

Step1-OpenAzurePorts
Step2-InstallWSL
Step3-InstallDocker
Step4-PrepareProject
Step5-BuildAndRun
Step6-ShowResults

Read-Host "Press Enter to exit"
