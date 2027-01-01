# Historial de CircuitCraft

## Sin publicar

- Close breakers, fuses and thermal relays again as soon as an injected fault or overload is removed, without restarting the simulation.
- Keep a protection open after a short circuit until it is rearmed from the canvas or the inspector, and trip it again if the cause remains.
- Clear injected faults and held buttons when the simulation stops, the sheet changes or an edit is undone.
- Stop trackpad and wheel gestures from dragging the whole window, and make canvas zoom proportional to the gesture.
- Hold the simulation while a numeric field is incomplete instead of aborting it, and release buttons pressed with the keyboard on key up.
- Show a protection as energized only while voltage reaches its poles, and describe its untripped state as closed.
- Add Go and Playwright regression tests for protections, undo, numeric input, keyboard operation and scrolling.
- Redraw the component symbols so every terminal lines up with its pole, coil or contact, and both ends of each pole face each other.
- Give breakers, RCDs, thermal relays, surge limiters, limit switches, sensors, timers and sounders their own symbols instead of shared drawings.
- Draw normally closed sensors as closed at rest during simulation, and place wire junctions exactly where the canvas is clicked.
- Add Playwright tests for terminal alignment, lead contact and junction placement across the whole catalog.

- Se incorporan 332 entradas en 19 grupos, con colocación, propiedades, cableado por bornes, giro y deshacer.
- El esquema de marcha-paro funciona con un motor discreto en Go y WebAssembly. Incluye lógica, Ladder, GRAFCET, accionamientos y E/S virtual por banco.
- Se define el contrato local de intercambio de señales v1 y se añaden pruebas de catálogo, simulación y circuitos completos.

- El README principal está en inglés y enlaza con la versión en español, con instrucciones equivalentes para ambos sistemas.

- Las etiquetas largas de la biblioteca se ajustan al ancho disponible en los dos idiomas.

- Preferencias permite cambiar entre español e inglés sin reiniciar y conserva el idioma elegido.

- Se incorpora el prototipo del editor con biblioteca de símbolos, esquema SVG de marcha-paro e inspector de propiedades.
- Se añaden temas claro, oscuro y del sistema, con acento opcional de Windows.
- Se preparan compilaciones de escritorio para Windows y Linux y pruebas de interfaz con Playwright.
- GitHub Actions exige documentar los cambios antes de compilar.
