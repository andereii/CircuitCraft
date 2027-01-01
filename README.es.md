# CircuitCraft

[English](./README.md) · **Español**

CircuitCraft es un editor de escritorio para aprender automatismos eléctricos en Windows y Linux. Es una alternativa didáctica a CADe_SIMU desarrollada con Go, Wails 3, Svelte 5, TypeScript y SVG.

**Simulación local.** Inicia el ejemplo, pulsa S1 y suéltalo. KM1 mantiene el circuito hasta que pulses S0. La biblioteca bilingüe contiene 332 entradas en 19 grupos, incluidas 18 herramientas de cableado. Las hojas son temporales. El modelo discreto admite E/S virtuales, sin calcular corrientes físicas ni conectar equipos.

[Guía de simulación](docs/simulacion.md) · [E/S virtual v1](docs/virtual-io.md) · [Catálogo](frontend/src/editor/catalog.json)

## Idioma y apariencia

Cambia entre español e inglés en **Editar → Preferencias → Idioma** (**Edit → Preferences → Language**). La aplicación recuerda tu elección en el dispositivo. Puedes elegir el tema claro, oscuro o del sistema. En Windows también puedes usar el color de acento del sistema. Linux y la vista previa en el navegador usan el azul de CircuitCraft.

## Compilar y ejecutar

Usa la versión de Go indicada en [go.mod](./go.mod) y Node.js 26. Ejecuta los comandos desde la raíz del repositorio. Compila primero la interfaz para que Go pueda incorporar sus archivos.

### Windows x64 · PowerShell

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run build
go build -tags production -ldflags="-H windowsgui" -o bin/CircuitCraft.exe .
.\bin\CircuitCraft.exe
```

### Linux x64 · Ubuntu 24.04

```bash
sudo apt-get update
sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libx11-dev
npm --prefix frontend ci
npm --prefix frontend run build
go build -tags production -o bin/CircuitCraft .
./bin/CircuitCraft
```

## Desarrollo y pruebas

Tras instalar las dependencias, ejecuta `npm --prefix frontend run dev` para probar la interfaz en el navegador. En PowerShell usa `npm.cmd`.

Ejecuta las comprobaciones de Go después de compilar la interfaz. Playwright inicia su propio servidor en el puerto 5187.

```sh
go test ./...
go vet ./...
node --test .github/changelog.test.mjs
```

**Windows**

```powershell
Push-Location frontend
$env:PLAYWRIGHT_BROWSERS_PATH="$PWD/.cache/browsers"
.\node_modules\.bin\playwright.cmd install chromium --only-shell
.\node_modules\.bin\playwright.cmd test
Pop-Location
```

**Linux**

```bash
(
  cd frontend
  ./node_modules/.bin/playwright install --with-deps chromium --only-shell
  ./node_modules/.bin/playwright test
)
```

## Contribuciones y CI

Cada push y cada pull request deben añadir una viñeta descriptiva nueva de al menos tres palabras bajo `## Sin publicar` en [CHANGELOG.md](./CHANGELOG.md). También se aplica a documentación, pruebas y mantenimiento. Cambiar la puntuación o reordenar entradas existentes no cuenta.

El CI compara el conjunto de cambios de cada push con el estado anterior de la rama. Para ramas nuevas usa el ancestro común con `main` y para pull requests el ancestro común con la rama de destino. Antes de crear el commit, comprueba tu copia de trabajo con este comando en PowerShell o Bash.

```sh
node .github/changelog.mjs $(git rev-parse HEAD)
```

[GitHub Actions](https://github.com/andereii/CircuitCraft/actions/workflows/ci.yml) valida el historial antes de iniciar las dos compilaciones. Cada plataforma ejecuta las pruebas de interfaz y las comprobaciones de Go y publica su binario como artefacto de la ejecución.

## Próximos pasos

- Plantillas, archivos recientes y recuperación de proyectos.
- Selección múltiple y enrutamiento automático de cables.
- Fichas de símbolos, terminales y contactos disponibles.
- Historial de eventos y adaptadores de transporte para plantas virtuales.
- Diagnósticos vinculados a componentes y recorridos eléctricos.
- Vista previa de impresión, escala, cajetín y exportación.
- Unidades, accesibilidad, atajos de teclado y ejemplos guiados.

[GNU General Public License v3.0](./LICENSE)
