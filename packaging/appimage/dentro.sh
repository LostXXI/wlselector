#!/bin/sh
# SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
# Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
# packaging/appimage/dentro.sh — lo ejecuta construir.sh DENTRO del contenedor de Debian 13 (no lo uses a mano): compila,
# arma build/appimage/AppDir con Qt y sus módulos, y crea dist/WLSelector-<versión>-x86_64.AppImage.
#
# Las bibliotecas van en usr/lib y se encuentran por RUNPATH ($ORIGIN…), no con LD_LIBRARY_PATH: así no las heredan los
# programas del sistema que abre WLSelector. Qt encuentra sus plugins y módulos con usr/bin/qt.conf.
# Del sistema se usan glibc, libstdc++, los drivers gráficos (OpenGL/EGL/Vulkan, DRM), Wayland, X11, fuentes, glib, D-Bus
# y udev: tienen que ser los de la máquina (los drivers) o los hay en todos los escritorios y son compatibles hacia atrás.

set -eu
cd /src
[ -f /etc/debian_version ] && [ -f go.mod ] || { echo "dentro.sh va dentro del contenedor (usa construir.sh)" >&2; exit 1; }

V='\033[1;32m'; N='\033[0m'
paso() { printf '%b==>%b %s\n' "$V" "$N" "$*"; }

OUT=/src/build/appimage
APP=$OUT/AppDir
Q=/usr/lib/x86_64-linux-gnu/qt6
SISTEMA="/usr/lib/x86_64-linux-gnu /lib/x86_64-linux-gnu /usr/lib/x86_64-linux-gnu/libproxy"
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
# (de las plataformas, solo Wayland y X11)
find "$APP/usr/plugins/platforms" -name '*.so' ! -name 'libqwayland-*' ! -name 'libqxcb.so' -delete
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
        libglib-2.0.so*|libgobject-2.0.so*|libgio-2.0.so*|libgmodule-2.0.so*|libgthread-2.0.so*) return 0 ;;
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

# RUNPATH: cada archivo, hacia usr/lib (el fondo de escenas de KDE no: lo carga Plasma con su Qt).
paso "Ajustando las rutas de las bibliotecas…"
find "$APP/usr/bin" "$APP/usr/lib" "$APP/usr/plugins" "$APP/usr/qml" -type f | while read -r f; do
    file -b "$f" | grep -q '^ELF' || continue
    rel=$(dirname "${f#"$APP/usr/"}" | sed 's|[^/]*|..|g')
    patchelf --set-rpath "\$ORIGIN/$rel/lib" "$f"
done
find "$APP/usr/lib" -maxdepth 1 -type f -exec patchelf --set-rpath '$ORIGIN' {} \;
strip --strip-unneeded "$APP/usr/lib/"*.so* 2>/dev/null || true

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
paso "Listo: dist/$NOMBRE ($(du -h "/src/dist/$NOMBRE" | cut -f1)). Necesita glibc ${GLIBC:-?} o más nueva."
