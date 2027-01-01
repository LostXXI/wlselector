# Informar de un fallo

Gracias por avisar. Con estos datos se puede reproducir el fallo casi siempre a la primera. Abre la issue con la
plantilla **«Algo no funciona»** y pega lo que saquen estas órdenes.

> **Antes de pegar nada:** los registros pueden llevar rutas de tu carpeta personal, nombres de archivos y, en el de
> Steam, tu nombre de cuenta. Las órdenes de abajo ya cambian tu carpeta personal por `~` y ocultan la cuenta de Steam,
> pero échales un vistazo antes de publicarlos. **Nunca pegues contraseñas ni códigos de Steam Guard.**

Las órdenes funcionan igual en bash, zsh y fish (van dentro de `bash -c`).

## 1. El informe básico (siempre)

Copia y pega esto en una terminal. Crea `~/wlselector-informe.txt` y lo muestra:

```sh
bash -c 'W=$(command -v wlselector || echo ~/.local/bin/wlselector); { echo "## Sistema"; grep -E "^PRETTY_NAME" /etc/os-release; uname -srm; echo "Escritorio: ${XDG_CURRENT_DESKTOP:-?} · Sesión: ${XDG_SESSION_TYPE:-?}"; echo; echo "## WLSelector"; "$W" --version; "$W" status; echo; "$W" monitors; echo; "$W" gpu; } 2>&1 | sed "s|$HOME|~|g"' > ~/wlselector-informe.txt; cat ~/wlselector-informe.txt
```

Dice tu distro, tu escritorio, la versión de WLSelector, cómo pone los fondos en tu escritorio, tus pantallas y tu
tarjeta gráfica.

**Si sale «wlselector: orden no encontrada»:** WLSelector no está integrado. Abre el AppImage y pulsa «Integrar este»,
o usa el AppImage directamente cambiando `wlselector` por `./WLSelector-X-x86_64.AppImage cli` (desde la carpeta
donde lo descargaste), por ejemplo:

```sh
./WLSelector-0.3.10-x86_64.AppImage cli status
```

## 2. Según lo que falle

### La ventana de WLSelector (no abre, se cierra sola, un botón no hace nada)

Ábrela desde la terminal y guarda lo que dice. Reproduce el fallo, cierra la ventana y pega el archivo:

```sh
bash -c '$(command -v wlselector-gui || echo ~/.local/bin/wlselector-gui) 2>&1 | sed "s|$HOME|~|g"' | tee ~/wlselector-ventana.log
```

(Sin integrar: `./WLSelector-X-x86_64.AppImage 2>&1 | tee ~/wlselector-ventana.log`.)

### El selector rápido (Win+Alt+W)

Queda preparado en segundo plano para abrirse al instante. Para ver sus mensajes, ciérralo y ábrelo desde la terminal
sin que se quede preparado:

```sh
pkill -f "wlselector-gui --hud"; bash -c 'WLSELECTOR_HUD_RESIDENT=0 $(command -v wlselector-gui || echo ~/.local/bin/wlselector-gui) --hud 2>&1 | sed "s|$HOME|~|g"' | tee ~/wlselector-selector.log
```

(Cuando termines, el atajo lo vuelve a preparar solo.)

### Un fondo que no se pone, se ve mal o no se mueve

Busca el número del fondo (la primera columna) y ponlo desde la terminal: así se ve el error exacto.

```sh
wlselector list --search "parte del nombre"
wlselector apply NUMERO 2>&1 | sed "s|$HOME|~|g"
```

Si es **un vídeo**, añade también lo que dice de su formato:

```sh
wlselector probe "/ruta/del/video.mp4"
```

### Una escena de Wallpaper Engine

Dibuja un fotograma de la escena en una imagen y adjúntala a la issue junto con una captura de cómo debería verse:

```sh
wlselector scene frame NUMERO --out ~/escena.png
wlselector scene settings
```

(`NUMERO` puede ser el de la biblioteca o el del Workshop, el que sale en su enlace de Steam.)

Si la escena **no se ve en el escritorio** (se queda en negro, quieta o sale otra cosa), pega también su registro
(desde la 0.3.11). Ponla, espera medio minuto y:

```sh
sed "s|$HOME|~|g" ~/.cache/wlselector/escena-*.log
```

Y si usas un escritorio con iconos encima del fondo (pcmanfm-qt, Nemo, Caja…), di si los **vídeos** sí se ven detrás
de ellos: así se sabe si el problema es de la escena o de cómo se pone el fondo.

### Steam, el Workshop o Wallpaper Engine

Esto oculta tu cuenta:

```sh
wlselector steam status 2>&1 | sed -e "s|$HOME|~|g" -e "s/«[^»]*»/«(cuenta)»/g"
```

### Las actualizaciones

El registro de la última actualización:

```sh
sed "s|$HOME|~|g" ~/.cache/wlselector/actualizacion.log
```

### Los iconos del escritorio en Wayfire, sway, Mango o labwc (pcmanfm-qt)

```sh
sed "s|$HOME|~|g" ~/.cache/wlselector/pcmanfm.log | tail -50
```

## 3. Capturas y vídeos

Si el fallo se ve, una captura o un vídeo corto ayuda mucho: arrástralo al cuadro de la issue. Si sale en tu escritorio
real, tapa lo que no quieras enseñar.
