# WLSelector en AppImage

El AppImage es **un solo archivo** con WLSelector y todo lo que necesita su ventana (Qt y sus módulos): no se compila
nada y funciona en casi cualquier distribución. Lo único que pone de tu sistema son los programas que dibujan los vídeos
en tu escritorio (mpv, mpvpaper…), porque dependen de él.

## Requisitos

- **Linux de 64 bits (x86_64) con glibc 2.38 o más nueva:** Void, Arch, Artix, Debian 13, Ubuntu 24.04 o posterior,
  Fedora 39 o posterior, openSUSE Tumbleweed… No funciona en Debian 12 ni en Ubuntu 22.04 (son más antiguas).
  Para saber la tuya: `ldd --version | head -1`.
- **FUSE 3** (el programa `fusermount3`), que traen casi todas. Si al abrirlo sale un error de FUSE, ábrelo así:
  `./WLSelector-*.AppImage --appimage-extract-and-run`, o instala el paquete `fuse3`.
- Un escritorio compatible: KDE Plasma, MATE, XFCE, LXQt, niri, Wayfire, sway, labwc, Hyprland o un gestor de ventanas
  de X11 (i3, Openbox, IceWM, JWM, bspwm, Fluxbox…).

## 1. Abrirlo

Descarga `WLSelector-<versión>-x86_64.AppImage` de [Releases](https://github.com/LostXXI/wlselector/releases) y dale
permiso para ejecutarse:

- **Con la terminal** (en la carpeta donde lo descargaste):

  ```bash
  chmod +x WLSelector-*.AppImage
  ./WLSelector-*.AppImage
  ```

- **Con el gestor de archivos:** clic derecho en el archivo → *Propiedades* → *Permisos* → marca *Es ejecutable* (o
  *Permitir ejecutar como programa*) y ábrelo con doble clic.

En **niri** y en los gestores de ventanas sin escritorio (sin iconos ni gestor de archivos) usa la terminal: es solo
la primera vez.

## 2. Integrarlo en el sistema

La primera vez, la ventana pregunta **«¿Integrar WLSelector en el sistema?»**. Pulsa **Integrar**: se abre una terminal
que hace esto (y pregunta antes de cada cosa importante):

- Copia el AppImage a `~/Applications/WLSelector.AppImage` (ya puedes borrar el que descargaste).
- Pone `wlselector` y `wlselector-gui` en `~/.local/bin` para usarlo desde la terminal, y lo añade al **menú de
  aplicaciones** con su icono.
- Registra el atajo **Meta+Alt+W** (el selector rápido) y que tu fondo vuelva al iniciar sesión.
- En KDE, instala el fondo de escenas y ofrece el plugin de vídeo (*Smart Video Wallpaper Reborn*).
- Comprueba los programas que necesita tu escritorio y, si faltan, te los ofrece instalar (o te dice cuáles son).

También desde la terminal: `./WLSelector-*.AppImage --integrar` (con `--yes`, sin preguntas).

Si no lo integras, WLSelector funciona igual cada vez que abras el AppImage, pero sin menú ni atajo.

## 3. Abrirlo después, en cada escritorio

*Meta = tecla Windows.*

| Escritorio | Cómo abrirlo | Meta+Alt+W |
|---|---|---|
| **KDE Plasma** | Lanzador de aplicaciones → busca *WLSelector* | Después de cerrar sesión y volver a entrar una vez |
| **niri** | Tu lanzador (fuzzel, el de **Mod+D** en la configuración de niri) → *WLSelector*, o `wlselector-gui` en la terminal | Al momento |
| **Wayfire, sway, labwc, Hyprland** | Tu lanzador (wofi, fuzzel, rofi…) → *WLSelector* | Al momento (en river, añádelo a mano) |
| **MATE, XFCE, LXQt** | Menú → *Preferencias* / *Configuración* → *WLSelector* | Al momento |
| **i3, Openbox, IceWM, JWM, bspwm, Fluxbox** | Tu menú o lanzador (rofi, dmenu…) → `wlselector-gui` | Al momento (en bspwm, con `sxhkd` en marcha) |

## 4. Lo que necesita cada distribución

Las **imágenes** funcionan sin nada más. Para **vídeos y escenas** hacen falta estos programas, según tu escritorio:

| Escritorio | Programas |
|---|---|
| Todos | `ffmpeg`, `yt-dlp` (descargar con enlaces) y `xdg-open` (paquete `xdg-utils`) |
| KDE Plasma | `mpv` (el sonido de las escenas) y `kscreen-doctor` (viene con Plasma); el plugin de vídeo lo instala la integración |
| niri | `mpvpaper` y `awww` |
| Wayfire, sway, labwc, Hyprland… | `mpvpaper`, `swaybg`, `wlr-randr` y `lswt` |
| MATE, XFCE, LXQt y X11 | `mpv`, `xwinwrap`, `xprop`, `xdotool`, `xrandr` y `wmctrl` |

**La integración los instala por ti** en:

- **Void Linux / neko-void**, con cualquier escritorio (con `xbps-install`).
- **Debian 13 y Ubuntu 24.04 o posterior**, con KDE Plasma (con `apt`).
- **Arch / Artix**, con Wayfire, sway, labwc u otro compositor wlroots (con `pacman`; `mpvpaper` y `lswt` con `yay` o
  `paru`, del AUR).

En las demás combinaciones (Fedora, openSUSE, Debian con otro escritorio, Arch con KDE o niri…) **te dice cuáles faltan**
y los instalas tú. Los nombres de los paquetes suelen ser los de los programas; por ejemplo:

```bash
# Void (por si quieres hacerlo a mano)
sudo xbps-install -S mpv ffmpeg6 yt-dlp xdg-utils     # + niri: mpvpaper awww · wlroots: mpvpaper swaybg wlr-randr lswt
                                                     # + X11: xwinwrap xprop xdotool xrandr wmctrl
# Debian / Ubuntu
sudo apt install mpv ffmpeg yt-dlp xdg-utils          # + KDE: libkscreen-bin · X11: xdotool wmctrl x11-utils x11-xserver-utils
# Arch / Artix
sudo pacman -S mpv ffmpeg yt-dlp xdg-utils            # + wlroots: swaybg wlr-randr, y del AUR: mpvpaper lswt
# Fedora (mpv y ffmpeg completos están en RPM Fusion)
sudo dnf install mpv ffmpeg yt-dlp xdg-utils
# openSUSE Tumbleweed
sudo zypper install mpv ffmpeg yt-dlp xdg-utils
```

Si alguno no está en los repositorios de tu distribución (pasa con `xwinwrap`, `mpvpaper`, `awww` o `lswt` en algunas),
búscalo por su nombre: suele estar en un repositorio extra (AUR, COPR, OBS…).

**Steam (opcional):** para descargar fondos del Workshop de Wallpaper Engine hace falta poder ejecutar programas de 32
bits (SteamCMD lo es). La integración lo ofrece en Void, Debian/Ubuntu y Arch; en Fedora instala `glibc.i686 libgcc.i686`.

## 5. Actualizar

Descarga el AppImage nuevo y ábrelo: la ventana dice **«Este AppImage no es el integrado»** → **Integrar este**. Sustituye
al de `~/Applications` y lo deja todo igual (tu biblioteca, tus ajustes y tu fondo no se tocan). Desde la terminal:
`./WLSelector-nuevo.AppImage --integrar`.

## 6. Desinstalar

```bash
wlselector-desinstalar
```

(o `~/Applications/WLSelector.AppImage --desinstalar`). Quita el AppImage, el menú, los atajos, el arranque y los
datos de WLSelector. **Tus fondos siguen en su carpeta.**

## En la terminal

Después de integrarlo, `wlselector` funciona como siempre (`wlselector status`, `wlselector apply …`). Sin integrar:
`./WLSelector-*.AppImage cli status`; la ventana con opciones, `./WLSelector-*.AppImage gui --hud`.

## Cómo funciona por dentro

- Al abrirlo, el AppImage se monta en una carpeta temporal (`/tmp/.mount_…`) que desaparece al cerrarlo. Por eso lo que
  dura más (el arranque al iniciar sesión, los atajos, los procesos que dibujan el fondo) no apunta ahí, sino a
  lanzadores fijos en `~/.local/share/wlselector/appimage/`, que abren el AppImage. WLSelector los reescribe cada vez que
  se abre: si mueves el AppImage, basta con abrirlo una vez desde el sitio nuevo.
- Lleva el Qt 6.8 de Debian 13. De tu sistema usa glibc, los drivers gráficos (OpenGL, Vulkan), Wayland, X11, las
  fuentes, glib y D-Bus.
- El fondo de escenas de KDE (un módulo para el Qt de Plasma) está compilado con Qt 6.8: sirve con ese Qt o uno más nuevo.
- Las escenas y los vídeos usan la gráfica igual que la versión instalada.

## Construirlo

Hace falta Docker o Podman (compila dentro de Debian 13, sea cual sea tu sistema):

```bash
packaging/appimage/construir.sh
```

Deja `dist/WLSelector-<versión>-x86_64.AppImage` y su suma `.sha256`. La primera vez descarga la imagen de Debian con
Qt (~1 GB) y el [runtime oficial de AppImage](https://github.com/AppImage/type2-runtime), comprobando su suma.
