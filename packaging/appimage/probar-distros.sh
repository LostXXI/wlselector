#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# packaging/appimage/probar-distros.sh — prueba el AppImage en contenedores de varias distribuciones (Docker o Podman),
# sin tocar tu sistema:
#
#   sh packaging/appimage/probar-distros.sh dist/WLSelector-….AppImage [distro…]
#
# En cada una instala lo que trae cualquier escritorio (gráficos, Wayland, X11, fuentes, glib, D-Bus) y comprueba:
#   1. que el AppImage arranca (--version) y la línea de órdenes responde (cli status);
#   2. que a ningún programa ni biblioteca suyo le falta nada (ldd, con las bibliotecas de esa distribución);
#   3. que la ventana abre sin errores de QML (sin pantalla: Qt «offscreen», 8 segundos);
#   4. que los programas del fondo arrancan (mpv, ffmpeg, mpvpaper, swaybg, awww…) y ffmpeg decodifica un vídeo;
#   5. que las escenas se dibujan con el Mesa de esa distribución (por software, llvmpipe): un fotograma suelto y la
#      escena en vivo por la tubería que lee mpv. Hacen falta los archivos de Wallpaper Engine (los de WLSelector,
#      ~/.local/share/wlselector/wallpaper-engine/assets, o WLSEL_WE=carpeta) y una escena (WLSEL_ESCENA=carpeta;
#      sin ella, la primera de ~/Pictures/nekowallpapers). Se montan solo para leer; sin ellos, este paso se salta.
# Sin argumentos de distro, las prueba todas. Un resumen al final; el detalle, en build/pruebas-distros/<distro>.log.

set -u
DIR=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
IMG=${1:?uso: probar-distros.sh <AppImage> [distro…]}
IMG=$(readlink -f "$IMG")
shift
[ -f "$IMG" ] || { echo "no existe $IMG" >&2; exit 1; }
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then C=docker; else C=podman; fi
LOGS=$DIR/build/pruebas-distros
mkdir -p "$LOGS/fotogramas"  # (los de las escenas, para verlos: <distro>-suelto.png y <distro>-vivo.png)

# imagen y orden para instalar lo básico de un escritorio, por distribución.
imagen() {
    case "$1" in
        ubuntu-20.04) echo ubuntu:20.04 ;;
        mint-20) echo linuxmintd/mint20.3-amd64 ;;
        debian-11) echo debian:11 ;;
        rocky-9) echo rockylinux/rockylinux:9 ;;
        opensuse-leap-15) echo opensuse/leap:15.6 ;;
        ubuntu-22.04) echo ubuntu:22.04 ;;
        ubuntu-24.04) echo ubuntu:24.04 ;;
        ubuntu-26.04) echo ubuntu:26.04 ;;
        mint-21) echo linuxmintd/mint21.3-amd64 ;;
        mint-22) echo linuxmintd/mint22.1-amd64 ;;
        kali) echo kalilinux/kali-rolling ;;
        debian-12) echo debian:12 ;;
        debian-13) echo debian:13 ;;
        fedora) echo fedora:latest ;;
        opensuse-tumbleweed) echo opensuse/tumbleweed ;;
        opensuse-leap-16) echo opensuse/leap:16.0 ;;
        arch) echo archlinux:latest ;;
        cachyos) echo cachyos/cachyos:latest ;;
        manjaro) echo manjarolinux/base:latest ;;
        almalinux-10) echo almalinux:10 ;;
        rocky-10) echo rockylinux/rockylinux:10 ;;
        centos-stream-10) echo quay.io/centos/centos:stream10 ;;
        openeuler) echo openeuler/openeuler:24.03-lts ;;
        mageia) echo mageia:cauldron ;;
        openmandriva) echo openmandriva/cooker:latest ;;
        almalinux-9) echo almalinux:9 ;;
        slackware-current) echo aclemons/slackware:current ;;
        slackware-15.0) echo aclemons/slackware:15.0 ;;
        void) echo ghcr.io/void-linux/void-glibc-full:latest ;;
        *) return 1 ;;
    esac
}
preparar() {
    case "$1" in
        # (Debian 11 ya no está en los servidores de siempre: se usa el archivo de Debian)
        debian-11) echo 'export DEBIAN_FRONTEND=noninteractive; echo "deb http://archive.debian.org/debian bullseye main" > /etc/apt/sources.list; rm -f /etc/apt/sources.list.d/*; apt-get -o Acquire::Check-Valid-Until=false update -qq; apt-get install -y -qq --no-install-recommends libegl1 libgl1 libwayland-client0 libwayland-egl1 libwayland-cursor0 libx11-6 libx11-xcb1 libxcb1 libxext6 libxrender1 libfontconfig1 libfreetype6 fonts-dejavu-core libglib2.0-0 libdbus-1-3 libdrm2 libgbm1 libharfbuzz0b libexpat1 zlib1g libudev1 xkb-data libgl1-mesa-dri libegl-mesa0 file >/dev/null' ;;
        ubuntu-*|debian-*|mint-*|kali) echo 'export DEBIAN_FRONTEND=noninteractive; apt-get update -qq && apt-get install -y -qq --no-install-recommends libegl1 libgl1 libwayland-client0 libwayland-egl1 libwayland-cursor0 libx11-6 libx11-xcb1 libxcb1 libxext6 libxrender1 libfontconfig1 libfreetype6 fonts-dejavu-core libglib2.0-0 libdbus-1-3 libdrm2 libgbm1 libharfbuzz0b libexpat1 zlib1g libudev1 xkb-data libgl1-mesa-dri libegl-mesa0 file >/dev/null' ;;
        fedora|almalinux-*|rocky-9) echo 'dnf install -y -q mesa-libEGL mesa-libGL libwayland-client libwayland-egl libwayland-cursor libX11 libX11-xcb libxcb libXext libXrender fontconfig freetype dejavu-sans-fonts glib2 dbus-libs libdrm mesa-libgbm harfbuzz expat zlib systemd-libs xkeyboard-config mesa-dri-drivers file findutils >/dev/null' ;;
        opensuse-*) echo 'zypper -q -n install --no-recommends Mesa-libEGL1 Mesa-libGL1 libwayland-client0 libwayland-egl1 libwayland-cursor0 libX11-6 libX11-xcb1 libxcb1 libXext6 libXrender1 fontconfig libfreetype6 dejavu-fonts glib2-tools libglib-2_0-0 libdbus-1-3 libdrm2 libgbm1 libharfbuzz0 libexpat1 libz1 libudev1 xkeyboard-config Mesa-dri file findutils >/dev/null' ;;
        # (Manjaro y CachyOS: las de Arch; CachyOS además con sus paquetes optimizados. Sin pedir zlib: CachyOS trae
        # zlib-ng-compat, que choca con ella, y en todas ya viene instalada.)
        arch|cachyos|manjaro) echo 'pacman-key --init >/dev/null 2>&1; pacman-key --populate >/dev/null 2>&1; pacman -Syu --noconfirm --needed mesa libglvnd wayland libx11 libxcb libxext libxrender fontconfig freetype2 ttf-dejavu glib2 dbus libdrm harfbuzz expat systemd-libs xkeyboard-config file >/dev/null' ;;
        # Las demás de RPM: por el nombre de cada biblioteca, que es igual en todas (los paquetes se llaman distinto). Todo
        # de una vez (de una en una, con servidores lentos como el de openEuler, tardaba horas); lo que no exista se salta.
        almalinux-10|rocky-10|centos-stream-10|openeuler|mageia|openmandriva) echo "$RPM_LIBS" ;;
        # Slackware no resuelve dependencias: la mayoría la instala entera. Aquí, las series de bibliotecas (l), X11 (x)
        # y las bases (a, ap), como una instalación completa sin escritorios; y llvm (de la serie d, la pide Mesa).
        slackware-*) echo 'slackpkg -batch=on -default_answer=y update gpg >/dev/null 2>&1; slackpkg -batch=on -default_answer=y update >/dev/null 2>&1; slackpkg -batch=on -default_answer=y install a ap l x llvm >/dev/null 2>&1; command -v file >/dev/null && ls /usr/lib64/libEGL.so.1 >/dev/null' ;;
        void) echo 'xbps-install -Syu xbps >/dev/null 2>&1; xbps-install -Syu >/dev/null 2>&1; for p in bash mesa mesa-dri libEGL libGL wayland libX11 libxcb libXext libXrender fontconfig freetype dejavu-fonts-ttf glib dbus-libs libdrm harfbuzz expat zlib libudev xkeyboard-config file findutils; do xbps-install -y $p >/dev/null 2>&1 || true; done' ;;
    esac
}

RPM_LIBS='G=dnf; command -v dnf >/dev/null || G=yum; L="libEGL.so.1()(64bit) libGL.so.1()(64bit) libwayland-client.so.0()(64bit) libwayland-egl.so.1()(64bit) libwayland-cursor.so.0()(64bit) libX11.so.6()(64bit) libX11-xcb.so.1()(64bit) libxcb.so.1()(64bit) libXext.so.6()(64bit) libXrender.so.1()(64bit) libfontconfig.so.1()(64bit) libfreetype.so.6()(64bit) libglib-2.0.so.0()(64bit) libdbus-1.so.3()(64bit) libdrm.so.2()(64bit) libgbm.so.1()(64bit) libharfbuzz.so.0()(64bit) libexpat.so.1()(64bit) libz.so.1()(64bit) libudev.so.1()(64bit) /usr/share/X11/xkb/rules/evdev file findutils"; F="dejavu-sans-fonts fonts-ttf-dejavu dejavu-fonts google-noto-sans-fonts mesa-dri-drivers lib64dri-drivers"; $G install -y -q --skip-unavailable $L $F >/dev/null 2>&1 || $G install -y -q --setopt=strict=0 $L $F >/dev/null 2>&1 || $G install -y -q --skip-broken $L $F >/dev/null 2>&1; for c in $L; do rpm -q --whatprovides "$c" >/dev/null 2>&1 || echo "no se pudo instalar $c"; done; command -v file >/dev/null'

# Lo que se ejecuta dentro (como root, en un contenedor desechable).
PRUEBA='
set -u
fallos=0
mal() { echo "FALLO: $*"; fallos=$((fallos + 1)); }
cd /tmp && cp /prueba/wlselector.AppImage ./w.AppImage && ./w.AppImage --appimage-extract >/dev/null 2>&1 || { echo "FALLO: no se pudo extraer"; exit 1; }
A=/tmp/squashfs-root
export HOME=/tmp/casa XDG_RUNTIME_DIR=/tmp/run APPIMAGE_EXTRACT_AND_RUN=1
mkdir -p $HOME /tmp/run && chmod 700 /tmp/run
echo "== glibc: $(ldd --version 2>&1 | head -1)"
v=$(./w.AppImage cli --version 2>&1) && echo "== $v" || mal "cli --version: $v"
./w.AppImage cli status --json >/tmp/status 2>&1 && echo "== cli status: $(grep -o "\"backend\":\"[^\"]*\"" /tmp/status)" || mal "cli status: $(head -3 /tmp/status)"
# 2. Bibliotecas que faltan (de WLSelector y de los programas del fondo).
faltan=$(find $A/usr -type f \( -name "*.so*" -o -perm -u+x \) ! -path "*/plasma/*" -exec sh -c "file -b \"\$1\" | grep -q ^ELF && ldd \"\$1\" 2>&1 | grep \"not found\" | sed \"s|^|\$1: |\"" _ {} \; | sort -u)
[ -z "$faltan" ] && echo "== bibliotecas: no falta ninguna" || mal "bibliotecas que faltan:
$faltan"
# 3. La ventana, sin pantalla.
QT_QPA_PLATFORM=offscreen timeout 8 ./w.AppImage >/tmp/gui.log 2>&1; s=$?
if [ $s -ne 124 ]; then mal "la ventana se cerró sola (código $s): $(tail -5 /tmp/gui.log)"
elif grep -qiE "qml.*(error|is not a type|not installed|cannot assign)|module .* is not installed|failed to load" /tmp/gui.log; then mal "errores de QML: $(grep -iE "error|not installed|failed" /tmp/gui.log | head -5)"
else echo "== ventana: abierta 8 s sin errores"; fi
# 4. Los programas del fondo (desde la copia que hace WLSelector al arrancar).
H=$(ls -d $HOME/.local/share/wlselector/appimage/herramientas/*/bin 2>/dev/null | head -1)
if [ -z "$H" ]; then mal "WLSelector no copió los programas del fondo"; else
    echo "== programas copiados en ${H#$HOME/}"
    for p in "mpv --version" "ffmpeg -version" "ffprobe -version" "mpvpaper -h" "swaybg -v" "wlr-randr --help" "lswt -h" \
             "awww --version" "xdotool version" "xprop -version" "xrandr --version" "wmctrl --version"; do
        out=$($H/$p 2>&1); s=$?
        if echo "$out" | grep -qE "error while loading|cannot open shared object|symbol lookup error|GLIBC_"; then mal "$p: $(echo "$out" | head -2)"
        else echo "   ok  $p (código $s)"; fi
    done
    $H/ffmpeg -v error -f lavfi -i testsrc2=s=320x240:d=1 -c:v libx264 -y /tmp/p.mp4 && $H/ffmpeg -v error -i /tmp/p.mp4 -f null - \
        && echo "   ok  ffmpeg crea y decodifica H.264" || mal "ffmpeg no crea o no decodifica H.264"
    $H/mpv --no-config --vo=null --ao=null --frames=10 /tmp/p.mp4 >/tmp/mpv.log 2>&1 && echo "   ok  mpv reproduce el vídeo" || mal "mpv: $(tail -3 /tmp/mpv.log)"
    # mpvpaper usa el EGL de Mesa de la distribución, que pide la Wayland con la que se compiló: la del sistema si es
    # la 1.20 o más nueva (la de dentro, si no). Sin pantalla no se puede abrir EGL: se mira cuál carga.
    wl=$(LD_DEBUG=libs $H/mpvpaper -h 2>&1 | grep -o "calling init: [^ ]*libwayland-client[^ ]*" | head -1)
    sis=""; for d in /usr/lib/x86_64-linux-gnu /usr/lib64 /usr/lib /lib/x86_64-linux-gnu /lib64; do
        [ -e "$d/libwayland-client.so.0" ] && { grep -q wl_proxy_marshal_flags "$d/libwayland-client.so.0" && sis=$d; break; }; done
    case "$wl" in
        *appimage/herramientas*) [ -z "$sis" ] && echo "   ok  mpvpaper: Wayland de dentro (la del sistema es antigua o no hay)" \
            || mal "mpvpaper usa la Wayland de dentro, pero la del sistema ($sis) vale: el EGL de Mesa puede no arrancar" ;;
        "") mal "mpvpaper: no se ve qué Wayland carga" ;;
        *) echo "   ok  mpvpaper: Wayland del sistema (${wl#calling init: })" ;;
    esac
fi
# 5. Escenas, con el Mesa de la distribución por software (sin gráfica en el contenedor).
if [ -d /prueba/escena ] && [ -d /prueba/we-assets ]; then
    mkdir -p $HOME/.local/share/wlselector/wallpaper-engine
    ln -s /prueba/we-assets $HOME/.local/share/wlselector/wallpaper-engine/assets
    export LIBGL_ALWAYS_SOFTWARE=1
    tam() { wc -c < "$1" 2>/dev/null || echo 0; }
    ./w.AppImage cli scene frame /prueba/escena --out /tmp/f.png --size 640x360 >/tmp/frame.log 2>&1
    # (un fotograma en negro ocupa 1–2 KB en PNG; uno de verdad, cientos)
    if [ "$(tam /tmp/f.png)" -gt 20000 ]; then echo "   ok  escena: fotograma suelto ($(tam /tmp/f.png) bytes)"
    else mal "escena: fotograma suelto: $(tail -3 /tmp/frame.log)"; fi
    if [ -n "$H" ]; then
        mkfifo /tmp/run/vivo.y4m
        ./w.AppImage cli _scene /prueba/escena --fifo /tmp/run/vivo.y4m --size 640x360 >/tmp/vivo.log 2>&1 &
        P=$!
        timeout 60 $H/ffmpeg -v error -f yuv4mpegpipe -i /tmp/run/vivo.y4m -frames:v 30 -update 1 -y /tmp/v.png >/tmp/vivo-ff.log 2>&1
        kill $P 2>/dev/null; wait $P 2>/dev/null
        cp /tmp/f.png "/salida/$DISTRO-suelto.png" 2>/dev/null; cp /tmp/v.png "/salida/$DISTRO-vivo.png" 2>/dev/null
        if grep -q "vista previa quieta" /tmp/vivo.log; then mal "escena en vivo: no se pudo dibujar: $(head -3 /tmp/vivo.log)"
        elif [ "$(tam /tmp/v.png)" -gt 20000 ]; then echo "   ok  escena en vivo por la tubería (30 fotogramas)"
        else mal "escena en vivo: $(tail -3 /tmp/vivo.log) $(tail -2 /tmp/vivo-ff.log)"; fi
    fi
else
    echo "== escenas: sin probar (faltan los archivos de Wallpaper Engine o la escena)"
fi
echo "== fallos: $fallos"
exit $fallos
'

# Con glibc más antigua que la que pide el AppImage (2.31 desde la base de Ubuntu 20.04), fallan a propósito.
TODAS="ubuntu-20.04 mint-20 debian-11 almalinux-9 rocky-9 opensuse-leap-15 slackware-15.0 ubuntu-22.04 ubuntu-24.04 ubuntu-26.04 mint-21 mint-22 debian-12 debian-13 kali fedora almalinux-10 rocky-10
centos-stream-10 openeuler opensuse-tumbleweed opensuse-leap-16 mageia openmandriva arch cachyos manjaro void
slackware-current"
# Lo de las escenas (paso 5), solo para leer.
WE=${WLSEL_WE:-$HOME/.local/share/wlselector/wallpaper-engine/assets}
ESCENA=${WLSEL_ESCENA:-$(find "$HOME/Pictures/nekowallpapers" -maxdepth 2 -name scene.pkg 2>/dev/null | head -1 | xargs -r -d '\n' dirname)}
CON_ESCENA=""
if [ -d "$WE" ] && [ -n "$ESCENA" ] && [ -d "$ESCENA" ]; then
    CON_ESCENA=1
    echo "escena de prueba: $ESCENA"
else
    echo "(las escenas no se prueban: faltan los archivos de Wallpaper Engine o una escena)"
fi
RESUMEN=""
for d in ${*:-$TODAS}; do
    im=$(imagen "$d") || { echo "distro desconocida: $d (son: $TODAS)" >&2; continue; }
    printf '%-22s ' "$d"
    # Como mucho una hora por distro (un servidor de paquetes lento no deja colgada la prueba entera).
    timeout 3600 $C run --rm --name "wlsel-prueba-$d" --network host -e DISTRO="$d" -v "$IMG:/prueba/wlselector.AppImage:ro" -v "$LOGS/fotogramas:/salida" \
        ${CON_ESCENA:+-v} ${CON_ESCENA:+"$WE:/prueba/we-assets:ro"} ${CON_ESCENA:+-v} ${CON_ESCENA:+"$ESCENA:/prueba/escena:ro"} "$im" sh -c "{ $(preparar "$d"); } >/tmp/preparar.log 2>&1 || { echo 'FALLO: no se pudo preparar el contenedor:'; tail -5 /tmp/preparar.log; exit 99; }
$PRUEBA" \
        > "$LOGS/$d.log" 2>&1
    s=$?
    if [ $s -eq 124 ]; then
        $C rm -f "wlsel-prueba-$d" >/dev/null 2>&1
        r="se pasó de una hora — mira build/pruebas-distros/$d.log"
    elif [ $s -eq 0 ]; then r="bien"; else r="$s fallo(s) — mira build/pruebas-distros/$d.log"; fi
    echo "$r"
    RESUMEN="$RESUMEN$d: $r
"
done
printf '\n%s' "$RESUMEN" > "$LOGS/resumen.txt"
