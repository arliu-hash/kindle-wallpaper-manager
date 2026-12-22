#!/bin/sh
# Name: 壁纸管理
# Author: KPW6
# Icon: ICON_DATA
# DontUseFBInk

APP=/mnt/us/extensions/pw6-gallery
SS=/mnt/us/extensions/custom-screensaver
export DISPLAY=:0 GOMEMLIMIT=80MiB GOMAXPROCS=2
cd / || exit 1
umask 077
(
    chmod +x "$APP/gallery" "$SS/bin/screensaver_draw" "$SS/bin/fbink_hf" 2>/dev/null || :
    "$APP/gallery"
) >"$APP/last.log" 2>&1 && exit 0

if [ -x "$SS/bin/fbink_hf" ]; then
    "$SS/bin/fbink_hf" -p -m -M -S 4 -B WHITE -C BLACK -w "Wallpaper Manager
See pw6-gallery/last.log" >/dev/null 2>&1
    sleep 2
    xrefresh >/dev/null 2>&1
fi
exit 1
