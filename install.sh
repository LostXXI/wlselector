#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# install.sh — instala las dependencias de WLSelector en Void Linux / neko-void (xbps), Arch / Artix (pacman),
# Debian 13 / Ubuntu 25.04 o posteriores (apt), Fedora (dnf) u openSUSE (zypper) y, si quieres, compila e instala
# el programa para tu usuario. (Con un Qt anterior al 6.8, como en Ubuntu 24.04 o Debian 12, usa el AppImage.) En la versión precompilada (con bin/wlselector) no compila:
# instala solo lo necesario para ejecutarlo.
#
#   ./install.sh                 detecta el escritorio y pregunta en cada paso
#   ./install.sh --kde | --mate | --gnome | --xfce | --lxqt | --x11 | --niri | --wlroots  fuerza el escritorio
#                                (gnome = GNOME, Cinnamon y Budgie; wlroots = Wayfire, sway, labwc, Hyprland, Mango, river…;
#                                x11 = i3, Openbox, IceWM, JWM, bspwm…)
#   ./install.sh --deps-only     solo instala las dependencias
#   ./install.sh --uninstall     desinstala WLSelector y los paquetes que instaló este script (los que ya tenías, no);
#                                es lo mismo que ./desinstalar.sh o, una vez instalado, wlselector-desinstalar
#   ./install.sh --yes  (-y)     responde «sí» a todo (sin preguntas)
#   WLSelector.AppImage --integrar --actualizar
#                                tras una actualización (la hace WLSelector): vuelve a integrar sin preguntas, sin
#                                instalar paquetes y diciendo «no» a lo opcional (no pone ni quita nada que no estuviera)
#   ./install.sh --dry-run       muestra lo que haría, sin instalar ni cambiar nada
#   ./install.sh --help  (-h)    muestra esta ayuda
#
# No lo ejecutes como root: compila con tu usuario y solo usa sudo/doas para instalar paquetes.

set -eu

DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# Versión precompilada (packaging/release.sh): trae los programas en bin/ y no el código.
PRECOMPILADO=0
[ -x "$DIR/bin/wlselector" ] && [ -x "$DIR/bin/wlselector-gui" ] && [ ! -f "$DIR/go.mod" ] && PRECOMPILADO=1
# Versión portable: los programas junto a este script y el archivo «portable». Aquí solo se instalan las dependencias
# (la portable no se instala: se usa desde su carpeta).
PORTABLE=0
[ -x "$DIR/wlselector" ] && [ -f "$DIR/portable" ] && [ ! -f "$DIR/go.mod" ] && PRECOMPILADO=1 PORTABLE=1

# ── Paquetes ────────────────────────────────────────────────────────────────
COMUNES="git go gcc qt6-base-devel qt6-declarative-devel qt6-svg xdg-utils ffmpeg6 glib yt-dlp"
KDE="qt6-wayland layer-shell-qt kf6-qqc2-desktop-style qt6-multimedia libkf6screen mpv"   # mpv: los sonidos de las escenas
command -v pkg-config >/dev/null 2>&1 || COMUNES="$COMUNES pkg-config"     # o pkgconf, que hace lo mismo
MATE="mpv xwinwrap xprop xdotool xrandr wmctrl qt6-multimedia"
X11="$MATE"      # XFCE, LXQt y gestores de ventanas de X11
NIRI="mpvpaper awww layer-shell-qt qt6-wayland qt6-multimedia"
WLR="mpvpaper swaybg wlr-randr lswt layer-shell-qt qt6-wayland qt6-multimedia"
# Arch / Artix (pacman). mpvpaper y lswt están en AUR: se instalan con yay o paru si los hay.
ARCH_COMUNES="git base-devel go qt6-base qt6-declarative qt6-svg xdg-utils ffmpeg glib2 yt-dlp"
ARCH_WLR="swaybg wlr-randr layer-shell-qt qt6-wayland qt6-multimedia"
ARCH_AUR="mpvpaper lswt"
ARCH_KDE="qt6-wayland layer-shell-qt qqc2-desktop-style qt6-multimedia libkscreen mpv"
ARCH_X11="mpv xorg-xprop xdotool xorg-xrandr wmctrl qt6-multimedia"
ARCH_NIRI="awww layer-shell-qt qt6-wayland qt6-multimedia"
# Debian 13 «trixie» (apt; por ahora solo KDE Plasma). Su Go es el 1.24: al compilar, Go descarga la versión que hace falta.
DEB_COMUNES="git golang-go build-essential pkgconf qt6-base-dev qt6-declarative-dev qt6-svg-plugins qml6-module-qtquick
    qml6-module-qtquick-controls qml6-module-qtquick-templates qml6-module-qtquick-layouts qml6-module-qtquick-window
    qml6-module-qtquick-dialogs qml6-module-qtquick-effects qml6-module-qtqml-workerscript qml6-module-qtcore xdg-utils
    ffmpeg libglib2.0-bin yt-dlp"
DEB_KDE="qt6-wayland qml6-module-org-kde-layershell qml6-module-org-kde-desktop qml6-module-qtmultimedia libkscreen-bin mpv"
DEB_X11="mpv x11-utils xdotool x11-xserver-utils wmctrl qml6-module-qtmultimedia"
DEB_NIRI="qt6-wayland qml6-module-org-kde-layershell qml6-module-qtmultimedia"
DEB_WLR="swaybg wlr-randr qt6-wayland qml6-module-org-kde-layershell qml6-module-qtmultimedia"
# Fedora (dnf). Su ffmpeg («ffmpeg-free») no trae todos los formatos: el completo está en RPM Fusion.
FED_COMUNES="git golang gcc-c++ pkgconf-pkg-config qt6-qtbase-devel qt6-qtdeclarative-devel qt6-qtsvg qt6-qtimageformats
    xdg-utils ffmpeg-free glib2 yt-dlp"
FED_KDE="qt6-qtwayland layer-shell-qt kf6-qqc2-desktop-style qt6-qtmultimedia libkscreen mpv"
FED_X11="mpv xprop xdotool xrandr wmctrl qt6-qtmultimedia"
FED_NIRI="layer-shell-qt qt6-qtwayland qt6-qtmultimedia"
FED_WLR="swaybg wlr-randr layer-shell-qt qt6-qtwayland qt6-qtmultimedia"
FED_COLORES="matugen adw-gtk3-theme papirus-icon-theme"
# openSUSE Tumbleweed (zypper). Su ffmpeg tampoco trae todos los formatos: el completo está en Packman.
SUSE_COMUNES="git go gcc-c++ pkgconf qt6-quick-devel qt6-quickcontrols2-devel qt6-widgets-devel qt6-network-devel
    qt6-svg-devel qt6-declarative-imports qt6-imageformats xdg-utils ffmpeg glib2-tools yt-dlp"
SUSE_KDE="qt6-wayland layer-shell-qt6-imports kf6-qqc2-desktop-style qt6-multimedia-imports libkscreen6-plugin mpv"
SUSE_X11="mpv xprop xdotool xrandr wmctrl qt6-multimedia-imports"
SUSE_NIRI="mpvpaper awww layer-shell-qt6-imports qt6-wayland qt6-multimedia-imports"
SUSE_WLR="mpvpaper swaybg wlr-randr lswt layer-shell-qt6-imports qt6-wayland qt6-multimedia-imports"
# Opcional: colores del sistema según el fondo (en KDE basta matugen).
COLORES="matugen adw-gtk3 papirus-icon-theme"
ARCH_COLORES="matugen adw-gtk-theme papirus-icon-theme"
# Debian no tiene matugen: se descarga el binario oficial (comprobando su suma) a ~/.local/bin.
MATUGEN_VERSION=4.2.0
MATUGEN_SHA256=a2e3b50e49ed6439999ba3c252ed04fabd98ee4e9d12e5e5dff2e66370569751
# Fondos de vídeo en KDE: el plugin «Smart Video Wallpaper Reborn» (no está en los repositorios). Versión y suma fijas;
# probado con Plasma 6.3 (Debian 13) y 6.8.
PLUGIN_VIDEO=luisbocanegra.smart.video.wallpaper.reborn
PLUGIN_VERSION=2.17.0
PLUGIN_SHA256=25c13564016b495bc20949df0b798e7afd897945b7956a739a9c926b6f9cb9c0
# AppImage (packaging/appimage): este script va dentro, con los programas en usr/bin, y lo lanza
# «WLSelector.AppImage --integrar» (--appimage). Trae su propio Qt: del sistema solo hacen falta los programas externos.
APPIMAGE_MODO=0

# ── Opciones ────────────────────────────────────────────────────────────────
ESCRITORIO=""
SOLO_DEPS=0
SI=0
ACTUALIZAR=0
SIMULAR=0
QUITAR=0
for a in "$@"; do
    case "$a" in
        --kde) ESCRITORIO=kde ;;
        --mate) ESCRITORIO=mate ;;
        --gnome|--cinnamon|--budgie) ESCRITORIO=gnome ;;
        --xfce|--lxqt|--x11|--i3|--openbox|--icewm|--jwm|--bspwm|--fluxbox) ESCRITORIO=x11 ;;
        --niri) ESCRITORIO=niri ;;
        --wlroots|--wayfire|--sway|--labwc|--hyprland|--river|--mango) ESCRITORIO=wlroots ;;
        # (los nombres en español siguen funcionando, por compatibilidad)
        --deps-only|--solo-dependencias) SOLO_DEPS=1 ;;
        --yes|-y|--si|--sí) SI=1 ;;
        --actualizar|--update) ACTUALIZAR=1 ;;
        --dry-run|--simular) SIMULAR=1 ;;
        --uninstall|--desinstalar) QUITAR=1 ;;
        --appimage) APPIMAGE_MODO=1 ;;
        -h|--help|--ayuda) sed -n '4,19p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
        *) echo "Opción desconocida: $a (prueba --help)" >&2; exit 1 ;;
    esac
done
if [ "$APPIMAGE_MODO" = 1 ]; then
    { [ -n "${APPIMAGE:-}" ] && [ -x "$DIR/usr/bin/wlselector" ]; } || error "--appimage es para el AppImage: úsalo así:  WLSelector.AppImage --integrar"
    PRECOMPILADO=1
fi
[ "$ACTUALIZAR" = 0 ] || [ "$APPIMAGE_MODO" = 1 ] || error "--actualizar es para el AppImage: WLSelector.AppImage --integrar --actualizar"
# Con --yes, los gestores de paquetes tampoco preguntan.
SIN_PREGUNTAR_PACMAN=""
SIN_PREGUNTAR_APT=""
SIN_PREGUNTAR_DNF=""
SIN_PREGUNTAR_ZYPPER=""
if [ "$SI" = 1 ]; then SIN_PREGUNTAR_PACMAN=--noconfirm; SIN_PREGUNTAR_APT=-y; SIN_PREGUNTAR_DNF=-y; SIN_PREGUNTAR_ZYPPER=-n; fi

# Desinstalar es cosa de desinstalar.sh (sirve también para la versión precompilada y la portable).
if [ "$QUITAR" = 1 ]; then
    [ -f "$DIR/desinstalar.sh" ] || { echo "error: falta desinstalar.sh junto a install.sh" >&2; exit 1; }
    set --
    [ "$SI" = 0 ] || set -- "$@" --yes
    [ "$SIMULAR" = 0 ] || set -- "$@" --dry-run
    exec sh "$DIR/desinstalar.sh" "$@"
fi

# ── Utilidades ──────────────────────────────────────────────────────────────
if [ -t 1 ]; then V='\033[1;32m'; A='\033[1;33m'; R='\033[1;31m'; N='\033[0m'; else V=''; A=''; R=''; N=''; fi
paso()  { printf '%b==>%b %s\n' "$V" "$N" "$*"; }
aviso() { printf '%baviso:%b %s\n' "$A" "$N" "$*"; }
error() { printf '%berror:%b %s\n' "$R" "$N" "$*" >&2; exit 1; }

# Ejecuta un comando, o solo lo muestra con --dry-run.
hacer() {
    if [ "$SIMULAR" = 1 ]; then printf '   [simulado] %s\n' "$*"; else "$@"; fi
}

preguntar() { # preguntar "¿Texto?" → 0 = sí
    # Al actualizar (--actualizar), sin preguntas: sí a lo que deja el AppImage nuevo en su sitio, no a todo lo demás.
    if [ "$ACTUALIZAR" = 1 ]; then
        case "$1" in
            "¿Copiar WLSelector a ~/Applications"*|"¿Seguir sin ellos?"*) return 0 ;;
            *) printf '%s → no (actualización)\n' "$1"; return 1 ;;
        esac
    fi
    [ "$SI" = 1 ] && return 0
    [ "$SIMULAR" = 1 ] && { printf '%s [S/n] (simulado: sí)\n' "$1"; return 0; }
    printf '%s [S/n] ' "$1"
    read -r r || r=n
    case "$r" in ""|s|S|si|sí|Si|Sí|y|Y) return 0 ;; *) return 1 ;; esac
}

preguntar_no() { # como preguntar, pero por defecto NO (también con --yes)
    [ "$SI" = 1 ] || [ "$ACTUALIZAR" = 1 ] && return 1
    [ "$SIMULAR" = 1 ] && { printf '%s [s/N] (simulado: no)\n' "$1"; return 1; }
    printf '%s [s/N] ' "$1"
    read -r r || r=n
    case "$r" in s|S|si|sí|Si|Sí|y|Y) return 0 ;; *) return 1 ;; esac
}

bajar() { # bajar URL → a la salida estándar
    if command -v curl >/dev/null 2>&1; then curl -fsSL "$1"
    elif command -v wget >/dev/null 2>&1; then wget -qO- "$1"
    else return 1; fi
}

# matugen para Debian, que no lo tiene: el binario oficial, comprobando su suma, en ~/.local/bin. Queda apuntado para
# que --uninstall lo quite.
instalar_matugen() {
    [ "$SIMULAR" = 1 ] && { echo "   [simulado] descargar matugen $MATUGEN_VERSION en ~/.local/bin"; return 0; }
    TM=$(mktemp -d)
    if bajar "https://github.com/InioX/matugen/releases/download/v$MATUGEN_VERSION/matugen-$MATUGEN_VERSION-x86_64.tar.gz" > "$TM/m.tar.gz" \
       && echo "$MATUGEN_SHA256  $TM/m.tar.gz" | sha256sum -c --quiet - >/dev/null 2>&1 \
       && tar -xzf "$TM/m.tar.gz" -C "$TM" matugen && mkdir -p "$HOME/.local/bin" \
       && install -m755 "$TM/matugen" "$HOME/.local/bin/matugen"; then
        mkdir -p "$(dirname "$REGISTRO")" && echo "$HOME/.local/bin/matugen" > "$(dirname "$REGISTRO")/matugen"
        rm -rf "$TM"
        paso "matugen $MATUGEN_VERSION instalado en ~/.local/bin."
    else
        rm -rf "$TM"
        return 1
    fi
}

# El plugin de vídeo de KDE, para tu usuario (~/.local/share/plasma/wallpapers), comprobando su suma. Queda apuntado para
# que --uninstall lo quite.
instalar_plugin_video() {
    [ "$SIMULAR" = 1 ] && { echo "   [simulado] descargar Smart Video Wallpaper Reborn $PLUGIN_VERSION e instalarlo para tu usuario"; return 0; }
    TP=$(mktemp -d)
    DESTINO="${XDG_DATA_HOME:-$HOME/.local/share}/plasma/wallpapers/$PLUGIN_VIDEO"
    if bajar "https://github.com/luisbocanegra/plasma-smart-video-wallpaper-reborn/releases/download/v$PLUGIN_VERSION/plasma-smart-video-wallpaper-reborn-v$PLUGIN_VERSION.tar.gz" > "$TP/p.tar.gz" \
       && echo "$PLUGIN_SHA256  $TP/p.tar.gz" | sha256sum -c --quiet - >/dev/null 2>&1 \
       && mkdir "$TP/plugin" && tar -xzf "$TP/p.tar.gz" -C "$TP/plugin" \
       && grep -q "\"$PLUGIN_VIDEO\"" "$TP/plugin/metadata.json"; then
        if command -v kpackagetool6 >/dev/null 2>&1; then
            kpackagetool6 -t Plasma/Wallpaper -i "$TP/plugin" >/dev/null 2>&1
        else
            mkdir -p "$(dirname "$DESTINO")" && cp -r "$TP/plugin" "$DESTINO"
        fi
    fi
    rm -rf "$TP"
    [ -f "$DESTINO/metadata.json" ] || return 1
    mkdir -p "$(dirname "$REGISTRO")" && echo "$DESTINO" > "$(dirname "$REGISTRO")/plugin-video"
    paso "Plugin de vídeo (Smart Video Wallpaper Reborn $PLUGIN_VERSION) instalado para tu usuario."
}

# ── Comprobaciones ──────────────────────────────────────────────────────────
[ "$(id -u)" = 0 ] && error "no lo ejecutes como root: usa tu usuario (el script pedirá sudo/doas cuando haga falta)."
if command -v xbps-install >/dev/null 2>&1; then
    GESTOR=xbps
elif command -v pacman >/dev/null 2>&1; then
    GESTOR=pacman
elif command -v apt-get >/dev/null 2>&1 && command -v dpkg-query >/dev/null 2>&1; then
    GESTOR=apt
elif command -v dnf >/dev/null 2>&1 && command -v rpm >/dev/null 2>&1; then
    GESTOR=dnf
elif command -v zypper >/dev/null 2>&1 && command -v rpm >/dev/null 2>&1; then
    GESTOR=zypper
elif [ "$APPIMAGE_MODO" = 1 ]; then
    GESTOR=otro      # (Gentoo, Alpine, Solus…: se dice qué programas faltan, y se instalan a mano)
else
    error "este script es para Void (xbps), Arch/Artix (pacman), Debian/Ubuntu (apt), Fedora (dnf) u openSUSE (zypper). En otro sistema usa el AppImage o instala a mano lo de docs/DETALLES.md."
fi
# Compilar necesita Qt 6.8 o más nuevo (el AppImage trae el suyo).
qt_del_repo() {
    case "$GESTOR" in
        apt) apt-cache policy qt6-base-dev 2>/dev/null | sed -n 's/ *Candidate: //p' | sed 's/^[0-9]*://; s/[-+~].*//' ;;
        dnf) dnf -q repoquery --qf '%{version}\n' qt6-qtbase-devel 2>/dev/null | sort -V | tail -n 1 ;;
        zypper) zypper -q --no-refresh info qt6-base-devel 2>/dev/null | sed -n 's/^Version *: //p' | sed 's/-.*//' ;;
    esac
}
if [ "$PRECOMPILADO" = 0 ] && { [ "$GESTOR" = apt ] || [ "$GESTOR" = dnf ] || [ "$GESTOR" = zypper ]; }; then
    QTV=$(qt_del_repo)
    if [ -n "$QTV" ] && [ "$(printf '%s\n6.8\n' "$QTV" | sort -V | head -n 1)" != 6.8 ]; then
        error "tu sistema trae Qt $QTV y WLSelector necesita Qt 6.8 o más nuevo para compilarse. Usa el AppImage (trae su propio Qt): https://github.com/LostXXI/wlselector/releases"
    fi
fi

# doas si está configurado (lo usa neko-void), si no sudo.
if command -v doas >/dev/null 2>&1 && [ -e /etc/doas.conf ]; then
    ROOT=doas
elif command -v sudo >/dev/null 2>&1; then
    ROOT=sudo
elif command -v doas >/dev/null 2>&1; then
    ROOT=doas
elif [ "$GESTOR" = otro ] || [ "$ACTUALIZAR" = 1 ]; then
    ROOT=sudo        # (no se usa: con otros sistemas, y al actualizar, no se instalan paquetes)
else
    [ "$GESTOR" != apt ] || error "no encontré sudo. Instálalo y date permiso (como root: su -c 'apt-get install sudo && adduser $(id -un) sudo'), cierra sesión y vuelve a entrar."
    error "no encontré sudo ni doas para instalar paquetes."
fi
# En Debian, si al instalarlo se puso contraseña de root, el usuario no está en el grupo sudo.
if [ "$GESTOR" = apt ] && [ "$ROOT" = sudo ] && ! id -nG | tr ' ' '\n' | grep -qx sudo; then
    aviso "tu usuario no está en el grupo «sudo»: si sudo no te deja, ejecuta  su -c 'adduser $(id -un) sudo'  y vuelve a entrar."
fi

# ── Registro de paquetes ────────────────────────────────────────────────────
# Se apuntan los paquetes que aparecen por culpa de este script (con sus dependencias), para que --uninstall quite esos y
# solo esos: los que ya estaban antes no se tocan nunca.
REGISTRO="${XDG_DATA_HOME:-$HOME/.local/share}/wlselector/instalador/paquetes"
# WLSelector se llamaba NekoWall: si hay una instalación suya, se muda en el paso 3 (al instalar). Hasta entonces, el
# registro sigue en su carpeta, para que se mude con ella (y si no se instala, NekoWall sigue como estaba).
if [ ! -d "${XDG_DATA_HOME:-$HOME/.local/share}/wlselector" ] && [ -d "${XDG_DATA_HOME:-$HOME/.local/share}/nekowall" ]; then
    REGISTRO="${XDG_DATA_HOME:-$HOME/.local/share}/nekowall/instalador/paquetes"
fi
ANTES=""
instalados() {
    case "$GESTOR" in
        pacman) pacman -Qq ;;
        apt) dpkg-query -W -f='${db:Status-Abbrev} ${Package}\n' | awk '$1 == "ii" { print $2 }' ;;
        dnf|zypper) rpm -qa --qf '%{NAME}\n' ;;
        *) xbps-query -l | awk '{print $2}' | sed 's/-[^-]*$//' ;;
    esac | LC_ALL=C sort -u
}
tiene_paquete() { # (también por lo que da: en openSUSE «ffmpeg» lo da ffmpeg-7)
    case "$GESTOR" in
        pacman) pacman -Qq "$1" || pacman -Qqg "$1" ;;
        apt) dpkg-query -W -f='${db:Status-Abbrev}' "$1" | grep -q '^ii' ;;
        dnf|zypper) rpm -q --whatprovides "$1" ;;
        xbps) xbps-query "$1" ;;
        *) false ;;
    esac >/dev/null 2>&1
}
instalar_paquetes() {
    # shellcheck disable=SC2086
    case "$GESTOR" in
        pacman) hacer $ROOT pacman -S --needed $SIN_PREGUNTAR_PACMAN "$@" ;;
        apt) hacer $ROOT apt-get install $SIN_PREGUNTAR_APT "$@" ;;
        dnf) hacer $ROOT dnf install $SIN_PREGUNTAR_DNF "$@" ;;
        zypper) hacer $ROOT zypper $SIN_PREGUNTAR_ZYPPER install "$@" ;;
        xbps) hacer $ROOT xbps-install -Sy "$@" ;;
        *) false ;;
    esac
}
apuntar() { # añade al registro lo instalado desde que se llamó a empezar_registro
    [ -n "$ANTES" ] && [ -f "$ANTES" ] || return 0
    mkdir -p "$(dirname "$REGISTRO")"
    NUEVOS=$(instalados | LC_ALL=C comm -13 "$ANTES" -)
    [ -z "$NUEVOS" ] || { { cat "$REGISTRO" 2>/dev/null || true; printf '%s\n' "$NUEVOS"; } | LC_ALL=C sort -u > "$REGISTRO.tmp" && mv "$REGISTRO.tmp" "$REGISTRO"; }
    rm -f "$ANTES"; ANTES=""
}
empezar_registro() {
    { [ "$SIMULAR" = 1 ] || [ "$GESTOR" = otro ]; } && return 0
    ANTES=$(mktemp); instalados > "$ANTES"
    trap apuntar EXIT          # también si falla a medias
    trap 'exit 130' INT TERM
}

# Marca de los gestores de fondos que WLSelector desactiva en wayfire.ini (desinstalar.sh la quita).
MARCA="# wlselector (desactivado: otro gestor de fondos): "


if [ -z "$ESCRITORIO" ]; then
    case "$(printf '%s' "${XDG_CURRENT_DESKTOP:-}" | tr '[:upper:]' '[:lower:]')" in
        *kde*) ESCRITORIO=kde ;;
        *mate*) ESCRITORIO=mate ;;
        *gnome*|*cinnamon*|*budgie*) ESCRITORIO=gnome ;;
        *niri*) ESCRITORIO=niri ;;
        *wayfire*|*sway*|*labwc*|*hyprland*|*river*|*wlroots*|*cosmic*|*mango*) ESCRITORIO=wlroots ;;
        *xfce*|*lxqt*) [ -n "${WAYLAND_DISPLAY:-}" ] || ESCRITORIO=x11 ;;
    esac
fi
# Si XDG_CURRENT_DESKTOP no lo dice (vacío, o p. ej. «LXQt» puesto para pcmanfm-qt), el compositor en marcha.
if [ -z "$ESCRITORIO" ]; then
    for c in wayfire sway labwc Hyprland river dwl cosmic-comp mango; do
        pgrep -x "$c" >/dev/null 2>&1 && { ESCRITORIO=wlroots; break; }
    done
    [ -z "$ESCRITORIO" ] && pgrep -x niri >/dev/null 2>&1 && ESCRITORIO=niri
    for c in i3 openbox icewm jwm bspwm fluxbox herbstluftwm awesome dwm qtile xmonad spectrwm; do
        if [ -z "$ESCRITORIO" ] && [ -n "${DISPLAY:-}" ] && pgrep -x "$c" >/dev/null 2>&1; then ESCRITORIO=x11; fi
    done
fi
if [ -z "$ESCRITORIO" ]; then
    aviso "no reconozco tu escritorio (XDG_CURRENT_DESKTOP=${XDG_CURRENT_DESKTOP:-vacío})."
    echo "WLSelector funciona en KDE Plasma, MATE, GNOME, Cinnamon, Budgie, XFCE, LXQt, gestores de ventanas de X11 (i3,"
    echo "Openbox, IceWM, JWM…), niri y compositores wlroots (Wayfire, sway, labwc, Hyprland, Mango…). Elige con --kde, --mate,"
    echo "--gnome, --xfce, --lxqt, --x11, --niri o --wlroots."
    exit 1
fi

case "$ESCRITORIO" in
    kde) NOMBRE="KDE Plasma"; PAQUETES="$COMUNES $KDE" ;;
    mate) NOMBRE="MATE"; PAQUETES="$COMUNES $MATE" ;;
    gnome) NOMBRE="${XDG_CURRENT_DESKTOP:-GNOME}"; PAQUETES="$COMUNES $X11" ;;
    x11) NOMBRE="X11 (${XDG_CURRENT_DESKTOP:-gestor de ventanas})"; PAQUETES="$COMUNES $X11" ;;
    niri) NOMBRE="niri"; PAQUETES="$COMUNES $NIRI" ;;
    wlroots) NOMBRE="wlroots (${XDG_CURRENT_DESKTOP:-Wayfire/sway/labwc…})"; PAQUETES="$COMUNES $WLR" ;;
esac
# SIN_REPO: programas que esa distribución no tiene en sus repositorios (se avisa; el AppImage los trae).
SIN_REPO=""
case "$GESTOR:$ESCRITORIO" in
    pacman:kde) PAQUETES="$ARCH_COMUNES $ARCH_KDE"; ARCH_AUR="" ;;
    pacman:mate|pacman:x11|pacman:gnome) PAQUETES="$ARCH_COMUNES $ARCH_X11"; ARCH_AUR="xwinwrap-git" ;;
    pacman:niri) PAQUETES="$ARCH_COMUNES $ARCH_NIRI"; ARCH_AUR="mpvpaper" ;;
    pacman:wlroots) PAQUETES="$ARCH_COMUNES $ARCH_WLR" ;;
    apt:kde) PAQUETES="$DEB_COMUNES $DEB_KDE" ;;
    apt:mate|apt:x11|apt:gnome) PAQUETES="$DEB_COMUNES $DEB_X11"; SIN_REPO="xwinwrap" ;;
    apt:niri) PAQUETES="$DEB_COMUNES $DEB_NIRI"; SIN_REPO="mpvpaper awww" ;;
    apt:wlroots) PAQUETES="$DEB_COMUNES $DEB_WLR"; SIN_REPO="mpvpaper lswt" ;;
    dnf:kde) PAQUETES="$FED_COMUNES $FED_KDE" ;;
    dnf:mate|dnf:x11|dnf:gnome) PAQUETES="$FED_COMUNES $FED_X11"; SIN_REPO="xwinwrap" ;;
    dnf:niri) PAQUETES="$FED_COMUNES $FED_NIRI"; SIN_REPO="mpvpaper awww" ;;
    dnf:wlroots) PAQUETES="$FED_COMUNES $FED_WLR"; SIN_REPO="mpvpaper lswt" ;;
    zypper:kde) PAQUETES="$SUSE_COMUNES $SUSE_KDE" ;;
    zypper:mate|zypper:x11|zypper:gnome) PAQUETES="$SUSE_COMUNES $SUSE_X11"; SIN_REPO="xwinwrap" ;;
    zypper:niri) PAQUETES="$SUSE_COMUNES $SUSE_NIRI" ;;
    zypper:wlroots) PAQUETES="$SUSE_COMUNES $SUSE_WLR" ;;
esac
# (GNOME, Cinnamon y Budgie en Wayland usan los mismos programas de X11 que en Xorg: los vídeos van por Xwayland.)

# Precompilado: sin lo de compilar (Go, gcc, git, pkg-config); las bibliotecas de Qt, sin sus cabeceras.
if [ "$PRECOMPILADO" = 1 ]; then
    case "$GESTOR" in
        xbps) PAQUETES=$(echo $PAQUETES | sed 's/\bqt6-base-devel\b/qt6-base/; s/\bqt6-declarative-devel\b/qt6-declarative/') ;;
        apt) PAQUETES=$(echo $PAQUETES | sed 's/\bqt6-base-dev\b/libqt6widgets6 libqt6network6 qt6-qpa-plugins/; s/\bqt6-declarative-dev\b/libqt6quickcontrols2-6/') ;;
    esac
    PAQUETES=$(for p in $PAQUETES; do case "$p" in git|go|golang|golang-go|gcc|gcc-c++|base-devel|build-essential|pkg-config|pkgconf|pkgconf-pkg-config) ;; *) echo "$p" ;; esac; done | tr '\n' ' ')
    # (en Fedora y openSUSE, las bibliotecas de Qt sin sus cabeceras)
    case "$GESTOR" in
        dnf) PAQUETES=$(echo $PAQUETES | sed 's/\bqt6-qtbase-devel\b/qt6-qtbase-gui/; s/\bqt6-qtdeclarative-devel\b/qt6-qtdeclarative/') ;;
        zypper) PAQUETES=$(echo $PAQUETES | sed 's/\bqt6-quick-devel\b//; s/\bqt6-quickcontrols2-devel\b//; s/\bqt6-widgets-devel\b//; s/\bqt6-network-devel\b//; s/\bqt6-svg-devel\b/libQt6Svg6/') ;;
    esac
fi
# AppImage: trae Qt y sus módulos y, desde la 0.3, los programas que dibujan el fondo y ffmpeg (WLSelector usa los del
# sistema si los hay; si no, los suyos): no hace falta instalarlos.
TRAE_PROGRAMAS=0
[ "$APPIMAGE_MODO" = 1 ] && [ -f "$DIR/usr/herramientas/SELLO" ] && TRAE_PROGRAMAS=1
if [ "$APPIMAGE_MODO" = 1 ]; then
    PAQUETES=$(for p in $PAQUETES; do case "$p" in qt6-*|qml6-*|libqt6*|libQt6*|layer-shell-qt*|kf6-*|qqc2-desktop-style) ;; *) echo "$p" ;; esac; done | tr '\n' ' ')
fi
if [ "$TRAE_PROGRAMAS" = 1 ]; then
    PAQUETES=$(for p in $PAQUETES; do case "$p" in mpv|mpvpaper|awww|swaybg|wlr-randr|lswt|xwinwrap|xwinwrap-git|xdotool|xprop|xorg-xprop|xrandr|xorg-xrandr|x11-utils|x11-xserver-utils|wmctrl|ffmpeg|ffmpeg6|ffmpeg-free) ;; *) echo "$p" ;; esac; done | tr '\n' ' ')
    ARCH_AUR=""
    SIN_REPO=""
fi
# Al actualizar no se instalan paquetes: los que hacían falta ya se instalaron al integrarlo la primera vez.
if [ "$ACTUALIZAR" = 1 ]; then
    PAQUETES=""
    ARCH_AUR=""
    SIN_REPO=""
fi

paso "Escritorio: $NOMBRE · paquetes con: $GESTOR · permisos con: $ROOT$( [ "$PRECOMPILADO" = 1 ] && { [ "$APPIMAGE_MODO" = 1 ] && echo ' · AppImage' || echo ' · versión precompilada'; })$( [ "$SIMULAR" = 1 ] && echo ' · MODO SIMULACIÓN')"

empezar_registro

# ── 1. Dependencias (Arch / Artix) ──────────────────────────────────────────
if [ "$GESTOR" = pacman ]; then
    # Algunos de AUR están en los repositorios de la distribución (CachyOS trae mpvpaper en el suyo): van con pacman.
    SOLO_AUR=""
    for p in $ARCH_AUR; do
        if pacman -Si "$p" >/dev/null 2>&1; then PAQUETES="$PAQUETES $p"; else SOLO_AUR="$SOLO_AUR $p"; fi
    done
    ARCH_AUR=$SOLO_AUR
    FALTAN=""
    for p in $PAQUETES; do
        pacman -Qq "$p" >/dev/null 2>&1 || pacman -Qqg "$p" >/dev/null 2>&1 || FALTAN="$FALTAN $p"
    done
    if [ -z "$FALTAN" ]; then
        paso "Todas las dependencias de los repositorios ya están instaladas."
    else
        paso "Faltan:$FALTAN"
        preguntar "¿Instalarlas ahora con $ROOT pacman?" || error "sin estas dependencias WLSelector no se puede compilar ni usar."
        # shellcheck disable=SC2086
        hacer $ROOT pacman -S --needed $SIN_PREGUNTAR_PACMAN $FALTAN \
            || error "no se pudieron instalar (en Artix, algunos paquetes vienen de los repos de Arch: instala artix-archlinux-support)."
    fi
    FALTAN_AUR=""
    for p in $ARCH_AUR; do pacman -Qq "$p" >/dev/null 2>&1 || FALTAN_AUR="$FALTAN_AUR $p"; done
    if [ -n "$FALTAN_AUR" ]; then
        AUR=""
        command -v paru >/dev/null 2>&1 && AUR=paru
        command -v yay >/dev/null 2>&1 && AUR=yay
        if [ -n "$AUR" ]; then
            if preguntar "Faltan$FALTAN_AUR (de AUR: para los fondos de vídeo). ¿Instalarlos con $AUR?"; then
                # shellcheck disable=SC2086
                hacer $AUR -S --needed $SIN_PREGUNTAR_PACMAN $FALTAN_AUR || aviso "no se pudieron instalar$FALTAN_AUR"
            fi
        else
            aviso "faltan$FALTAN_AUR, que están en AUR (para los fondos de vídeo; el AppImage de WLSelector los trae)."
            echo "      Instálalos con tu ayudante de AUR (yay -S$FALTAN_AUR) o a mano con makepkg. Sin ellos,"
            echo "      WLSelector funciona igual con imágenes."
        fi
    fi
fi

# Tema de iconos: sin ninguno (solo hicolor), los iconos del escritorio de WLSelector saldrían vacíos.
if [ "$ESCRITORIO" = wlroots ] || [ "$ESCRITORIO" = niri ] || [ "$ESCRITORIO" = x11 ]; then
    TEMAS=$(for d in /usr/share/icons/* "$HOME/.local/share/icons"/* "$HOME/.icons"/*; do
                [ -f "$d/index.theme" ] && { [ -d "$d/scalable" ] || [ -d "$d/48x48" ] || [ -d "$d/32x32" ]; } && basename "$d"
            done 2>/dev/null | grep -vx 'hicolor\|default\|locolor' | head -1)
    if [ -z "$TEMAS" ] && [ "$ACTUALIZAR" = 0 ]; then
        aviso "no hay ningún tema de iconos instalado: se instalará Adwaita (para los iconos de archivos y carpetas)."
        instalar_paquetes adwaita-icon-theme || aviso "no se pudo instalar adwaita-icon-theme"
    fi
fi

# ── 1. Dependencias (Debian) ────────────────────────────────────────────────
if [ "$GESTOR" = apt ]; then
    FALTAN=""
    for p in $PAQUETES; do
        dpkg-query -W -f='${db:Status-Abbrev}' "$p" 2>/dev/null | grep -q '^ii' || FALTAN="$FALTAN $p"
    done
    if [ -z "$FALTAN" ]; then
        paso "Todas las dependencias ya están instaladas."
    else
        paso "Faltan:$FALTAN"
        preguntar "¿Instalarlas ahora con $ROOT apt-get?" || error "sin estas dependencias WLSelector no se puede compilar ni usar."
        # «apt-get update» solo descarga la lista de paquetes al día: no actualiza nada del sistema.
        hacer $ROOT apt-get update || aviso "no se pudo actualizar la lista de paquetes: lo intento con la que hay."
        # shellcheck disable=SC2086
        hacer $ROOT apt-get install $SIN_PREGUNTAR_APT $FALTAN \
            || error "no se pudieron instalar las dependencias (mira el mensaje de apt arriba)."
    fi
fi

# ── 1. Dependencias (Fedora / openSUSE) ─────────────────────────────────────
if [ "$GESTOR" = dnf ] || [ "$GESTOR" = zypper ]; then
    FALTAN=""
    for p in $PAQUETES; do tiene_paquete "$p" || FALTAN="$FALTAN $p"; done
    if [ -z "$FALTAN" ]; then
        paso "Todas las dependencias ya están instaladas."
    else
        paso "Faltan:$FALTAN"
        preguntar "¿Instalarlas ahora con $ROOT $GESTOR?" || error "sin estas dependencias WLSelector no se puede compilar ni usar."
        # shellcheck disable=SC2086
        instalar_paquetes $FALTAN || error "no se pudieron instalar las dependencias (mira el mensaje de $GESTOR arriba)."
    fi
fi

# Lo que no está en los repositorios de esta distribución.
FALTAN=""
for p in $SIN_REPO; do command -v "$p" >/dev/null 2>&1 || FALTAN="$FALTAN $p"; done
if [ -n "$FALTAN" ]; then
    aviso "faltan$FALTAN, que tu distribución no tiene en sus repositorios (sin ellos no hay fondos de vídeo ni escenas"
    echo "      en este escritorio; las imágenes funcionan igual). El AppImage de WLSelector los trae dentro:"
    echo "      https://github.com/LostXXI/wlselector/releases"
fi

# ── 1. Dependencias (otros sistemas: solo con el AppImage) ───────────────────
# No se instala nada: se dice qué programas faltan (los nombres de los paquetes cambian de un sistema a otro).
if [ "$GESTOR" = otro ]; then
    case "$ESCRITORIO" in
        kde) PROGS="mpv kscreen-doctor" ;;
        mate|x11) PROGS="mpv xwinwrap xprop xdotool xrandr wmctrl" ;;
        niri) PROGS="mpvpaper awww" ;;
        *) PROGS="mpvpaper swaybg wlr-randr lswt" ;;
    esac
    [ "$TRAE_PROGRAMAS" = 0 ] || PROGS=$(for p in $PROGS; do case "$p" in kscreen-doctor) echo "$p" ;; esac; done)
    BASICOS="ffmpeg yt-dlp xdg-open"
    [ "$TRAE_PROGRAMAS" = 0 ] || BASICOS="yt-dlp xdg-open"
    FALTAN=""
    for p in $BASICOS $PROGS; do command -v "$p" >/dev/null 2>&1 || FALTAN="$FALTAN $p"; done
    if [ -z "$FALTAN" ]; then
        paso "Todos los programas que necesita WLSelector ya están."
    else
        aviso "faltan estos programas:$FALTAN"
        echo "      Instálalos con el gestor de paquetes de tu sistema (el README dice cómo se llaman en cada uno)."
        echo "      Sin ellos, WLSelector pone imágenes igual, pero no vídeos ni escenas."
        preguntar "¿Seguir sin ellos? (puedes instalarlos después)" || exit 1
    fi
fi

# ── 1. Dependencias (Void) ──────────────────────────────────────────────────
FALTAN=""
[ "$GESTOR" = xbps ] && {
for p in $PAQUETES; do
    xbps-query "$p" >/dev/null 2>&1 || FALTAN="$FALTAN $p"
done
if [ -z "$FALTAN" ]; then
    paso "Todas las dependencias ya están instaladas."
else
    paso "Faltan:$FALTAN"
    preguntar "¿Instalarlas ahora con $ROOT xbps-install?" || error "sin estas dependencias WLSelector no se puede compilar ni usar."
    # shellcheck disable=SC2086
    if ! hacer $ROOT xbps-install -Sy $FALTAN; then
        # Causa típica en Void: el sistema no está al día y los repos ya traen otras versiones
        # («broken, unresolvable shlib …»). Lo único que se actualiza aquí es el propio xbps (no toca el
        # núcleo ni los drivers). Actualizar TODO el sistema NUNCA lo hace este script, ni con --yes:
        # puede instalar un núcleo nuevo y recompilar drivers DKMS (NVIDIA, Wi-Fi…); si uno falla, el
        # equipo puede no arrancar. Eso lo decide y lo hace el usuario.
        if xbps-install -nu 2>/dev/null | grep -q "^xbps-[0-9]"; then
            paso "Hay una versión nueva de xbps: actualizo solo xbps (no toca el núcleo ni los drivers) y reintento."
            hacer $ROOT xbps-install -Suy xbps || true
            # shellcheck disable=SC2086
            hacer $ROOT xbps-install -Sy $FALTAN && OK_XBPS=1
        fi
        if [ "${OK_XBPS:-0}" != 1 ]; then
            PENDIENTES=$(xbps-install -nu 2>/dev/null | wc -l)
            [ "$PENDIENTES" -gt 0 ] || error "no se pudieron instalar las dependencias (mira el mensaje de xbps arriba)."
            echo
            aviso "tu sistema tiene $PENDIENTES actualizaciones pendientes y Void no deja instalar paquetes nuevos"
            echo "      hasta ponerlo al día (por eso salen errores como «unresolvable shlib»)."
            echo "      Este instalador NO actualiza el sistema por ti, porque eso puede cambiar el núcleo y"
            echo "      recompilar drivers, y es mejor que lo hagas tú con calma:"
            NUCLEO=$(xbps-install -nu 2>/dev/null | awk '{print $1}' | grep -E '^linux[0-9.]*-[0-9]' | tr '\n' ' ')
            DKMS=$(xbps-query -l 2>/dev/null | awk '{print $2}' | grep -E -- '-dkms-[0-9]' | tr '\n' ' ')
            [ -n "$NUCLEO" ] && echo "        · Incluye un NÚCLEO NUEVO: $NUCLEO"
            [ -n "$DKMS" ] && echo "        · Tienes drivers DKMS que se recompilarán para él: $DKMS" \
                           && echo "          Si alguno falla al compilar, NO reinicies: arréglalo antes (o arranca luego el núcleo"\
                           && echo "          anterior desde GRUB → «Advanced options for Void»)."
            echo
            echo "      1. Actualiza:   $ROOT xbps-install -Su   (lee bien lo que muestra antes de aceptar)"
            echo "      2. Reinicia y comprueba que todo arranca bien."
            echo "      3. Vuelve a ejecutar:   ./install.sh"
            exit 1
        fi
    fi
fi
}

# Colores del sistema según el fondo (opcional; después se activa en Ajustes).
[ "$GESTOR" = pacman ] && COLORES="$ARCH_COLORES"
[ "$ESCRITORIO" = kde ] && COLORES=matugen
[ "$GESTOR" = apt ] && COLORES=""                 # (matugen, más abajo)
[ "$GESTOR" = otro ] && COLORES=""
[ "$GESTOR" = zypper ] && COLORES=""              # (openSUSE no tiene matugen)
[ "$GESTOR" = dnf ] && { if [ "$ESCRITORIO" = kde ]; then COLORES=matugen; else COLORES="$FED_COLORES"; fi; }
FALTAN=""
for p in $COLORES; do tiene_paquete "$p" || FALTAN="$FALTAN $p"; done
if [ -n "$FALTAN" ] && preguntar_no "¿Instalar también lo que hace falta para que los colores del sistema sigan al fondo? (opcional:$FALTAN)"; then
    # shellcheck disable=SC2086
    instalar_paquetes $FALTAN || aviso "no se pudieron instalar$FALTAN (WLSelector funciona igual sin ellos)."
fi
if [ "$GESTOR" = apt ] && ! command -v matugen >/dev/null 2>&1 && [ ! -x "$HOME/.local/bin/matugen" ]; then
    if [ "$(uname -m)" != x86_64 ]; then
        aviso "los colores del sistema según el fondo necesitan matugen, que no está en Debian y solo tiene binario para x86_64."
    elif preguntar_no "¿Descargar matugen $MATUGEN_VERSION (github.com/InioX/matugen) para que los colores del sistema sigan al fondo? (opcional)"; then
        instalar_matugen || aviso "no se pudo descargar o comprobar matugen: no se ha instalado (WLSelector funciona igual sin él)."
    fi
fi

# Steam (opcional): SteamCMD, el descargador oficial de Valve con el que WLSelector baja fondos del Workshop de Wallpaper
# Engine, es un programa de 32 bits. WLSelector lo descarga solo al iniciar sesión; aquí van solo sus librerías.
tiene_32bit() {
    for f in /lib/ld-linux.so.2 /usr/lib32/ld-linux.so.2 /lib32/ld-linux.so.2 /usr/lib/ld-linux.so.2; do [ -e "$f" ] && return 0; done
    return 1
}
if [ "$(uname -m)" = x86_64 ] && ! tiene_32bit \
   && preguntar_no "¿Instalar las librerías de 32 bits que necesita SteamCMD para descargar fondos del Workshop de Steam? (opcional)"; then
    case "$GESTOR" in
        xbps)   # están en el repositorio multilib de Void: primero se añade el repositorio y luego se instalan
            { hacer $ROOT xbps-install -Sy void-repo-multilib && hacer $ROOT xbps-install -Sy glibc-32bit libgcc-32bit; } \
                || aviso "no se pudieron instalar: los fondos de Steam no se podrán descargar (lo demás funciona igual)." ;;
        apt)
            hacer $ROOT apt-get install $SIN_PREGUNTAR_APT lib32gcc-s1 \
                || aviso "no se pudo instalar lib32gcc-s1: los fondos de Steam no se podrán descargar (lo demás funciona igual)." ;;
        pacman)
            if grep -q '^\[multilib\]' /etc/pacman.conf 2>/dev/null; then
                hacer $ROOT pacman -S --needed $SIN_PREGUNTAR_PACMAN lib32-gcc-libs \
                    || aviso "no se pudo instalar lib32-gcc-libs: los fondos de Steam no se podrán descargar."
            else
                aviso "lib32-gcc-libs está en el repositorio multilib, que no tienes activado. Actívalo en /etc/pacman.conf"
                echo "      (quita el # de las líneas [multilib] e Include) e instálalo con: sudo pacman -Sy lib32-gcc-libs"
            fi ;;
        dnf)
            instalar_paquetes glibc.i686 libgcc.i686 \
                || aviso "no se pudieron instalar: los fondos de Steam no se podrán descargar (lo demás funciona igual)." ;;
        zypper)
            instalar_paquetes glibc-32bit libgcc_s1-32bit \
                || aviso "no se pudieron instalar: los fondos de Steam no se podrán descargar (lo demás funciona igual)." ;;
        otro)
            aviso "instálalas con el gestor de paquetes de tu sistema: glibc y libgcc de 32 bits (en Fedora: glibc.i686 libgcc.i686;"
            echo "      en openSUSE: glibc-32bit libgcc_s1-32bit)." ;;
    esac
fi

apuntar

# El yt-dlp de Debian se queda en la versión con la que salió, y YouTube cambia a menudo.
if [ "$GESTOR" = apt ] && command -v yt-dlp >/dev/null 2>&1; then
    YTDLP=$(yt-dlp --version 2>/dev/null || true)
    if [ "${YTDLP%%.*}" -lt "$(date +%Y)" ] 2>/dev/null; then
        aviso "tu yt-dlp ($YTDLP) es antiguo: si falla al descargar vídeos de YouTube, instala el de trixie-backports."
    fi
fi

if [ "$ESCRITORIO" = kde ] && [ ! -d "/usr/share/plasma/wallpapers/$PLUGIN_VIDEO" ] \
   && [ ! -d "${XDG_DATA_HOME:-$HOME/.local/share}/plasma/wallpapers/$PLUGIN_VIDEO" ]; then
    if preguntar "¿Instalar para tu usuario el plugin «Smart Video Wallpaper Reborn»? (KDE lo necesita para fondos de VÍDEO y no está en los repositorios)"; then
        instalar_plugin_video || aviso "no se pudo descargar o comprobar el plugin de vídeo: no se ha instalado."
    fi
    if [ "$SIMULAR" != 1 ] && [ ! -d "${XDG_DATA_HOME:-$HOME/.local/share}/plasma/wallpapers/$PLUGIN_VIDEO" ]; then
        echo "      Para instalarlo a mano: clic derecho en el escritorio → Configurar escritorio y fondo → Obtener nuevos"
        echo "      complementos… → búscalo. Sin él, WLSelector funciona igual con imágenes."
    fi
fi

# Que las escenas reaccionen a la música: el sonido del sistema se lee con pw-record (PipeWire) o parec (PulseAudio).
if ! command -v pw-record >/dev/null 2>&1 && ! command -v parec >/dev/null 2>&1; then
    aviso "no encuentro pw-record (PipeWire) ni parec (PulseAudio): las escenas no reaccionarán a la música (lo demás sí funciona)."
fi
[ "$PORTABLE" = 1 ] && { paso "Listo: abre WLSelector con  $DIR/wlselector-gui  (todo se guarda en $DIR/datos)."; exit 0; }
[ "$SOLO_DEPS" = 1 ] && { paso "Listo (solo dependencias)."; exit 0; }

# ── 2. Compilar ─────────────────────────────────────────────────────────────
if [ "$APPIMAGE_MODO" = 1 ]; then
    PROGRAMAS="$DIR/usr/bin"
elif [ "$PRECOMPILADO" = 1 ]; then
    PROGRAMAS="$DIR/bin"
    paso "Versión precompilada: no hace falta compilar."
else
PROGRAMAS="$DIR/build"
[ -f "$DIR/go.mod" ] || error "ejecuta el script desde la carpeta del código de WLSelector (o desde la versión precompilada)."
preguntar "¿Compilar WLSelector ahora? (unos minutos la primera vez)" || { paso "Listo. Para compilar más tarde, mira el README."; exit 0; }

cd "$DIR"
# Todo lo que descarga y genera Go se queda en build/, no en tu carpeta personal (GOPATH: ahí guarda lo que comprueba en
# sum.golang.org).
export GOPATH="$DIR/build/go" GOMODCACHE="$DIR/build/go/mod" GOCACHE="$DIR/build/go/cache" GOFLAGS="-modcacherw" GOTOOLCHAIN=local
# Go también apunta contadores de uso en ~/.config/go (telemetría local: no se envían). Si nunca has usado Go (no existe esa
# carpeta), van a build/; si ya la tienes, se respeta, porque ahí está tu configuración de Go.
GOCONF="${XDG_CONFIG_HOME:-$HOME/.config}"
[ -d "$GOCONF/go" ] || GOCONF="$DIR/build/go/config"
go() { XDG_CONFIG_HOME="$GOCONF" command go "$@"; }
# Si tu Go es más antiguo que el que pide go.mod (Debian 13 trae el 1.24), Go descarga la última versión de esa serie
# (comprobada con sum.golang.org) y también la guarda en build/. Tu Go no se toca.
PIDE=$(sed -n 's/^go \([0-9][0-9.]*\).*/\1/p' go.mod)
TIENE=$(go env GOVERSION 2>/dev/null | sed 's/^go//')
if [ -n "$PIDE" ] && [ -n "$TIENE" ] && [ "$(printf '%s\n%s\n' "$PIDE" "$TIENE" | sort -V | head -n 1)" != "$PIDE" ]; then
    SERIE=$(echo "$PIDE" | cut -d. -f1,2)
    ULTIMA=$(bajar https://proxy.golang.org/golang.org/toolchain/@v/list 2>/dev/null \
             | sed -n "s/^v0\.0\.1-\(go$SERIE\.[0-9]*\)\.$(go env GOHOSTOS)-$(go env GOHOSTARCH)\$/\1/p" | sort -V | tail -n 1)
    export GOTOOLCHAIN="${ULTIMA:-auto}"
    paso "Tu Go es el $TIENE y WLSelector necesita el $PIDE: Go descargará ${ULTIMA:-esa versión} en build/ (solo para compilar)."
fi
paso "Compilando el núcleo…"
hacer go build -trimpath -ldflags "-s -w" -o build/wlselector ./cmd/wlselector
paso "Compilando la interfaz…"
hacer go build -trimpath -ldflags "-s -w" -o build/wlselector-gui ./cmd/wlselector-gui
fi

# ── 3. Instalar para tu usuario ─────────────────────────────────────────────
if [ "$APPIMAGE_MODO" = 1 ]; then
    preguntar "¿Copiar WLSelector a ~/Applications y añadirlo al menú?" || { paso "No se ha integrado (puedes usar el AppImage igual)."; exit 0; }
else
    preguntar "¿Instalar WLSelector en ~/.local/bin y añadirlo al menú?" || { paso "Compilado en $DIR (sin instalar)."; exit 0; }
fi

BIN="$HOME/.local/bin"
APPS="$HOME/.local/share/applications"

# ── Mudanza desde NekoWall (el nombre de antes) ─────────────────────────────
# Si NekoWall está instalado: se apagan sus iconos del escritorio y se quitan sus arranques y atajos (con su propio
# programa, que sabe dónde los puso), se cierran sus programas, se borran y se mudan sus carpetas: se mueven, no se
# copian (instantáneo aunque SteamCMD ocupe gigas), y la sesión de Steam sigue abierta. La carpeta de fondos
# (nekowallpapers) no se toca. Al final, `wlselector _mudanza` vuelve a poner el fondo de cada pantalla.
CONF="${XDG_CONFIG_HOME:-$HOME/.config}"
DATOS="${XDG_DATA_HOME:-$HOME/.local/share}"
CACHE="${XDG_CACHE_HOME:-$HOME/.cache}"
MUDANZA=0
ICONOS_VIEJOS=""
# mudar_carpeta VIEJA NUEVA: la mueve; si NUEVA ya existe, mueve lo que le falte (lo que tengan las dos se queda).
mudar_carpeta() {
    [ -d "$1" ] || return 0
    if [ ! -e "$2" ]; then hacer mv -T "$1" "$2"; return 0; fi
    for x in "$1"/* "$1"/.[!.]*; do
        [ -e "$x" ] || continue
        [ -e "$2/${x##*/}" ] || hacer mv -T "$x" "$2/${x##*/}"
    done
    [ "$SIMULAR" = 1 ] || rmdir "$1" 2>/dev/null || true
}
if [ -x "$BIN/nekowall" ] || [ -d "$CONF/nekowall" ] || [ -d "$DATOS/nekowall" ]; then
    MUDANZA=1
    paso "WLSelector se llamaba NekoWall: paso lo tuyo al nombre nuevo (ajustes, biblioteca, fondos y sesión de Steam se conservan)…"
    if [ -x "$BIN/nekowall" ]; then
        for e in x11 wlr mate; do
            if [ "$("$BIN/nekowall" $e-desktop-icons status 2>/dev/null)" = on ]; then
                ICONOS_VIEJOS="$ICONOS_VIEJOS $e"
                hacer "$BIN/nekowall" $e-desktop-icons off --gui "$BIN/nekowall-gui" || true
            fi
        done
        # XFCE, LXQt, i3, Openbox, sway, labwc… (las versiones que no conocen la orden no los ponían: no hay nada que quitar)
        if "$BIN/nekowall" help 2>&1 | grep -q 'x11-shortcut'; then
            hacer "$BIN/nekowall" x11-shortcut --remove || true
        fi
    fi
    # Sus programas instalados (vídeos de fondo, escenas, la ventana; una portable de NekoWall en marcha no se toca). Los
    # patrones empiezan por el programa: no alcanzan a un editor o una terminal que tenga «nekowall» en su orden.
    DE_BIN=$(printf '%s' "$BIN" | sed 's/[][\.*^$+?(){}|]/\\&/g')
    hacer pkill -f "^($DE_BIN/)?nekowall(-gui)?( |\$)" || true
    hacer pkill -f '^[^ ]*mpvpaper .*input-ipc-server=.*nekowall' || true
    hacer pkill -f '^[^ ]*xwinwrap .*input-ipc-server=.*nekowall' || true
    # Lo que queda de su arranque y sus atajos, sus programas y su menú.
    for f in nekowall-x11 nekowall-fondo nekowall-escritorio nekowall-video nekowall; do hacer rm -f "$CONF/autostart/$f.desktop"; done
    if grep -qsE '^[[:space:]]*(nekowall|nekowall_desktop|binding_nekowall|command_nekowall)[[:space:]]*=' "$CONF/wayfire.ini"; then
        hacer sed -i -E '/^[[:space:]]*(nekowall|nekowall_desktop|binding_nekowall|command_nekowall)[[:space:]]*=/d' "$CONF/wayfire.ini"
    fi
    if [ -f "$CONF/niri/nekowall.kdl" ]; then
        hacer sed -i '/^\/\/ NekoWall (fondos y atajo Meta+Alt+W)$/d; /^[[:space:]]*include "nekowall\.kdl"[[:space:]]*$/d' "$CONF/niri/config.kdl"
        hacer rm -f "$CONF/niri/nekowall.kdl"
    fi
    if command -v dconf >/dev/null 2>&1; then
        for k in nekowall nekowall-peek; do
            [ -z "$(dconf list "/org/mate/desktop/keybindings/$k/" 2>/dev/null)" ] || hacer dconf reset -f "/org/mate/desktop/keybindings/$k/"
        done
    fi
    for g in "nekowall.desktop" "services][nekowall.desktop"; do    # el atajo de KDE (Plasma 5 y 6)
        if grep -qsxF "[$g]" "$CONF/kglobalshortcutsrc"; then
            if [ "$SIMULAR" = 1 ]; then echo "   [simulado] quitar [$g] de $CONF/kglobalshortcutsrc"
            else awk -v g="[$g]" '/^\[/ { fuera = ($0 == g) } !fuera' "$CONF/kglobalshortcutsrc" > "$CONF/kglobalshortcutsrc.tmp" \
                 && mv "$CONF/kglobalshortcutsrc.tmp" "$CONF/kglobalshortcutsrc"; fi
        fi
    done
    hacer rm -f "$BIN/nekowall" "$BIN/nekowall-gui" "$BIN/nekowall-desinstalar" "$APPS/nekowall.desktop" \
        "$DATOS/kglobalaccel/nekowall.desktop" "$DATOS/thumbnailers/nekowall-appimage.thumbnailer"
    ESC_VIEJO="$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")/nekowall.desktop"
    grep -qs '^Exec=.*nekowall-gui' "$ESC_VIEJO" && hacer rm -f "$ESC_VIEJO"
    # Las marcas con las que desactivó otros gestores de fondos (para volver a activarlos al desinstalar): con el nombre nuevo.
    if grep -qsF "# nekowall (desactivado: otro gestor de fondos): " "$CONF/wayfire.ini"; then
        hacer sed -i "s|^# nekowall (desactivado: otro gestor de fondos): |$MARCA|" "$CONF/wayfire.ini"
    fi
    for f in "$CONF"/autostart/*.desktop; do
        if grep -qs '^X-NekoWall-Otro-Gestor=true$' "$f"; then
            hacer sed -i 's/^X-NekoWall-Otro-Gestor=true$/X-WLSelector-Otro-Gestor=true/' "$f"
        fi
    done
    [ ! -f "$CONF/wayfire.ini.antes-de-nekowall" ] || hacer mv "$CONF/wayfire.ini.antes-de-nekowall" "$CONF/wayfire.ini.antes-de-wlselector"
    # Sus carpetas, con lo de dentro que llevaba el nombre o la ruta de antes.
    for c in "$CONF" "$DATOS" "$CACHE"; do mudar_carpeta "$c/nekowall" "$c/wlselector"; done
    [ -f "$CONF/wlselector/nekowall.conf" ] && [ ! -e "$CONF/wlselector/wlselector.conf" ] \
        && hacer mv "$CONF/wlselector/nekowall.conf" "$CONF/wlselector/wlselector.conf"
    hacer rm -rf "$CACHE/wlselector/nekowall"       # la caché de Qt: se regenera sola
    for f in steamapps config; do
        f="$DATOS/wlselector/steamcmd/home/Steam/$f/libraryfolders.vdf"
        grep -qsF "$DATOS/nekowall/" "$f" && hacer sed -i "s|$DATOS/nekowall/|$DATOS/wlselector/|g" "$f"
    done
    REGISTRO="$DATOS/wlselector/instalador/paquetes"
fi

hacer mkdir -p "$BIN" "$APPS"
if [ "$APPIMAGE_MODO" = 1 ]; then
    # El AppImage, en ~/Applications; en ~/.local/bin, dos lanzadores que lo abren (para la terminal, el menú y los atajos).
    IMG="$HOME/Applications/WLSelector.AppImage"
    for p in wlselector wlselector-gui; do
        if [ -f "$BIN/$p" ] && ! grep -qs "^# WLSelector (AppImage)" "$BIN/$p"; then
            preguntar "Ya tienes WLSelector instalado en $BIN (compilado, no el AppImage). ¿Cambiarlo por el AppImage?" \
                || { paso "No se ha cambiado nada."; exit 0; }
            break
        fi
    done
    hacer mkdir -p "$(dirname "$IMG")"
    if [ "$(readlink -f "$APPIMAGE")" != "$(readlink -f "$IMG" 2>/dev/null || true)" ]; then
        # (con un archivo nuevo y mv: si hay otro WLSelector.AppImage abierto, sigue funcionando con el suyo)
        hacer cp "$APPIMAGE" "$IMG.tmp"
        hacer chmod 755 "$IMG.tmp"
        hacer mv -f "$IMG.tmp" "$IMG"
    fi
    for p in wlselector:cli wlselector-gui:gui; do
        if [ "$SIMULAR" = 1 ]; then
            echo "   [simulado] escribir $BIN/${p%:*} (abre $IMG ${p#*:})"
        else
            # (en un archivo nuevo y con mv: si el programa de antes está en marcha, no se puede escribir encima)
            {
                printf '#!/bin/sh\n# WLSelector (AppImage): lo escribió «WLSelector.AppImage --integrar».\n'
                # El selector rápido ya preparado (Meta+Alt+W) se avisa con una señal, sin abrir el AppImage: así
                # aparece al instante (ver cmd/wlselector-gui/sesion.go).
                [ "${p#*:}" = gui ] && cat <<'RAPIDO'
if [ "$*" = --hud ]; then
    p=$(cat "${XDG_RUNTIME_DIR:-/tmp}/wlselector-hud-$(id -u).pid" 2>/dev/null) && [ -n "$p" ] &&
        tr '\0' ' ' 2>/dev/null < "/proc/$p/cmdline" | grep -q -- 'wlselector-gui --hud' && kill -USR1 "$p" 2>/dev/null && exit 0
fi
RAPIDO
                printf 'exec %s %s "$@"\n' "'$IMG'" "${p#*:}"
            } > "$BIN/${p%:*}.tmp"
            chmod 755 "$BIN/${p%:*}.tmp"
            mv -f "$BIN/${p%:*}.tmp" "$BIN/${p%:*}"
        fi
    done
    [ "$SIMULAR" = 1 ] || { mkdir -p "$(dirname "$REGISTRO")" && echo "$IMG" > "$(dirname "$REGISTRO")/appimage"; }
    # Su icono (si no tienes ya uno llamado «wlselector»).
    ICONOS="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/scalable/apps"
    if [ -z "$(find "${XDG_DATA_HOME:-$HOME/.local/share}/icons" "$HOME/.icons" \( -name wlselector.png -o -name wlselector.svg \) 2>/dev/null | head -n 1)" ]; then
        hacer mkdir -p "$ICONOS"
        hacer cp "$DIR/wlselector.svg" "$ICONOS/wlselector.svg"
        [ "$SIMULAR" = 1 ] || echo "$ICONOS/wlselector.svg" > "$(dirname "$REGISTRO")/icono"
    fi
else
    hacer install -m755 "$PROGRAMAS/wlselector" "$PROGRAMAS/wlselector-gui" "$BIN/"
fi
# El selector rápido que se queda preparado (Meta+Alt+W) es de la versión anterior: se cierra, y la próxima pulsación
# abre el de esta.
SELECTOR=$(cat "${XDG_RUNTIME_DIR:-/tmp}/wlselector-hud-$(id -u).pid" 2>/dev/null || true)
if [ -n "$SELECTOR" ] && tr '\0' ' ' 2>/dev/null < "/proc/$SELECTOR/cmdline" | grep -q -- 'wlselector-gui --hud'; then
    hacer kill "$SELECTOR" || true
fi
hacer install -m755 "$DIR/desinstalar.sh" "$BIN/wlselector-desinstalar"     # para quitarlo aunque ya no tengas el código
# Dónde está el código: el desinstalador borra también lo compilado (build/, con el Go descargado).
if [ "$SIMULAR" = 0 ] && [ "$PRECOMPILADO" = 0 ]; then mkdir -p "$(dirname "$REGISTRO")" && echo "$DIR" > "$(dirname "$REGISTRO")/codigo"; fi

# Escenas de Wallpaper Engine en vivo en KDE: el fondo «WLSelector · Escena», con un módulo C++ que se compila aquí para
# tu versión de Qt (el de un paquete ya compilado sirve si tu Qt es igual o más nuevo).
if [ "$ESCRITORIO" = kde ]; then
    PAQ_ESC=""
    if [ -d "$DIR/plasma/org.wlselector.escena" ]; then
        PAQ_ESC="$DIR/plasma/org.wlselector.escena"
    elif [ "$PRECOMPILADO" = 0 ]; then
        paso "Compilando el fondo de escenas en vivo para KDE…"
        if hacer "$DIR/packaging/plasma-escena/compilar.sh" "$DIR/build/org.wlselector.escena" >/dev/null; then
            PAQ_ESC="$DIR/build/org.wlselector.escena"
        else
            aviso "no se pudo compilar el fondo de escenas en vivo: las escenas se verán como bucle grabado."
        fi
    fi
    if [ -n "$PAQ_ESC" ]; then
        DEST_ESC="$HOME/.local/share/plasma/wallpapers/org.wlselector.escena"
        hacer rm -rf "$DEST_ESC"
        hacer mkdir -p "$(dirname "$DEST_ESC")"
        hacer cp -r "$PAQ_ESC" "$DEST_ESC"
    fi
fi

# Las escenas puestas siguen dibujando con el programa con el que arrancaron: las de una versión anterior se vuelven a
# poner con esta (las nuevas ya lo hacen solas al ver que el programa cambió).
[ "$SIMULAR" = 1 ] || "$BIN/wlselector" _refresh-scenes || true

# El icono: si hay uno llamado «wlselector» en los temas (el que se haya puesto el usuario), ese; si no, el genérico de fondos.
# El que se había puesto para NekoWall, su nombre de antes («nekowall»), pasa a llamarse «wlselector»: en sus carpetas de
# iconos se renombra (y se rehace la caché de iconos de GTK, si la había); en las del sistema se usa con su nombre.
ICONO=""
for d in "${XDG_DATA_HOME:-$HOME/.local/share}/icons" "$HOME/.icons"; do
    if [ -n "$(find "$d" \( -name wlselector.png -o -name wlselector.svg \) 2>/dev/null | head -n 1)" ]; then ICONO=wlselector; break; fi
    VIEJOS=$(find "$d" \( -name nekowall.png -o -name nekowall.svg \) 2>/dev/null || true)
    [ -n "$VIEJOS" ] || continue
    printf '%s\n' "$VIEJOS" | while IFS= read -r f; do hacer mv "$f" "$(dirname "$f")/wlselector.${f##*.}"; done
    for c in "$d"/*/icon-theme.cache; do
        if [ -f "$c" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; then
            hacer gtk-update-icon-cache -f -q -t "$(dirname "$c")" || true
        fi
    done
    ICONO=wlselector
    break
done
for n in wlselector nekowall; do
    [ -z "$ICONO" ] || break
    for d in /usr/local/share/icons /usr/share/icons; do
        if [ -n "$(find "$d" \( -name $n.png -o -name $n.svg \) 2>/dev/null | head -n 1)" ]; then ICONO=$n; break; fi
    done
done
[ -n "$ICONO" ] || ICONO=preferences-desktop-wallpaper

DESKTOP=$(sed "s|^Exec=wlselector-gui|Exec=$BIN/wlselector-gui|; s|^Icon=.*|Icon=$ICONO|" "$DIR/packaging/wlselector.desktop")
if [ "$SIMULAR" = 1 ]; then
    echo "   [simulado] escribir $APPS/wlselector.desktop"
else
    printf '%s\n' "$DESKTOP" > "$APPS/wlselector.desktop"
fi

# Icono en el escritorio (opcional). La carpeta cambia según el idioma: «Escritorio», «Desktop»…
CARPETA_ESC=$(xdg-user-dir DESKTOP 2>/dev/null || true)
{ [ -n "$CARPETA_ESC" ] && [ "$CARPETA_ESC" != "$HOME" ]; } || CARPETA_ESC="$HOME/Desktop"
if [ -d "$CARPETA_ESC" ] && preguntar "¿Poner también un icono de WLSelector en el escritorio ($CARPETA_ESC)?"; then
    if [ "$SIMULAR" = 1 ]; then
        echo "   [simulado] escribir $CARPETA_ESC/wlselector.desktop"
    else
        printf '%s\n' "$DESKTOP" > "$CARPETA_ESC/wlselector.desktop"
        chmod +x "$CARPETA_ESC/wlselector.desktop"   # sin esto MATE y KDE lo tratan como «no confiable»
        # «De confianza»: metadata::trusted (Caja, Nautilus) y metadata::trust (pcmanfm-qt / libfm); necesita gvfs.
        if command -v gio >/dev/null 2>&1; then
            gio set "$CARPETA_ESC/wlselector.desktop" metadata::trusted true 2>/dev/null || true
            gio set "$CARPETA_ESC/wlselector.desktop" metadata::trust true 2>/dev/null || true
        fi
    fi
fi

# ── Otros gestores de fondos (se pelearían con WLSelector por el fondo) ──────────
# Waywallen, swww/awww, wpaperd, hyprpaper, mpvpaper… arrancados por el usuario: se ofrece desactivarlos
# (su línea queda comentada con una marca, así se puede volver atrás) y cerrarlos.
if [ "$ESCRITORIO" = wlroots ] || [ "$ESCRITORIO" = niri ]; then
    OTROS="waywallen|swww-daemon|wpaperd|hyprpaper"   # para grep -E
    INI="${XDG_CONFIG_HOME:-$HOME/.config}/wayfire.ini"
    EN_INI=""
    [ -f "$INI" ] && EN_INI=$(grep -n -i -E "^[^#]*=.*($OTROS)" "$INI" | grep -v "_wlr-restore\|wlselector" || true)
    # Uno por línea (los nombres pueden llevar espacios).
    AUTO_XDG=$(for f in "${XDG_CONFIG_HOME:-$HOME/.config}"/autostart/*.desktop; do
                   grep -qs -i -E "^Exec=.*($OTROS)" "$f" && ! grep -qs "^Hidden=true" "$f" && printf '%s\n' "$f"
               done || true)
    EN_MARCHA=""
    # Waywallen suele ser una AppImage: se busca en la línea de órdenes, sin distinguir mayúsculas.
    pgrep -i -f waywallen >/dev/null 2>&1 && EN_MARCHA=" waywallen"
    for o in swww-daemon wpaperd hyprpaper; do pgrep -x "$o" >/dev/null 2>&1 && EN_MARCHA="$EN_MARCHA $o"; done
    if [ -n "$EN_INI$AUTO_XDG$EN_MARCHA" ]; then
        aviso "hay otro gestor de fondos que se pelearía con WLSelector:"
        [ -n "$EN_INI" ] && printf '      %s: %s\n' "$INI" "$EN_INI"
        [ -z "$AUTO_XDG" ] || printf '%s\n' "$AUTO_XDG" | sed 's/^/      /'
        [ -n "$EN_MARCHA" ] && echo "      en marcha:$EN_MARCHA"
        if preguntar "¿Desactivarlo? (su línea de arranque queda comentada, se puede volver a activar)"; then
            if [ -n "$EN_INI" ] && [ "$SIMULAR" = 0 ]; then
                cp "$INI" "$INI.antes-de-wlselector"
                for n in $(printf '%s\n' "$EN_INI" | cut -d: -f1); do
                    sed -i "${n}s|^|$MARCA|" "$INI"
                done
            fi
            [ -z "$AUTO_XDG" ] || printf '%s\n' "$AUTO_XDG" | while IFS= read -r f; do
                if [ "$SIMULAR" = 1 ]; then echo "   [simulado] Hidden=true en $f"; else printf 'Hidden=true\nX-WLSelector-Otro-Gestor=true\n' >> "$f"; fi
            done
            for o in $EN_MARCHA; do
                if [ "$o" = waywallen ]; then hacer pkill -i -f waywallen || true; else hacer pkill -x "$o" || true; fi
            done
            paso "Desactivado (copia de wayfire.ini en $INI.antes-de-wlselector)."
        fi
    fi
fi

# ── 4. Atajos ───────────────────────────────────────────────────────────────
if [ "$ESCRITORIO" = mate ]; then
    KB=org.mate.control-center.keybinding
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector/" name "'WLSelector · Selector rápido'"
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector/" action "'\"$BIN/wlselector-gui\" --hud'"
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector/" binding "'<Mod4><Alt>w'"
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector-peek/" name "'WLSelector · Mostrar escritorio'"
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector-peek/" action "'\"$BIN/wlselector\" peek'"
    hacer gsettings set "$KB:/org/mate/desktop/keybindings/wlselector-peek/" binding "'<Mod4><Alt>d'"
    ATAJOS="Meta+Alt+W abre el selector y Meta+Alt+D muestra los iconos con un vídeo de fondo (ya funcionan)."
    # Caja no puede enseñar sus iconos encima de un vídeo: se ofrecen los de WLSelector. Solo una vez (al actualizar se respeta
    # lo que el usuario tenga puesto) y solo si tiene iconos en el escritorio.
    PREGUNTADO="$(dirname "$REGISTRO")/iconos-mate"
    if [ ! -f "$PREGUNTADO" ] && [ "$(gsettings get org.mate.background show-desktop-icons 2>/dev/null)" = true ]; then
        echo "   Con un vídeo de fondo, los iconos de Caja quedan tapados. WLSelector puede dibujarlos encima, iguales y en el mismo sitio."
        if preguntar "¿Usar los iconos de WLSelector? (se cambia en Ajustes cuando quieras)"; then
            hacer "$BIN/wlselector" mate-desktop-icons on --gui "$BIN/wlselector-gui" || aviso "no se pudieron activar; puedes hacerlo en Ajustes → Iconos del escritorio."
        fi
        hacer mkdir -p "$(dirname "$PREGUNTADO")"
        hacer touch "$PREGUNTADO"
    fi
elif [ "$ESCRITORIO" = gnome ]; then
    # Atajos personalizados de GNOME / Cinnamon / Budgie (los mismos de Ajustes → Teclado; funcionan al momento).
    hacer "$BIN/wlselector" gnome-shortcut --gui "$BIN/wlselector-gui" || aviso "no se pudo registrar el atajo; hazlo en Ajustes → «Registrar atajo»."
    ATAJOS="Meta+Alt+W abre el selector y Meta+Alt+D muestra el escritorio con un vídeo de fondo (ya funcionan)."
elif [ "$ESCRITORIO" = x11 ]; then
    # Arranque al iniciar sesión y atajos: en los ajustes de XFCE o LXQt, o en el archivo del gestor de ventanas.
    hacer "$BIN/wlselector" x11-shortcut --gui "$BIN/wlselector-gui" || aviso "no se pudo registrar el atajo; hazlo en Ajustes → «Registrar atajo»."
    ATAJOS="Meta+Alt+W abre el selector. En XFCE y LXQt, Meta+Alt+D muestra los iconos con un vídeo de fondo."
elif [ "$ESCRITORIO" = wlroots ]; then
    # Arranque al iniciar sesión (autostart XDG y, en Wayfire, sway, labwc, Hyprland y Mango, su archivo) y atajo Meta+Alt+W.
    hacer "$BIN/wlselector" wlr-shortcut --gui "$BIN/wlselector-gui"
    ATAJOS="En Wayfire, sway, labwc, Hyprland y Mango, Meta+Alt+W abre el selector. En river añade el atajo a mano (docs/DETALLES.md);
    en COSMIC, en Ajustes → Teclado → Atajos de teclado → Atajos personalizados."
elif [ "$ESCRITORIO" = niri ]; then
    # ~/.config/niri/wlselector.kdl: atajo Meta+Alt+W y restaurar el fondo de vídeo al iniciar sesión.
    hacer "$BIN/wlselector" niri-shortcut --gui "$BIN/wlselector-gui"
    ATAJOS="Meta+Alt+W abre el selector (niri ya lo está usando)."
else
    # El atajo va en el .desktop (X-KDE-Shortcuts). Plasma 6.8 lo lee de applications/; el 6.3 (Debian 13), solo de
    # kglobalaccel/, como hacen las aplicaciones de KDE: un enlace allí sirve para los dos.
    hacer mkdir -p "$(dirname "$APPS")/kglobalaccel"
    hacer ln -sf ../applications/wlselector.desktop "$(dirname "$APPS")/kglobalaccel/wlselector.desktop"
    command -v kbuildsycoca6 >/dev/null 2>&1 && hacer kbuildsycoca6 >/dev/null 2>&1 || true
    ATAJOS="Cierra sesión y vuelve a entrar una vez para que KDE active Meta+Alt+W (selector)."
fi
# El selector rápido, preparado (oculto) al iniciar sesión: así también la primera pulsación del atajo es instantánea.
# Si en Ajustes se apaga «Tenerlo preparado», este arranque no hace nada. (Los escritorios que no leen autostart XDG,
# como niri o Wayfire, lo preparan en la primera pulsación.)
if [ "$SIMULAR" = 1 ]; then
    echo "   [simulado] escribir $CONF/autostart/wlselector-selector.desktop"
else
    mkdir -p "$CONF/autostart"
    printf '[Desktop Entry]\nType=Application\nName=WLSelector (selector rápido preparado)\nExec="%s" --hud --oculto\nIcon=wlselector\nNoDisplay=true\nX-KDE-autostart-phase=2\n' \
        "$BIN/wlselector-gui" > "$CONF/autostart/wlselector-selector.desktop"
fi

# ── Fin de la mudanza desde NekoWall ────────────────────────────────────────
# Sus iconos del escritorio vuelven (ya con WLSelector) y el fondo de cada pantalla se pone de nuevo con WLSelector. En
# KDE, el lanzador de NekoWall fijado en la barra de tareas (si lo había) pasa a ser el de WLSelector, en su sitio.
if [ "$MUDANZA" = 1 ]; then
    for e in $ICONOS_VIEJOS; do
        hacer "$BIN/wlselector" $e-desktop-icons on --gui "$BIN/wlselector-gui" \
            || aviso "no se pudieron volver a poner los iconos del escritorio: actívalos en Ajustes → Iconos del escritorio."
    done
    hacer "$BIN/wlselector" _mudanza $( [ "$ESCRITORIO" = kde ] && echo --pin ) \
        || aviso "no se pudo volver a poner el fondo de alguna pantalla: elígelo de nuevo en WLSelector."
fi

# ── Steam (opcional) ────────────────────────────────────────────────────────
# SteamCMD, el descargador oficial de Valve, para los fondos del Workshop de Wallpaper Engine. Va a
# ~/.local/share/wlselector/steamcmd (sin permisos de administrador). Si no se descarga ahora, WLSelector lo hace la primera
# vez que se inicia sesión en Steam. La contraseña la pide SteamCMD y no se guarda.
STEAMCMD="${XDG_DATA_HOME:-$HOME/.local/share}/wlselector/steamcmd"
if [ "$(uname -m)" = x86_64 ] && { tiene_32bit || [ "$SIMULAR" = 1 ]; } && [ ! -x "$STEAMCMD/linux32/steamcmd" ] \
   && preguntar_no "¿Descargar SteamCMD (unos 200 MB) para bajar fondos del Workshop de Wallpaper Engine? (opcional; también se puede más tarde desde WLSelector)"; then
    if hacer "$BIN/wlselector" steam install; then
        if preguntar_no "¿Iniciar sesión en Steam ahora? (hace falta una cuenta con Wallpaper Engine; la contraseña no se guarda)"; then
            hacer "$BIN/wlselector" steam login \
                || aviso "no se inició sesión: puedes hacerlo en WLSelector → Ajustes → Cuenta de Steam (o en la pestaña Steam de Workshop)."
        fi
    else
        aviso "no se pudo descargar SteamCMD: WLSelector lo intentará de nuevo al iniciar sesión en Steam."
    fi
fi

# ── Fin ─────────────────────────────────────────────────────────────────────
echo
if [ "$SIMULAR" = 1 ]; then paso "Simulación terminada: no se ha instalado ni cambiado nada."; exit 0; fi
paso "WLSelector $("$BIN/wlselector" --version 2>/dev/null | sed 's/^WLSelector //') instalado."
echo "   • Ábrelo desde el menú (WLSelector) o con:  $BIN/wlselector-gui"
echo "   • $ATAJOS"
echo "   • Primer paso: «Añadir → Carpeta…» con tus fondos."
[ "$APPIMAGE_MODO" = 0 ] || echo "   • El AppImage quedó en $IMG. Se actualiza solo: WLSelector avisa cuando hay una versión nueva (Ajustes → Actualizaciones)."
case ":$PATH:" in
    *":$BIN:"*) ;;
    # (Debian, Ubuntu…: ~/.profile ya lo añade si la carpeta existe, y ahora existe)
    *) if grep -qs '\.local/bin' "$HOME/.profile"; then
           echo "   • Para usar «wlselector» en la terminal, cierra sesión y vuelve a entrar (o usa $BIN/wlselector)."
       else
           aviso "$BIN no está en tu PATH: para usar «wlselector» en la terminal, añádelo a tu ~/.bashrc."
       fi ;;
esac
