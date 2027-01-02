# WLSelector

Pon **imágenes y vídeos** como fondo de pantalla en Linux, con **KDE Plasma**, **MATE**, **XFCE**, **LXQt**, **niri**,
**Wayfire**, **sway**, **labwc**, **Hyprland** o un gestor de ventanas (i3, Openbox, IceWM, JWM, bspwm, Fluxbox…), en
casi cualquier distribución: Void / neko-void, Arch, Debian, Ubuntu, Linux Mint, Fedora, openSUSE…
Trae un buscador de fondos (**Workshop**) y un **instalador de fondos con enlaces**: pegas un enlace (YouTube,
Reddit…) y lo descarga en la calidad que elijas.

> [!IMPORTANT]
> ## ⚠️ Para los fondos de Wallpaper Engine necesitas tener Wallpaper Engine
>
> Los fondos del **Workshop de Steam** (escenas, vídeos y demás de Wallpaper Engine) solo funcionan si tienes
> **una cuenta de Steam con [Wallpaper Engine](https://store.steampowered.com/app/431960/Wallpaper_Engine/) comprado**.
> Steam solo deja descargar ese Workshop a quien tiene Wallpaper Engine, y las escenas necesitan sus efectos y shaders,
> que WLSelector **no puede repartir** (son de Wallpaper Engine).
>
> - **No hace falta Windows ni abrir Wallpaper Engine:** WLSelector inicia sesión en Steam, instala Wallpaper Engine con
>   SteamCMD (el descargador oficial de Valve) y se queda solo con lo que necesitan las escenas (unos 90 MB).
> - **Sin Wallpaper Engine** puedes usar todo lo demás: tus imágenes y vídeos, los buscadores de Wallhaven y yande.re y los enlaces
>   (YouTube, Reddit…).

> **Antes se llamaba NekoWall.** Si lo tenías instalado, al instalar WLSelector se muda solo: tus ajustes, tu
> biblioteca, tus favoritos, SteamCMD y tu sesión de Steam pasan al nombre nuevo, y tu fondo sigue puesto (ver
> [Actualizar desde NekoWall](#actualizar-desde-nekowall)).

## Dónde funciona

| | Con el AppImage | Compilando (`install.sh`) |
|---|---|---|
| **Distribuciones** | Cualquiera con glibc 2.30 o más nueva (de 2020 en adelante): Ubuntu 20.04+, Mint 20+, Debian 13+, Slackware 15.0+, Kali, Fedora, RHEL/AlmaLinux/Rocky 9+, openSUSE Leap 15.6+ y Tumbleweed, Mageia, Arch, CachyOS, Manjaro, Artix, Void… | Void, Arch/Artix, Debian 13+, Ubuntu 25.04+, Fedora, openSUSE (hace falta Qt 6.8) |
| **Vídeos y escenas** | En todas: el AppImage trae mpv, mpvpaper, swaybg, xwinwrap y ffmpeg | Donde la distribución tenga esos programas (el instalador dice cuáles faltan) |
| **Escritorios** | KDE Plasma 6, MATE, XFCE, LXQt, niri, Wayfire, sway, labwc, Hyprland y otros compositores Wayland con capas de fondo, gestores de ventanas de X11 | Los mismos |
| **En pruebas** | GNOME, Cinnamon y Budgie: imágenes, vídeos y escenas (en Wayland, por Xwayland y sin pausa automática con ventanas encima) | Los mismos |
| **Todavía no** | KDE Plasma 5 (WLSelector lo dice al abrirlo); sistemas sin glibc (Alpine) | |

## La forma más fácil: AppImage

Un solo archivo que funciona en casi cualquier distribución, sin compilar ni instalar nada (trae también los programas
que dibujan el fondo):

1. Descarga `WLSelector-<versión>-x86_64.AppImage` de [Releases](https://github.com/LostXXI/wlselector/releases).
2. Ábrelo:

   ```bash
   chmod +x WLSelector-*.AppImage
   ./WLSelector-*.AppImage
   ```

3. La ventana pregunta **«¿Integrar WLSelector en el sistema?»** → **Integrar**: lo añade al menú de aplicaciones, con
   el atajo **Meta+Alt+W** (en KDE, también el plugin de vídeo).

Desde la 0.3.7 **se actualiza solo**: cuando hay una versión nueva en GitHub, la ventana lo dice y **Actualizar** la
descarga, comprueba que llegó entera y la pone en su sitio (Ajustes → Actualizaciones).

Después, ábrelo desde el menú, con **Meta+Alt+W** o, en niri y los gestores de ventanas sin menú, desde tu lanzador
(fuzzel, rofi…) o con `wlselector-gui`. Cómo se abre en cada escritorio, qué hace falta en cada distribución, cómo
actualizarlo y desinstalarlo: **[WLSelector en AppImage](docs/APPIMAGE.md)**.

Si prefieres instalarlo compilando el código (o lo vas a modificar), sigue estos pasos:

## Instalación paso a paso

### Paso 1 · Comprueba tu escritorio

Abre una terminal y escribe:

```bash
echo $XDG_CURRENT_DESKTOP
```

- Si sale **KDE**, **MATE**, **XFCE**, **LXQt**, **niri**, **wayfire**, **sway**, **labwc**, **Hyprland** o un gestor de
  ventanas de X11 (**i3**, **Openbox**, **IceWM**, **JWM**, **bspwm**, **Fluxbox**…) → sigue al paso 2. Si no sale nada y usas uno
  de esos, también.
- Si sale **COSMIC** → funciona (aún en pruebas): las imágenes van en la configuración de su fondo y los vídeos encima.
- Si sale otro compositor Wayland → suele funcionar como Wayfire (si deja poner capas de fondo).
- Si sale **GNOME**, **Cinnamon** o **Budgie** → funciona, pero aún está en pruebas: si algo falla, avísanos. Con Wayland,
  los vídeos van por Xwayland (lo traen casi todas las distribuciones) y no se pausan solos cuando hay ventanas encima.

### Paso 2 · Descarga WLSelector

```bash
git clone https://github.com/LostXXI/wlselector.git
cd wlselector
```

> **Sin compilar:** en [Releases](https://github.com/LostXXI/wlselector/releases) está la versión **precompilada**
> (`wlselector-<versión>-linux-x86_64.tar.gz`: descomprímela y sigue con el paso 3; el instalador no compila nada) y la
> **portable** (`…-portable-…`: se usa desde su carpeta o un USB, sin instalar; lee su `LEEME.txt`). Necesitan glibc 2.34
> y Qt 6.8 o más nuevos.

> ¿Sale `git: command not found`? Instálalo primero: `sudo xbps-install -S git` en Void (o `doas` en vez de `sudo`),
> `sudo apt install git` en Debian/Ubuntu, `sudo dnf install git` en Fedora, `sudo zypper install git` en openSUSE o
> `sudo pacman -S git` en Arch.

### Paso 3 · Ejecuta el instalador

```bash
./install.sh
```

Responde **S** (sí) a todas las preguntas y escribe tu contraseña cuando la pida.
Tarda unos minutos: instala lo que falte y compila el programa. Cuando termine, WLSelector estará en el
menú de aplicaciones.

> **Fedora y openSUSE:** el instalador usa `dnf` o `zypper`. Sus ffmpeg no traen todos los formatos de vídeo (los
> completos están en RPM Fusion y Packman). `mpvpaper`, `awww`, `lswt` y `xwinwrap` no están en sus repositorios (en
> openSUSE, solo falta `xwinwrap`): el instalador te dice cuáles faltan; el AppImage los trae.
>
> **Ubuntu 24.04, Linux Mint 22, Debian 12:** su Qt es anterior al 6.8 y WLSelector no se puede compilar ahí: usa el
> AppImage.

> Si sale un error con **«unresolvable shlib»** (Void), tu sistema necesita actualizarse. El instalador **no lo hace por ti**
> (actualizar puede cambiar el núcleo y recompilar drivers como NVIDIA): te avisa de qué se actualizaría.
> Actualiza tú con `sudo xbps-install -Su`, reinicia, comprueba que todo arranca y vuelve a ejecutar `./install.sh`.

> **Debian 13 con KDE Plasma:** el instalador usa `apt` (solo ejecuta `apt-get update`, que trae la lista de paquetes al
> día: no actualiza el sistema). Debian trae Go 1.24 y WLSelector necesita el 1.25: Go lo descarga solo para compilar y lo
> guarda en la carpeta `build/`, sin tocar el tuyo. `matugen` (colores del sistema según el fondo) no está en Debian:
> el instalador ofrece descargar el binario oficial en `~/.local/bin`, comprobando su suma. Si al instalar Debian pusiste
> contraseña de root, tu usuario no puede usar `sudo`: ejecuta `su -c 'adduser TU_USUARIO sudo'`, cierra sesión y vuelve a entrar.

> **Arch / Artix con Wayfire, sway, labwc…:** el instalador detecta el compositor aunque `XDG_CURRENT_DESKTOP`
> diga otra cosa (p. ej. `LXQt`), instala lo de los repos con `pacman` y `mpvpaper`/`lswt` con `yay` o `paru`.
> Si usas **Waywallen** u otro gestor de fondos (swww, wpaperd, hyprpaper), te ofrece desactivarlo: su línea
> de arranque queda comentada (con copia `wayfire.ini.antes-de-wlselector`). Si usas los iconos de
> **pcmanfm-qt**, no hay que tocar nada: WLSelector pone el vídeo detrás de ellos.

**Opciones del instalador** (se pueden combinar, por ejemplo `./install.sh --yes --niri`):

| Opción | Qué hace |
|---|---|
| `--yes` o `-y` | Responde «sí» a todo: instala sin hacer preguntas |
| `--dry-run` | Muestra lo que haría, sin instalar ni cambiar nada (para mirar antes) |
| `--uninstall` | Desinstala WLSelector sin dejar restos (igual que `desinstalar.sh`; mira [Desinstalar](#actualizar-o-desinstalar)) |
| `--deps-only` | Solo instala los paquetes que faltan, sin compilar WLSelector |
| `--kde` / `--mate` / `--xfce` / `--lxqt` / `--x11` / `--niri` / `--wlroots` | Elige el escritorio a mano (normalmente lo detecta solo; `--x11` = i3, Openbox, IceWM, JWM…; `--wlroots` = Wayfire, sway, labwc…) |
| `--help` o `-h` | Muestra esta ayuda |

### Paso 4 · Solo KDE: cierra sesión y vuelve a entrar

Hazlo **una vez**, para que funcione el atajo **Meta+Alt+W**. (En los demás no hace falta: el atajo funciona al momento.)

**Vídeos de fondo en KDE:** necesitan el plugin *Smart Video Wallpaper Reborn*. Si no lo tienes, el instalador pregunta si
lo instala para tu usuario (descarga la versión oficial y comprueba su suma). Si dijiste que no, vuelve a ejecutar
`./install.sh`, o instálalo a mano: clic derecho en el escritorio → **Configurar el escritorio y el fondo de pantalla…** →
**Obtener nuevos complementos…** → búscalo → **Instalar**. Sin él, las imágenes funcionan igual.

### Paso 5 · Añade tus fondos

1. Abre **WLSelector** desde el menú. A la izquierda están sus secciones: **Biblioteca**, **Workshop**, **Ajustes** y
   **Acerca de**.
2. Copia tus imágenes y vídeos en la carpeta **`WLSelector`**, dentro de tu carpeta de **Imágenes**
   (`~/Pictures/WLSelector`; si venías de NekoWall, `~/Pictures/nekowallpapers`). WLSelector la crea solo y lo que
   copies ahí **aparece automáticamente**.
   El botón **Añadir** (arriba a la derecha, en la Biblioteca) la abre con **Abrir «Mis fondos»**. ¿Ya tienes tus fondos
   en otra carpeta? **Añadir → Carpeta…**.
   ¿No tienes fondos? Entra en **Workshop** y descárgalos con un clic.
3. Pulsa **Aplicar** en el que quieras (o haz doble clic). ¡Listo! 🎉

Para cambiar de fondo sin abrir la ventana, pulsa **Meta+Alt+W** (o el botón **Selector rápido**, abajo a la izquierda).

### Paso 6 (opcional) · Fondos de Wallpaper Engine

Necesitas una cuenta de Steam con **Wallpaper Engine comprado** (ver el aviso de arriba). No hace falta Windows, ni
instalar Steam, ni abrir Wallpaper Engine.

1. Entra en **Workshop → Steam · Wallpaper Engine** y pulsa **Iniciar sesión en Steam**.
2. Escribe tu cuenta y tu contraseña (WLSelector no la guarda). **Ten el teléfono a mano:** si tu cuenta usa Steam
   Guard, abre la app de Steam y pulsa **Aprobar** (o escribe el código que te pida). La ventana se cierra sola.
3. Para las **escenas**, pulsa **Instalar Wallpaper Engine**. Descarga unos 780 MB (verás la barra de progreso) y
   se queda solo con lo que necesitan las escenas: unos 90 MB. Los vídeos del Workshop no lo necesitan.
4. Busca un fondo, elígelo y pulsa **Descargar y aplicar**.
5. (Opcional) En *Ajustes → Steam y Wallpaper Engine* puedes poner **tu propia clave de la API de Steam** (gratis, en
   [steamcommunity.com/dev/apikey](https://steamcommunity.com/dev/apikey); la ventana explica cómo). Con ella la
   búsqueda usa la API oficial de Steam. Sin clave, busca en la página pública del Workshop, como siempre.

> La primera vez se descarga SteamCMD, el descargador oficial de Valve (unos 200 MB). Es un programa de 32 bits: si
> faltan sus librerías, WLSelector te dice qué instalar.

## Versión portable

¿Quieres llevar WLSelector en un USB o probarlo sin instalarlo? Pon un archivo vacío llamado `portable` junto a `wlselector` y
`wlselector-gui`: todo lo suyo (ajustes, biblioteca, cachés) se guarda en la carpeta `datos` de al lado y los fondos nuevos
en `fondos`, también al lado. Si mueves la carpeta, la biblioteca la sigue. Para quitarlo, `./desinstalar.sh`
dentro de la carpeta.

La portable empieza en **modo prueba**: los fondos son solo para esta sesión, no se añade nada al arranque y, al iniciar
la próxima sesión (o al cerrar WLSelector eligiendo *Quitar el fondo*), el escritorio queda como estaba, aunque el
pendrive ya no esté. Si usas otro programa de fondos (Waywallen, swww…), no se desactiva. Para que los fondos se queden,
activa *Ajustes → Versión portable → Mantener el fondo al iniciar sesión*. Más detalles en [DETALLES](docs/DETALLES.md#versión-portable).

📖 **Tutorial paso a paso:** [WLSelector en un pendrive](docs/PORTABLE-USB.md) (formato del pendrive, abrirlo, el modo
prueba, expulsarlo y qué hacer si no abre).

## Atajos de teclado

*Meta = tecla Windows.*

| Atajo | Qué hace |
| --- | --- |
| **Meta+Alt+W** | Abre el selector rápido (desde cualquier sitio) |
| ← → / ↑ ↓ | En el selector: moverse entre vídeos / imágenes |
| **Enter** · **Esc** | En el selector: aplicar · cerrar |
| **P** | En el selector, con varias pantallas: elegir en cuál se aplica (o en todas) |
| **Meta+Alt+D** | En MATE, XFCE y LXQt, con un vídeo que tapa los iconos: verlos (otra vez para volver) |

## Si algo no funciona

| Problema | Solución |
| --- | --- |
| Meta+Alt+W no hace nada en KDE | Cierra sesión y vuelve a entrar una vez |
| En KDE los vídeos no se aplican | Falta el plugin de vídeo: vuelve a ejecutar `./install.sh` y responde «s» (paso 4) |
| En MATE no veo los iconos con un vídeo de fondo | El instalador te ofrece los iconos de WLSelector; si dijiste que no, activa *Ajustes → UI → Iconos del escritorio → Usar los iconos del escritorio de WLSelector*: se ven encima del vídeo, igual que los de Caja (o pulsa **Meta+Alt+D** para verlos un momento) |
| En XFCE o LXQt no veo los iconos con un vídeo de fondo | Activa *Ajustes → UI → Iconos del escritorio → Usar los iconos del escritorio de WLSelector*, o pulsa **Meta+Alt+D**. En LXQt hace falta un compositor, por ejemplo `picom` |
| En IceWM el fondo no vuelve al entrar | Elige la sesión **IceWM Session** en la pantalla de entrada: la otra no ejecuta los programas de inicio |
| En bspwm no funciona Meta+Alt+W | Tiene que estar en marcha `sxhkd`, el programa que lleva los atajos |
| Equipo antiguo: la imagen se congela o la gráfica se reinicia | WLSelector detecta las gráficas antiguas (OpenGL 2.1 o menos) y usa un modo seguro. Si no detecta la tuya, ejecuta `~/.local/bin/wlselector gpu old` y vuelve a poner el fondo. Para volver a lo normal: `wlselector gpu auto` |
| Al iniciar sesión en Steam se queda «Esperando a Steam…» | Abre la **app de Steam** del teléfono y aprueba el inicio de sesión (Steam Guard). Si tardas más de un par de minutos, cancela y vuelve a empezar |
| Steam dice que tu cuenta no tiene Wallpaper Engine | Steam solo deja descargar su Workshop (y Wallpaper Engine) a quien lo compró: cómpralo en Steam con esa cuenta |
| La instalación de Wallpaper Engine se cortó | Pulsa **Volver a intentar**: sigue donde lo dejó. Hacen falta unos 800 MB libres mientras se instala |
| `wlselector: command not found` | Añade `export PATH="$HOME/.local/bin:$PATH"` a tu `~/.bashrc` (el menú y los atajos funcionan igual) |

¿Otra cosa? Abre un [*issue*](https://github.com/LostXXI/wlselector/issues/new/choose) con la plantilla «Algo no
funciona». En [cómo informar de un fallo](docs/INFORMAR-FALLOS.md) están las órdenes que sacan el informe de tu
sistema y los registros de cada parte de WLSelector (la ventana, el selector rápido, las escenas, Steam…), ya sin tu
carpeta personal ni tu cuenta de Steam.

## Actualizar o desinstalar

### Actualizar

Depende de cómo lo tengas:

| Cómo lo tienes | Qué hacer |
| --- | --- |
| **AppImage integrado, 0.3.7 o posterior** | Nada: al abrir WLSelector, si hay una versión nueva, sale arriba **«Hay una versión nueva»** → **Actualizar**. La descarga, comprueba que llegó entera y la pone en su sitio; luego **Reiniciar WLSelector**. Tu biblioteca, tus ajustes y tu fondo se quedan. También en *Ajustes → Actualizaciones → Buscar ahora* |
| **AppImage integrado, anterior a la 0.3.7** | Una sola vez a mano: descarga el AppImage nuevo de [Releases](https://github.com/LostXXI/wlselector/releases), `chmod +x` (o *Propiedades → Ejecutable*), ábrelo y pulsa **Integrar este** en el aviso de arriba. Desde ahí se actualiza solo |
| **AppImage sin integrar** (lo abres desde Descargas) | No se actualiza solo: no hay un archivo fijo que cambiar. Pulsa **Integrar** una vez y desde ahí sí |
| **Versión portable** (pendrive) | Copia el AppImage nuevo al pendrive en lugar del viejo |
| **Desde el código** (`install.sh`) | En la carpeta `wlselector`: `git pull` y después `./install.sh` |

En *Ajustes → Actualizaciones* hay dos casillas, **«Buscar actualizaciones al abrir WLSelector»** e **«Incluir las
versiones de prueba»**, y las dos vienen activadas. Hasta la 1.0 todas las versiones son de prueba: si desmarcas la segunda, no te llegará ninguna hasta
entonces. WLSelector solo lee la lista pública de versiones de GitHub: no envía nada tuyo. Más detalles en
[WLSelector en AppImage](docs/APPIMAGE.md#5-actualizar).

Después de actualizar, la primera vez que abres WLSelector sale una ventana con **las novedades** de la versión, en tu
idioma. Puedes volver a verlas en *Ajustes → Actualizaciones → Ver novedades*.

### Icono propio

Guarda tu imagen como `~/.local/share/icons/hicolor/256x256/apps/wlselector.png` y vuelve a ejecutar
`./install.sh`: el menú, el escritorio y la barra de tareas usan tu icono en vez del genérico de fondos.

### Actualizar desde NekoWall

WLSelector se llamaba NekoWall. En la carpeta del código de siempre, `git pull` y `./install.sh` (GitHub redirige
el repositorio viejo al nuevo). El instalador lo ve y muda lo tuyo:

- Tus **ajustes, biblioteca y favoritos, SteamCMD con tu sesión de Steam y las cachés** pasan de `nekowall` a
  `wlselector` (en `~/.config`, `~/.local/share` y `~/.cache`). Se mueven, no se copian: es instantáneo.
- Se quitan el programa `nekowall`, su arranque y sus atajos, y se ponen los de WLSelector (Meta+Alt+W sigue igual;
  en KDE, cierra sesión y vuelve a entrar una vez). En KDE, si tenías NekoWall fijado en la barra de tareas, en su
  sitio queda WLSelector.
- Si te habías puesto un **icono propio** para NekoWall (`nekowall.png` en `~/.local/share/icons`), pasa a llamarse
  `wlselector.png` y WLSelector lo usa en el menú, en el escritorio y en la barra de tareas.
- El fondo de cada pantalla se vuelve a poner, ya con WLSelector (en KDE, también el de las pantallas que ahora no
  están conectadas).
- **Tu carpeta de fondos sigue siendo `~/Pictures/nekowallpapers`**: no se mueve ni se renombra (las instalaciones
  nuevas usan `~/Pictures/WLSelector`).

La versión portable muda sus ajustes, su biblioteca y su SteamCMD (la carpeta `datos`) la primera vez que la abres.

### Desinstalar

En cualquier carpeta,

```bash
wlselector-desinstalar
```

(o `./desinstalar.sh` dentro de la carpeta `wlselector`, que es lo mismo que `./install.sh --uninstall`). No deja restos:

- **Quita el fondo que puso WLSelector.** Vuelve el que tenía tu escritorio antes de usarlo por primera vez o, si no se sabe
  (instalaciones anteriores a esta versión), el predeterminado del escritorio. Los vídeos se paran.
- Borra el programa, sus atajos y su arranque, y devuelve los iconos a tu escritorio de siempre.
- Borra sus ajustes, la biblioteca, las cachés y miniaturas, SteamCMD y tu sesión de Steam.
- Te enseña los **paquetes que instaló WLSelector** y te pregunta si los quitas. Los que ya tenías antes, o los que ahora usa
  otro programa, no se tocan (`--keep-packages` los deja todos). En KDE también quita el plugin de vídeo, si lo instaló él.

**Tus fondos no se tocan:** `~/Pictures/WLSelector` (o `~/Pictures/nekowallpapers`, si venías de NekoWall) y las
carpetas que añadiste se quedan donde están. Para mirar antes
sin cambiar nada, añade `--dry-run`.

---

## ¿Qué es WLSelector y cómo funciona?

WLSelector es un gestor de fondos de pantalla. Reúne tus imágenes y vídeos en una **biblioteca** con
miniaturas y te deja cambiarlos con un clic o con el **selector rápido** (Meta+Alt+W), que muestra tus
fondos en dos carruseles: vídeos en horizontal e imágenes en vertical.

- **No copia tus archivos**: solo recuerda dónde están.
- **Tiene su propia carpeta** (`~/Pictures/WLSelector`) y **vigila tus carpetas**: si copias o borras
  fondos en ellas, la biblioteca se actualiza sola.
- **Workshop**: busca y descarga fondos de [Wallhaven](https://wallhaven.cc) e ilustraciones de
  [yande.re](https://yande.re) sin salir de WLSelector (solo contenido apto). Se guardan en su carpeta y aparecen
  solos en la biblioteca.
- **Instalador de fondos con enlaces** («Descargar con enlace», el botón azul de la Biblioteca): pega un
  enlace de YouTube, Reddit, una página con vídeo o un archivo directo, mira la vista previa y elige la
  calidad (de menor a mayor). Se descarga sin audio, o con él si marcas «Con audio».
- **Fondos de Wallpaper Engine** (Workshop de Steam): en *Workshop → Steam · Wallpaper Engine* buscas y exploras su
  Workshop (por popularidad, género, resolución…) y ves tus suscripciones; también puedes pegar el enlace de un fondo en
  «Descargar con enlace». Solo se usa el Workshop de Wallpaper Engine: el de otros juegos no. Hace falta una cuenta de Steam con Wallpaper Engine, pero **no hay que abrirlo** ni instalar Steam: WLSelector
  usa SteamCMD, el descargador oficial de Valve, y se queda solo con el vídeo, que funciona sin conexión. El contenido
  para adultos está bloqueado hasta que lo actives en *Ajustes → Steam y Wallpaper Engine*. Las **escenas** (imágenes con
  efectos animados, partículas, textos y relojes, scripts, modelos 3D y marionetas) WLSelector las dibuja él mismo, en
  vivo: reaccionan al ratón (el paralaje de su autor y, si quieres, una **cámara que sigue al ratón**: *Ajustes →
  Escenas* o las opciones de cada escena), a la música y a lo que suena en los reproductores. Con una gráfica antigua
  se ven como un vídeo en bucle. Necesitan Wallpaper Engine: el botón **Instalar Wallpaper Engine** lo instala con
  SteamCMD y se queda solo con lo que usan (unos 90 MB), sin abrirlo nunca.
- **Varias pantallas**: cada una puede tener su propio fondo (imagen o vídeo). El fondo se aplica en la
  pantalla donde está el ratón, o eliges otra (o todas) con el botón del selector o de la biblioteca.
- **Colores según el fondo** (opcional, desactivado al principio): *Ajustes → Biblioteca → Colores del sistema*. Al cambiar de fondo,
  los programas GTK y las carpetas toman los colores de la imagen; en KDE, el color de énfasis. Al desactivarlo vuelve
  tu tema.
- **Se adapta a tu gráfica**: averigua qué gráficas tienes (integrada y dedicada) y qué formatos de vídeo decodifica
  cada una. Al importar o descargar un vídeo que tu gráfica no decodifica (p. ej. AV1), te ofrece convertirlo a uno que
  sí, con el más conveniente marcado. Lo ves en *Ajustes → Wallpapers → Vídeo → Tu equipo y los vídeos*.
- **Ahorra batería**: pausa el vídeo de fondo cuando una ventana lo tapa o la batería está baja.
- **No molesta a tus juegos**: con el **modo juego** (*Ajustes → Wallpapers → Escenas*, encendido), la escena se para del todo
  mientras tengas un juego o un emulador abierto, aunque vaya en ventana, y vuelve sola al cerrarlo. Reconoce los
  emuladores conocidos, los poco conocidos (los hechos con SDL o libretro), los juegos de Steam, Wine y Proton, GameMode
  y cualquier programa que use mucho la gráfica; puedes añadir o quitar programas. Además, las escenas le piden a la
  gráfica ir detrás de los demás programas, nunca usan más de un tercio de una gráfica integrada (si hace falta, van a
  menos fotogramas por segundo) y con una gráfica dedicada van a 60.
- **Cerrado no gasta memoria**: no deja nada funcionando en segundo plano.
- Detecta solo tu escritorio: en **KDE** usa las herramientas de Plasma, en **MATE, XFCE, LXQt y los
  gestores de X11** reproduce el vídeo con `mpv` detrás de tus ventanas y en **niri** pone las imágenes con Noctalia (o awww) y los vídeos con
  `mpvpaper`. Con Noctalia, los colores del sistema siguen al fondo.

Está hecho en Go, con la interfaz en Qt/QML. Instalación manual, uso desde la terminal y detalles
técnicos: [docs/DETALLES.md](docs/DETALLES.md).

## Licencia

© 2026 **Lost (LostXXI)**. WLSelector usa la licencia **PolyForm Noncommercial 1.0.0** ([`LICENSE`](LICENSE)):
puedes usarlo, modificarlo y compartirlo libremente **sin fines comerciales**. Venderlo o usarlo para ganar
dinero requiere permiso del autor.
