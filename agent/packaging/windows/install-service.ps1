#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Instala Samba Media Agent como servicio de Windows (inicio automático).
.DESCRIPTION
    Crea el archivo de configuración (SAMBA_* en formato KEY=VALUE) con ACL
    restringida, instala el servicio vía `samba-agent.exe -install-service`
    (recuperación automática ante fallos + Event Log) y opcionalmente lo inicia.
.EXAMPLE
    .\install-service.ps1 -ApiUrl https://api.example.com -EnrollmentCode 123456 -Start
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$ApiUrl,

    [string]$BinaryPath = (Join-Path $PSScriptRoot '..\..\..\bin\samba-agent.exe'),

    [string]$InstallDir = (Join-Path $env:ProgramData 'SambaMedia'),

    [string]$StateDir = '',

    [string]$EnvFile = '',

    [string]$EnrollmentCode = '',

    [string]$CommandKeyId = 'dev-1',

    [string]$CommandPublicKey = '',

    [string]$Interval = '30s',

    [string]$Version = '0.1.0',

    [switch]$Force,

    [switch]$Start
)

$ErrorActionPreference = 'Stop'
$ServiceName = 'SambaMediaAgent'

if ([string]::IsNullOrWhiteSpace($StateDir)) {
    $StateDir = Join-Path $InstallDir 'agent'
}
if ([string]::IsNullOrWhiteSpace($EnvFile)) {
    $EnvFile = Join-Path $InstallDir 'agent.env'
}

$BinaryPath = [System.IO.Path]::GetFullPath($BinaryPath)
if (-not (Test-Path -LiteralPath $BinaryPath -PathType Leaf)) {
    throw "Binario no encontrado: $BinaryPath. Compila con: `$env:GOOS='windows'; go build -o bin/samba-agent.exe ./agent/cmd/samba-agent"
}

function Set-PrivateAcl {
    param(
        [Parameter(Mandatory = $true)][string]$Path,
        [switch]$IsDirectory
    )
    if ($IsDirectory) {
        $acl = New-Object System.Security.AccessControl.DirectorySecurity
        $inherit = [System.Security.AccessControl.InheritanceFlags]'ContainerInherit, ObjectInherit'
    } else {
        $acl = New-Object System.Security.AccessControl.FileSecurity
        $inherit = [System.Security.AccessControl.InheritanceFlags]'None'
    }
    $acl.SetAccessRuleProtection($true, $false)
    foreach ($identity in @('NT AUTHORITY\SYSTEM', 'BUILTIN\Administrators')) {
        $rule = New-Object System.Security.AccessControl.FileSystemAccessRule(
            $identity,
            [System.Security.AccessControl.FileSystemRights]'FullControl',
            $inherit,
            [System.Security.AccessControl.PropagationFlags]'None',
            [System.Security.AccessControl.AccessControlType]'Allow'
        )
        $acl.AddAccessRule($rule)
    }
    Set-Acl -LiteralPath $Path -AclObject $acl
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path $StateDir | Out-Null
Set-PrivateAcl -Path $StateDir -IsDirectory

if ((Test-Path -LiteralPath $EnvFile) -and -not $Force) {
    throw "El archivo $EnvFile ya existe. Usa -Force para reemplazarlo o elimínalo antes de reinstalar."
}

$lines = @(
    '# Samba Media Agent - configuracion del servicio Windows',
    '# Tras el primer enrolamiento elimina SAMBA_ENROLLMENT_CODE y reinicia el servicio.',
    "SAMBA_API_URL=$ApiUrl",
    "SAMBA_AGENT_STATE_DIR=$StateDir",
    "SAMBA_AGENT_INTERVAL=$Interval",
    "SAMBA_AGENT_VERSION=$Version",
    "SAMBA_COMMAND_KEY_ID=$CommandKeyId",
    "SAMBA_COMMAND_PUBLIC_KEY=$CommandPublicKey"
)
if (-not [string]::IsNullOrWhiteSpace($EnrollmentCode)) {
    $lines += "SAMBA_ENROLLMENT_CODE=$EnrollmentCode"
}
Set-Content -LiteralPath $EnvFile -Value $lines -Encoding UTF8
Set-PrivateAcl -Path $EnvFile

& $BinaryPath -env-file $EnvFile -install-service
if ($LASTEXITCODE -ne 0) {
    throw "samba-agent -install-service falló con código de salida $LASTEXITCODE"
}

if ($Start) {
    Start-Service -Name $ServiceName
    $deadline = (Get-Date).AddSeconds(15)
    do {
        Start-Sleep -Milliseconds 500
        $svc = Get-Service -Name $ServiceName
    } while ($svc.Status -ne [System.ServiceProcess.ServiceControllerStatus]::Running -and (Get-Date) -lt $deadline)
    if ($svc.Status -ne [System.ServiceProcess.ServiceControllerStatus]::Running) {
        throw "El servicio no quedó Running (estado: $($svc.Status)). Revisa el Visor de eventos (Aplicación, origen $ServiceName)."
    }
    Write-Host "Servicio $ServiceName instalado y en ejecución."
} else {
    Write-Host "Servicio $ServiceName instalado. Configuración: $EnvFile"
    Write-Host "Inícialo con: Start-Service $ServiceName"
}
Write-Host "Recuerda quitar SAMBA_ENROLLMENT_CODE de $EnvFile después del primer enrolamiento."
