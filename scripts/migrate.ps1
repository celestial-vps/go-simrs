param(
    [Parameter(Position = 0)]
    [ValidateSet('create-db', 'up', 'down', 'down-all', 'version', 'force', 'drop')]
    [string]$Command = 'up',
    [string]$Arg = ''
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

# Muat .env
Get-Content (Join-Path $root '.env') | ForEach-Object {
    if ($_ -match '^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)\s*$') {
        [Environment]::SetEnvironmentVariable($Matches[1], $Matches[2], 'Process')
    }
}

$migrate = Get-Command migrate -ErrorAction SilentlyContinue
if (-not $migrate) {
    $goBin = Join-Path $env:USERPROFILE 'go\bin\migrate.exe'
    if (Test-Path $goBin) { $migrate = $goBin } else {
        Write-Error "golang-migrate belum terpasang. Jalankan: go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    }
} else { $migrate = $migrate.Source }

$user = [Uri]::EscapeDataString($env:DB_USER)
$pass = [Uri]::EscapeDataString($env:DB_PASSWORD)
$dbUrl = "postgres://${user}:${pass}@$($env:DB_HOST):$($env:DB_PORT)/$($env:DB_NAME)?sslmode=$($env:DB_SSLMODE)"

if ($Command -eq 'create-db') {
    $psql = (Get-Command psql -ErrorAction SilentlyContinue)
    if (-not $psql) {
        $found = Get-ChildItem 'C:\Program Files\PostgreSQL' -Recurse -Filter psql.exe -ErrorAction SilentlyContinue | Select-Object -First 1
        if (-not $found) { Write-Error 'psql.exe tidak ditemukan. Tambahkan folder bin PostgreSQL ke PATH.' }
        $psqlPath = $found.FullName
    } else { $psqlPath = $psql.Source }
    $env:PGPASSWORD = $env:DB_PASSWORD
    $exists = & $psqlPath -h $env:DB_HOST -p $env:DB_PORT -U $env:DB_USER -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$($env:DB_NAME)'"
    if ($exists -eq '1') { Write-Host "Database $($env:DB_NAME) sudah ada." }
    else {
        & $psqlPath -h $env:DB_HOST -p $env:DB_PORT -U $env:DB_USER -d postgres -c "CREATE DATABASE $($env:DB_NAME) ENCODING 'UTF8'"
        Write-Host "Database $($env:DB_NAME) dibuat."
    }
    exit 0
}

# golang-migrate di Windows tidak menerima path absolut ber-drive, pakai path relatif dari root proyek
switch ($Command) {
    'up'       { & $migrate -path migrations -database $dbUrl up }
    'down'     { & $migrate -path migrations -database $dbUrl down 1 }
    'down-all' { & $migrate -path migrations -database $dbUrl down -all }
    'version'  { & $migrate -path migrations -database $dbUrl version }
    'force'    { & $migrate -path migrations -database $dbUrl force $Arg }
    'drop'     { & $migrate -path migrations -database $dbUrl drop -f }
}
exit $LASTEXITCODE
