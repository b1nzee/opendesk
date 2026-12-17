@echo off
setlocal

set "ENVIRONMENT=%~1"

if "%ENVIRONMENT%"=="development" (
    set "CONTAINER=opendesk-postgres"
    set "DB_USER=opendesk"
    set "DB_NAME=opendesk"
) else if "%ENVIRONMENT%"=="test" (
    set "CONTAINER=opendesk-postgres-test"
    set "DB_USER=opendesk_test"
    set "DB_NAME=opendesk_test"
) else (
    echo Usage: provision-db.cmd development^|test
    exit /b 1
)

echo Provisioning %ENVIRONMENT% database...

docker exec -i "%CONTAINER%" psql -X -v ON_ERROR_STOP=1 -U "%DB_USER%" -d "%DB_NAME%" < "%~dp0postgres\roles.sql"
if errorlevel 1 exit /b 1

docker exec -i "%CONTAINER%" psql -X -v ON_ERROR_STOP=1 -U "%DB_USER%" -d "%DB_NAME%" < "%~dp0postgres\grants.sql"
if errorlevel 1 exit /b 1

echo Database roles and permissions provisioned successfully.
