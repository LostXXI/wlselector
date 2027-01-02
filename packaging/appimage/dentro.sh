#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# packaging/appimage/dentro.sh — lo ejecuta construir.sh DENTRO del contenedor de Ubuntu 20.04 (no lo uses a mano): compila,
# arma build/appimage/AppDir con Qt y sus módulos, y crea dist/WLSelector-<versión>-x86_64.AppImage.
#
# Las bibliotecas van en usr/lib y se encuentran por RUNPATH ($ORIGIN…), no con LD_LIBRARY_PATH: así no las heredan los
# programas del sistema que abre WLSelector. Qt encuentra sus plugins y módulos con usr/bin/qt.conf.
# Del sistema se usan glibc, libstdc++, los drivers gráficos (OpenGL/EGL/Vulkan, DRM), Wayland, X11, fuentes, glib, D-Bus
# y udev: tienen que ser los de la máquina (los drivers) o los hay en todos los escritorios y son compatibles hacia atrás.
# Aparte, en usr/herramientas, los programas que dibujan el fondo (ver herramientas.sh y internal/sys/herramientas.go).

set -eu
cd /src
[ -f /etc/debian_version ] && [ -d /opt/herr ] && [ -f go.mod ] || { echo "dentro.sh va dentro del contenedor (usa construir.sh)" >&2; exit 1; }

V='\033[1;32m'; N='\033[0m'
paso() { printf '%b==>%b %s\n' "$V" "$N" "$*"; }

OUT=/src/build/appimage
APP=$OUT/AppDir
Q=${QT:-/opt/qt/6.8.3/gcc_64}
SISTEMA="$Q/lib /usr/local/lib /usr/lib/x86_64-linux-gnu /lib/x86_64-linux-gnu /usr/lib/x86_64-linux-gnu/libproxy"
export GOPATH=/src/build/go GOMODCACHE=/src/build/go/mod GOCACHE=$OUT/go-cache HOME=/tmp

rm -rf "$APP"
mkdir -p "$APP/usr/bin" "$APP/usr/lib" "$APP/usr/plugins" "$APP/usr/qml" "$APP/usr/plasma"

# ── Compilar ────────────────────────────────────────────────────────────────
paso "Compilando WLSelector (Go $(go env GOVERSION | sed 's/^go//'), Qt $(pkg-config --modversion Qt6Core))…"
go build -trimpath -ldflags "-s -w" -o "$APP/usr/bin/wlselector" ./cmd/wlselector
go build -trimpath -ldflags "-s -w" -o "$APP/usr/bin/wlselector-gui" ./cmd/wlselector-gui
paso "Compilando el fondo de escenas para KDE (con Qt 6.8: sirve para ese Qt o uno más nuevo)…"
packaging/plasma-escena/compilar.sh "$APP/usr/plasma/org.wlselector.escena" >/dev/null
VERSION=$("$APP/usr/bin/wlselector" --version | sed 's/^WLSelector //')

# ── Qt: plugins y módulos QML ───────────────────────────────────────────────
paso "Copiando Qt…"
for d in platforms wayland-shell-integration wayland-decoration-client wayland-graphics-integration-client xcbglintegrations \
         imageformats iconengines platforminputcontexts tls networkinformation; do
    [ -d "$Q/plugins/$d" ] && cp -r "$Q/plugins/$d" "$APP/usr/plugins/"
done
# (de las plataformas, solo Wayland, X11 y «offscreen», sin pantalla, para las pruebas)
find "$APP/usr/plugins/platforms" -name '*.so' ! -name 'libqwayland-*' ! -name 'libqxcb.so' ! -name 'libqoffscreen.so' -delete
mkdir -p "$APP/usr/qml/QtQuick" "$APP/usr/qml/Qt" "$APP/usr/qml/org/kde"
cp -r "$Q/qml/QtQml" "$Q/qml/QtCore" "$APP/usr/qml/"
cp -r "$Q/qml/Qt/labs" "$APP/usr/qml/Qt/"                 # (folderlistmodel: el diálogo de archivos de Qt)
cp -r "$Q/qml/org/kde/layershell" "$APP/usr/qml/org/kde/"
cp "$Q/qml/QtQuick/qmldir" "$Q/qml/QtQuick/plugins.qmltypes" "$Q/qml/QtQuick/libqtquick2plugin.so" "$APP/usr/qml/QtQuick/"
for m in Controls Dialogs Effects Layouts Shapes Templates Window tooling; do cp -r "$Q/qml/QtQuick/$m" "$APP/usr/qml/QtQuick/"; done
# Los estilos de controles que no se usan (WLEstilo va sobre Fusion; Basic es el de reserva).
for s in Imagine Material Universal designer; do rm -rf "$APP/usr/qml/QtQuick/Controls/$s"; done
cat > "$APP/usr/bin/qt.conf" <<'EOF'
[Paths]
Prefix = ..
Plugins = plugins
QmlImports = qml
Qml2Imports = qml
EOF

# ── Bibliotecas ─────────────────────────────────────────────────────────────
# Las que piden (DT_NEEDED) los programas, los plugins y los módulos, y las que piden esas, menos las del sistema.
del_sistema() {
    case "$1" in
        ld-linux*|libc.so*|libm.so*|libdl.so*|libpthread.so*|librt.so*|libresolv.so*|libutil.so*|libanl.so*|libnsl.so*) return 0 ;;
        libstdc++.so*|libgcc_s.so*) return 0 ;;
        libGL.so*|libEGL.so*|libGLX.so*|libGLdispatch.so*|libOpenGL.so*|libGLESv2.so*|libvulkan.so*|libdrm.so*|libgbm.so*) return 0 ;;
        libwayland-*) return 0 ;;
        libX11.so*|libX11-xcb.so*|libxcb.so.1|libXau.so*|libXdmcp.so*|libXext.so*|libXrender.so*) return 0 ;;
        libfontconfig.so*|libfreetype.so*|libharfbuzz.so*|libexpat.so*|libz.so*) return 0 ;;
        # (libgthread va dentro: casi vacía desde glib 2.32, y openSUSE la tiene en un paquete aparte que puede faltar)
        libglib-2.0.so*|libgobject-2.0.so*|libgio-2.0.so*|libgmodule-2.0.so*) return 0 ;;
        libdbus-1.so*|libudev.so*|libsystemd.so*) return 0 ;;
    esac
    return 1
}
necesita() { readelf -d "$1" 2>/dev/null | sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p'; }
buscar() {
    for d in $SISTEMA; do [ -e "$d/$1" ] && { readlink -f "$d/$1"; return 0; }; done
    return 1
}
LISTA=$(mktemp)
find "$APP/usr/bin" "$APP/usr/plugins" "$APP/usr/qml" -type f \( -name '*.so*' -o -perm -u+x \) | while read -r f; do
    file -b "$f" | grep -q '^ELF' && necesita "$f"
done | sort -u > "$LISTA"
HECHAS=$(mktemp)
while [ -s "$LISTA" ]; do
    SIGUIENTE=$(mktemp)
    while read -r lib; do
        grep -qxF "$lib" "$HECHAS" && continue
        echo "$lib" >> "$HECHAS"
        del_sistema "$lib" && continue
        origen=$(buscar "$lib") || { echo "aviso: no encuentro $lib" >&2; continue; }
        cp -L "$origen" "$APP/usr/lib/$lib"
        necesita "$origen" >> "$SIGUIENTE"
    done < "$LISTA"
    sort -u "$SIGUIENTE" > "$LISTA"
    rm -f "$SIGUIENTE"
done
rm -f "$LISTA" "$HECHAS"

# layer-shell-qt pide libOpenGL.so.0 (por cómo se enlaza con Qt) sin usar ninguna de sus funciones, y no todos los
# sistemas la tienen (Ubuntu solo con libopengl0): se quita esa dependencia a lo que no llama a nada de OpenGL.
find "$APP/usr" -type f | while read -r f; do
    file -b "$f" | grep -q '^ELF' || continue
    necesita "$f" | grep -qx 'libOpenGL.so.0' || continue
    nm -D --undefined-only "$f" 2>/dev/null | grep -qE ' gl[A-Z]' || patchelf --remove-needed libOpenGL.so.0 "$f"
done

# RUNPATH: cada archivo, hacia usr/lib (el fondo de escenas de KDE no: lo carga Plasma con su Qt).
paso "Ajustando las rutas de las bibliotecas…"
find "$APP/usr/bin" "$APP/usr/lib" "$APP/usr/plugins" "$APP/usr/qml" -type f | while read -r f; do
    file -b "$f" | grep -q '^ELF' || continue
    rel=$(dirname "${f#"$APP/usr/"}" | sed 's|[^/]*|..|g')
    patchelf --set-rpath "\$ORIGIN/$rel/lib" "$f"
done
find "$APP/usr/lib" -maxdepth 1 -type f -exec patchelf --set-rpath '$ORIGIN' {} \;
strip --strip-unneeded "$APP/usr/lib/"*.so* 2>/dev/null || true

# ── Programas del fondo (usr/herramientas) ──────────────────────────────────
# Programas aparte, con sus bibliotecas en herramientas/lib (no se mezclan con las de Qt). WLSelector los copia a una
# carpeta fija y los usa solo si el sistema no tiene los suyos.
paso "Copiando los programas del fondo (mpv, mpvpaper, swaybg, xwinwrap…)…"
HT=$APP/usr/herramientas
# La versión de la libva de dentro, como va en el nombre de su archivo (2.24 → 2400).
VA_DENTRO=$(readlink -f /opt/fx/lib/libva.so.2); VA_DENTRO=${VA_DENTRO##*/libva.so.2.}; VA_DENTRO=${VA_DENTRO%%.*}
case "$VA_DENTRO" in ""|*[!0-9]*) echo "error: no sé qué libva va dentro" >&2; exit 1 ;; esac
mkdir -p "$HT/bin" "$HT/libexec" "$HT/lib" "$HT/LICENCIAS/ubuntu"
cp /opt/herr/bin/* "$HT/bin/"
for p in xdotool xprop xrandr wmctrl; do cp "$(command -v "$p")" "$HT/bin/"; done
# Los que usan la gráfica para los vídeos (VA-API) buscan sus drivers en la carpeta de Ubuntu: un lanzador les da
# también las de las demás distribuciones (si el usuario no puso la suya).
for p in mpv mpvpaper ffmpeg ffprobe; do
    mv "$HT/bin/$p" "$HT/libexec/$p"
    {
        echo '#!/bin/sh'
        echo "# WLSelector (AppImage): $p con las bibliotecas que trae; ver usr/herramientas/LICENCIAS."
        echo '[ -n "${LIBVA_DRIVERS_PATH:-}" ] || export LIBVA_DRIVERS_PATH=/usr/lib/x86_64-linux-gnu/dri:/usr/lib64/dri-nonfree:/usr/lib64/dri-freeworld:/usr/lib64/dri:/usr/lib/dri:/run/opengl-driver/lib/dri'
        # La libva del sistema, si es igual o más nueva que la de dentro (el número va en el nombre del archivo:
        # libva.so.2.2400.0 es la 2.24) y tiene sus cuatro partes: es la que va con los controladores de vídeo del
        # sistema. Si no, la de dentro.
        echo 'for d in /usr/lib/x86_64-linux-gnu /usr/lib64 /usr/lib /lib/x86_64-linux-gnu /lib64; do'
        echo '    [ -e "$d/libva.so.2" ] || continue'
        echo '    v=$(readlink -f "$d/libva.so.2"); v=${v##*/libva.so.2.}; v=${v%%.*}'
        echo '    case "$v" in ""|*[!0-9]*) v=0 ;; esac'
        echo '    if [ "$v" -ge '"$VA_DENTRO"' ] && [ -e "$d/libva-drm.so.2" ] && [ -e "$d/libva-x11.so.2" ] && [ -e "$d/libva-wayland.so.2" ]; then'
        echo '        export LD_PRELOAD="$d/libva.so.2:$d/libva-drm.so.2:$d/libva-x11.so.2:$d/libva-wayland.so.2${LD_PRELOAD:+:$LD_PRELOAD}"'
        echo '    fi'
        echo '    break'
        echo 'done'
        if [ "$p" = mpvpaper ]; then
            # mpvpaper usa el EGL de Mesa del sistema, y el de una distribución reciente pide la Wayland con la que se
            # compiló (Mesa con Wayland 1.24: wl_fixes_interface). Con la de dentro (1.23) no arranca («Failed to get
            # EGL display»). Si la del sistema vale (tiene wl_proxy_marshal_flags: la 1.20 o más nueva), se carga
            # antes; si no (Ubuntu 20.04, Debian 11), la de dentro. Primero las carpetas de 64 bits (en Fedora, /usr/lib
            # es la de 32).
            echo 'for d in /usr/lib/x86_64-linux-gnu /usr/lib64 /usr/lib /lib/x86_64-linux-gnu /lib64; do'
            echo '    if [ -e "$d/libwayland-client.so.0" ]; then'
            echo '        grep -q wl_proxy_marshal_flags "$d/libwayland-client.so.0" && export LD_PRELOAD="$d/libwayland-client.so.0${LD_PRELOAD:+:$LD_PRELOAD}"'
            echo '        break'
            echo '    fi'
            echo 'done'
        fi
        echo 'exec "$(dirname "$(readlink -f "$0")")/../libexec/'"$p"'" "$@"'
    } > "$HT/bin/$p"
    chmod 755 "$HT/bin/$p"
done
# Sus bibliotecas, menos las del sistema (como arriba). gdk-pixbuf (swaybg) va dentro: la de Ubuntu lee PNG y JPEG sin
# cargar nada de fuera.
del_sistema_h() {
    case "$1" in libasound.so*) return 0 ;; esac
    # (libsystemd va dentro si algo la pide: Void, Gentoo o Alpine no tienen systemd)
    case "$1" in libsystemd.so*) return 1 ;; esac
    # La de Wayland 1.23 (la de la compilación) va dentro para estos programas: lo que se compila con ella pide la 1.20 o
    # más nueva, y Ubuntu 20.04 o Debian 11 tienen la 1.18. Es compatible hacia atrás. (libwayland-egl no: es de Mesa.)
    case "$1" in libwayland-client.so*|libwayland-cursor.so*) return 1 ;; esac
    del_sistema "$1"
}
LISTA=$(mktemp); HECHAS=$(mktemp); DEBS=$(mktemp)
for f in "$HT/bin/"* "$HT/libexec/"*; do file -b "$f" | grep -q '^ELF' && necesita "$f"; done | sort -u > "$LISTA"
while [ -s "$LISTA" ]; do
    SIGUIENTE=$(mktemp)
    while read -r lib; do
        grep -qxF "$lib" "$HECHAS" && continue
        echo "$lib" >> "$HECHAS"
        del_sistema_h "$lib" && continue
        origen=$(for d in /opt/fx/lib /opt/fx/lib/pulseaudio $SISTEMA; do [ -e "$d/$lib" ] && { readlink -f "$d/$lib"; break; }; done; true)
        [ -n "$origen" ] || { echo "aviso: no encuentro $lib" >&2; continue; }
        cp -L "$origen" "$HT/lib/$lib"
        case "$origen" in /opt/*) ;; *) dpkg -S "$origen" 2>/dev/null | cut -d: -f1 >> "$DEBS" ;; esac
        necesita "$origen" >> "$SIGUIENTE"
    done < "$LISTA"
    sort -u "$SIGUIENTE" > "$LISTA"
    rm -f "$SIGUIENTE"
done
for p in xdotool x11-utils x11-xserver-utils wmctrl; do echo "$p" >> "$DEBS"; done
find "$HT/bin" "$HT/libexec" -type f | while read -r f; do
    if file -b "$f" | grep -q '^ELF'; then patchelf --set-rpath '$ORIGIN/../lib' "$f"; fi
done
find "$HT/lib" -type f -exec patchelf --set-rpath '$ORIGIN' {} \;
strip --strip-unneeded "$HT/lib/"* 2>/dev/null || true
# Licencias: las de lo compilado en herramientas.sh y, de lo que viene de Ubuntu, su paquete y su archivo de copyright.
cp /opt/herr/licencias/* "$HT/LICENCIAS/"
sort -u "$DEBS" | while read -r d; do
    printf '%s %s\n' "$d" "$(dpkg-query -W -f='${Version}' "$d")"
    cp "/usr/share/doc/$d/copyright" "$HT/LICENCIAS/ubuntu/$d.txt" 2>/dev/null || true
done > "$HT/LICENCIAS/paquetes-ubuntu-20.04.txt"
rm -f "$LISTA" "$HECHAS" "$DEBS"
cat > "$HT/LICENCIAS/LEEME.txt" <<'FIN'
Programas que lleva el AppImage de WLSelector además de WLSelector
==================================================================

Son programas aparte: WLSelector los ejecuta, pero no están enlazados con él ni se han modificado. Cada uno tiene su
propia licencia (los archivos de esta carpeta). WLSelector los usa solo si tu sistema no tiene los suyos.

Compilados desde su código (versión y commit fijos en packaging/appimage/herramientas.sh):
  mpv 0.40.0 (GPL-2.0+), ffmpeg 7.1.1 (GPL, con x264), libplacebo 7.351.0 (LGPL-2.1+), mpvpaper 1.8 (GPL-3.0+),
  awww 0.12.1 (GPL-3.0), lswt 2.0.0 (GPL-3.0), swaybg 1.2.2 (MIT), wlr-randr 0.5.0 (MIT), xwinwrap (MIT),
  dav1d 1.5.5 (BSD-2-Clause), libva 2.24.1 (MIT), libdisplay-info 0.2.0 (MIT), PulseAudio 17.0 (solo la biblioteca cliente, LGPL-2.1+), Wayland 1.23.1 (MIT), xcb-util-cursor 0.1.6 (MIT), layer-shell-qt 6.3.6 (LGPL), Qt 6.8.3 (LGPL-3.0; código en https://download.qt.io/archive/qt/6.8/6.8.3/).

Su código, tal cual se compiló, se publica junto a cada versión del AppImage en
https://github.com/LostXXI/wlselector/releases (archivo WLSelector-<versión>-codigo-herramientas.tar).

El resto viene de los paquetes de Ubuntu 20.04 (lista en paquetes-ubuntu-20.04.txt, licencias en ubuntu/); su código
está en https://packages.ubuntu.com y en los repositorios de fuentes de Ubuntu.
FIN
# La marca: cambia si cambia cualquier archivo (WLSelector copia de nuevo solo entonces).
(cd "$HT" && find . -type f ! -name SELLO | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-16) > "$HT/SELLO"

# ── La raíz del AppImage ────────────────────────────────────────────────────
cp packaging/appimage/AppRun "$APP/AppRun"
chmod 755 "$APP/AppRun"
cp packaging/appimage/wlselector.svg "$APP/wlselector.svg"
ln -s wlselector.svg "$APP/.DirIcon"
sed 's|^Icon=.*|Icon=wlselector|' packaging/wlselector.desktop > "$APP/wlselector.desktop"
mkdir -p "$APP/packaging"
cp packaging/wlselector.desktop "$APP/packaging/"
cp install.sh desinstalar.sh LICENSE VERSION "$APP/"
ln -s usr/plasma "$APP/plasma"                       # (install.sh lo busca en plasma/)

GLIBC=$(find "$APP/usr" -type f \( -name '*.so*' -o -perm -u+x \) -exec objdump -T {} + 2>/dev/null \
        | grep -o 'GLIBC_[0-9.]*' | sort -Vu | tail -n 1 | sed 's/GLIBC_//')
echo "$GLIBC" > "$APP/GLIBC"                          # (AppRun avisa si la del sistema es más antigua)

# ── Empaquetar ──────────────────────────────────────────────────────────────
paso "Comprimiendo ($(du -sh "$APP" | cut -f1) sin comprimir)…"
export SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-$(git log -1 --format=%ct 2>/dev/null || stat -c %Y VERSION)}"
rm -f "$OUT/AppDir.squashfs"
mksquashfs "$APP" "$OUT/AppDir.squashfs" -root-owned -noappend -comp zstd -Xcompression-level 19 -quiet -no-progress
mkdir -p /src/dist
NOMBRE="WLSelector-$(echo "$VERSION" | tr '+' '-')-x86_64.AppImage"
cat "$OUT/runtime-x86_64" "$OUT/AppDir.squashfs" > "/src/dist/$NOMBRE"
chmod 755 "/src/dist/$NOMBRE"
rm -f "$OUT/AppDir.squashfs"
(cd /src/dist && sha256sum "$NOMBRE" > "$NOMBRE.sha256")
# El código de los programas del fondo, tal cual se compiló (se publica junto al AppImage).
CODIGO="WLSelector-$(echo "$VERSION" | tr '+' '-')-codigo-herramientas.tar"
tar -C /opt/herr -cf "/src/dist/$CODIGO" fuentes licencias
(cd /src/dist && sha256sum "$CODIGO" > "$CODIGO.sha256")
paso "Listo: dist/$NOMBRE ($(du -h "/src/dist/$NOMBRE" | cut -f1)). Necesita glibc ${GLIBC:-?} o más nueva."
