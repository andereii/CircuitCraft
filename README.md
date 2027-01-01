# CircuitCraft

Alternativa didáctica a CADe_SIMU para Windows y Linux. Prototipo de escritorio en Go, Wails 3, Svelte 5, TypeScript y SVG. Los estados eléctricos son ilustrativos y las hojas son temporales.

El idioma se cambia en **Editar → Preferencias → Idioma** o **Edit → Preferences → Language**. La selección se guarda en el dispositivo.

## Desarrollo

Desde la raíz del repositorio en PowerShell, con Go y Node instalados:

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run dev
```

El navegador usa azul si no dispone de la integración nativa. En Windows el ejecutable consulta la paleta del usuario en modo de solo lectura. El ajuste se encuentra en Editar → Preferencias.

## Compilar para Windows

```powershell
npm.cmd --prefix frontend run build
go build -buildvcs=false -tags production -ldflags="-H windowsgui" -o bin/CircuitCraft.exe .
```

## Pruebas de interfaz

```powershell
Set-Location frontend
$env:PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
npx.cmd playwright install chromium --only-shell
npx.cmd playwright test
```

## Linux (Ubuntu 24.04 x64)

Usa Go según `go.mod` y Node.js 26. Wails requiere GTK4 y WebKitGTK 6.0. El acento de Windows es opcional y en Linux se usa el azul de CircuitCraft.

```bash
sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev
npm --prefix frontend ci
npm --prefix frontend run build
go build -tags production -o bin/CircuitCraft .
./bin/CircuitCraft
```

## Contribuciones y CI

Cada push y cada pull request deben añadir una viñeta descriptiva de al menos tres palabras bajo `## Sin publicar` en [CHANGELOG.md](CHANGELOG.md). Describe el efecto del cambio. También se aplica a documentación, pruebas y mantenimiento. Reordenar entradas o cambiar su puntuación no cuenta.

En pushes se compara el resultado con el estado anterior de la rama. En ramas nuevas se usa el ancestro común con main y en pull requests el ancestro común con la rama de destino. Se valida el conjunto de cambios, no cada commit individual.

Para comprobar una edición local antes de confirmarla, ejecuta desde la raíz:

```powershell
node --test .github/changelog.test.mjs
node .github/changelog.mjs (git rev-parse HEAD)
```

GitHub Actions espera a que pase el control del historial antes de iniciar la matriz de compilación. Cada sistema ejecuta las pruebas de interfaz y los controles de Go y publica su binario como artefacto de la ejecución.

## Vistas previstas

- Inicio y proyectos. Añadir recientes, recuperación y plantillas a la hoja temporal.
- Editor. Completar selección múltiple, cableado, propiedades por tipo y navegación entre hojas.
- Biblioteca. Incorporar fichas de símbolos, terminales y contactos disponibles.
- Simulación. Conectar los controles al motor y añadir avance por eventos e historial.
- Diagnóstico. Vincular cada aviso al componente y su recorrido eléctrico.
- Salida. Incorporar vista previa de impresión, escala, cajetín y exportación.
- Preferencias y ayuda. Ampliar apariencia y atajos con unidades, accesibilidad y ejemplos guiados.
