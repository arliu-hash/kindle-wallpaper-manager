@echo off
setlocal
pushd "%~dp0src" || exit /b 1
where go >nul 2>&1 || (echo Go 1.23 or newer is needed. & goto fail)
set "GOTOOLCHAIN=local"
set "GOWORK=off"
set "GOPROXY=off"
set "CGO_ENABLED=0"
set "GOOS=windows"
set "GOARM="
set "GOARCH="
set "LAUNCHER=1"
go test -mod=vendor -run "^TestLauncher$" -count=1 . || goto fail
set "LAUNCHER="
go test -mod=vendor -count=1 ./cmd/wallpaper || goto fail
go build -mod=vendor -buildvcs=false -trimpath -o "..\Kindle-Wallpaper.exe" ./cmd/wallpaper || goto fail
set "GOOS=linux"
set "GOARCH=arm"
set "GOARM=7"
go build -mod=vendor -buildvcs=false -trimpath -ldflags="-s -w" -o "..\Kindle\extensions\pw6-gallery\gallery" . || goto fail
echo Built Kindle-Wallpaper.exe for Windows and the Kindle folder for the reader.
popd
exit /b 0
:fail
echo Build failed. Do not copy partial outputs.
popd
exit /b 1
