# Azure Windows Server Deploy

Target VM:

```text
Public IP: 20.86.120.120
DNS: srvos-2526s2-ammarnajjar-b513e.westeurope.cloudapp.azure.com
OS: Windows Server
Size: Standard D4s v3
```

## Azure Ports

Open inbound TCP ports in Azure Networking:

```text
443
8443
5000
```

Suggested rule:

```text
Destination port ranges: 443,8443,5000
Protocol: TCP
Action: Allow
Priority: 100
Name: MeshConnect-Ports
```

## Server Setup

Copy this repository to:

```text
C:\meshconnect
```

Then run PowerShell as Administrator:

```powershell
cd "C:\meshconnect"
.\scripts\setup-azure-windows.ps1
```

Alternative one-click script:

```powershell
Set-ExecutionPolicy -ExecutionPolicy Bypass -Scope Process -Force
cd "C:\meshconnect"
.\scripts\MeshConnect-Setup.ps1
```

If WSL is installed for the first time, reboot the VM, then run the script again.

## URLs

```text
Dashboard: https://20.86.120.120:8443
API:       https://20.86.120.120:443/api
WebSocket: wss://20.86.120.120:443/ws
```

Full link reference: [Azure Links](AZURE_LINKS.md).
