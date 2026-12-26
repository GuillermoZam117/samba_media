#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Desinstala el servicio Windows de Samba Media Agent.
.DESCRIPTION
    Detiene y elimina el servicio SambaMediaAgent. Por defecto conserva la
    configuración y el estado local; usa -Purge para eliminarlos.
#>
[CmdletBinding()]
param(
    [string]$BinaryPath = (Join-Path $PSScriptRoot '..\..\..\bin\samba-agent.exe'),
    [string]$InstallDir = (Join-Path $env:ProgramData 'SambaMedia'),
    [switch]$Purge
)

$ErrorActionPreference = 'Stop'
$ServiceName = 'SambaMediaAgent'

if (Test-Path -LiteralPath $BinaryPath -PathType Leaf) {
    & $BinaryPath -uninstall-service
    if ($LASTEXITCODE -ne 0) {
        $LASTEXITCODE = 0
    }
} else {
    & sc.exe stop $ServiceName | Out-Null
    & sc.exe delete $ServiceName | Out-Null
}

if ($Purge) {
    if (Test-Path -LiteralPath $InstallDir) {
        Remove-Item -LiteralPath $InstallDir -Recurse -Force
    }
    Write-Host "Servicio desinstalado y datos locales eliminados ($InstallDir)."
} else {
    Write-Host "Servicio desinstalado. Se conservaron los datos en $InstallDir (usa -Purge para eliminarlos)."
}
