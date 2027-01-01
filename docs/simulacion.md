# Simulación local en CircuitCraft

## Prueba de dos minutos

1. Abre la hoja Marcha-paro. Pulsa **Iniciar** y acciona S1. Suéltalo y comprueba que el auxiliar KM1 mantiene la bobina y que M1 sigue girando. S0 interrumpe la alimentación.
2. Pulsa **Detener**. Selecciona el contactor y cambia su referencia. Al volver a iniciar, la bobina ya no lo gobierna. Restaura la referencia KM1.
3. Crea una hoja con **+**. Busca `15.1` y coloca el módulo de entradas. Añade `15.2` debajo. Une el primer borne del primero con el segundo del otro módulo. En **E/S virtual** activa I0.0 y pulsa **Paso de 50 ms**. Comprueba que Q0.1 vale 1. Vuelve a pulsar la entrada y avanza otro paso para verla desactivada.
4. Para probar una aplicación futura consulta el [contrato de E/S](virtual-io.md).

Las hojas se mantienen en memoria. Cerrar la aplicación descarta las ediciones. Cambiar de hoja reinicia el reloj, el estado dinámico y el historial de deshacer. El editor admite clic o arrastre desde la biblioteca, desplazamiento sobre la rejilla, giro y conexión entre bornes mediante clics o arrastre. Esc cancela la herramienta. Supr elimina la selección. Ctrl+Z y Ctrl+Y recorren cambios estructurales.

## Inventario

El [catálogo bilingüe](../frontend/src/editor/catalog.json) contiene 332 entradas. Cada fila especifica código estable, nombre español, nombre inglés y etiquetas iniciales de bornes. El código es la categoría multiplicada por 100 más el índice. Por ejemplo, el buscador acepta 10.12 para el piloto. Los números de los bornes son editables. Las conexiones se conservan por posición y por identificador de instancia.

Los códigos 12.26, 13.20, 13.21, 19.1–19.10 y 19.12–19.16 son herramientas. Las otras 314 entradas crean objetos en el documento. Se han mantenido los índices de variantes duplicadas. Los bloques con pines digitales usan nombres funcionales cuando la referencia no permite determinar el patillaje.

| Grupo | Entradas | Comportamiento y alcance |
| --- | ---: | --- |
| 1 · Alimentación | 21 | Fuentes de CA y CC, tierra, conversión ideal, diodo direccional y toma. |
| 2 · Fusibles | 10 | Continuidad por polo, apertura por fallo y disparo retenido tras un cortocircuito. |
| 3 · Protecciones | 15 | Disparo por cortocircuito o magnitud inyectada. Introduce carga, fuga o pico y el umbral en el inspector. El limitador señaliza el pico. |
| 4 · Contactores | 10 | La referencia de la bobina gobierna los polos. El enclavamiento usa Referencia y Segundo KM. |
| 5 · Motores | 14 | Presencia y orden de fases, estrella/triángulo, devanados, polaridad, pasos, freno y recorrido. El sentido se muestra con flechas. |
| 6 · Potencia | 17 | Cargas resistivas, arranque, inversión, variación de consigna y secuencias de pasos. Asocia control y potencia por referencia. |
| 7 · Auxiliares | 16 | Cuatro formas de contacto con retardo de conexión, desconexión, ambos o ninguno. Comparte la referencia con el relé. |
| 8 · Maniobra | 24 | Pulsación momentánea en el lienzo, seta mantenida, selectores, cruce, finales y contactos térmicos. |
| 9 · Detección | 16 | Estímulo manual o variable, detección NA/NC, PNP/NPN y umbrales. El estímulo sustituye al objeto físico. |
| 10 · Bobinas y avisos | 17 | Memoria, impulso, electroválvula, temporizadores en ms, horario semanal virtual desde el lunes, contaje, pilotos y cuatro avisos sonoros. Activa el audio en Preferencias. |
| 11 · Relés | 12 | Conmutación estática, inversión, orden y presencia de fases, sobretensión inyectada, SPST y SPDT. |
| 12 · Lógica | 27 | Puertas, memoria, temporización, contadores, prueba lógica, preselector, BCD y siete segmentos. Los buses binarios empiezan por el bit menos significativo. |
| 13 · Ladder | 21 | Barras, contactos y flancos, primer ciclo, bobinas, set/reset y bloques de función. Las referencias nombran las variables. |
| 14 · GRAFCET | 14 | Etapas, transiciones, acciones, divergencias, convergencias y enlaces. Las condiciones admiten * (Y), + (O), _ (negación), paréntesis, FP y FN. Una macro publica REF.start y usa Señal como condición de salida. |
| 15 · E/S | 17 | Canales digitales locales por banco, alias para intercambio y máscara I/Q para los 14 pines de Arduino. Sin conexiones a equipos. |
| 16 · Neumática | 10 | Avance y retorno, movimiento, posición y finales. A y B son mandos. S0 y S1 son finales. También se aceptan REF+ y REF- y se publican REF.0 y REF.1. |
| 17 · Panel 2D | 23 | Aparatos de cuadro, contactos, indicadores, botonera, bornas y envolventes de tres tamaños. |
| 18 · Panel 3D | 23 | Variantes del mismo modelo con representación en relieve mediante SVG. |
| 19 · Conexiones | 25 | Grosor, colores, unión, terminales, enlaces por referencia y haces de tres conductores. Las variantes B de cable trifásico invierten el orden. |

## Límites y pruebas

Cada ciclo utiliza 50 ms virtuales. Las redes se resuelven hasta estabilizarse o hasta un límite de iteraciones. El estado secuencial avanza una sola vez por ciclo. Un conflicto de potenciales o una oscilación sin resolver pausa el cálculo. Detener limpia la memoria dinámica y retira los fallos provocados y las pulsaciones hechas durante la simulación. La carga, la fuga y el límite escritos en el inspector se conservan.

Una protección se dibuja en verde solo si llega tensión a sus polos. Sin tensión sigue cerrada, pero no encendida. Tras un disparo, vuelve a cerrar al quitar el fallo provocado o bajar la carga del límite. Si disparó por un cortocircuito o por Señal, queda abierta hasta que pulses **Rearmar**, o **Sustituir fusible**, y vuelve a disparar si la causa sigue presente. Si un campo numérico queda vacío o no es entero, el tiempo virtual espera hasta que lo completes.

El modelo es discreto. No calcula impedancias, intensidades, temperatura, curvas de disparo, par, inercia ni caudal. Las variantes de aparatos que comparten el mismo principio pueden compartir ecuaciones e iconografía. Las máquinas neumáticas usan consignas, no un circuito de aire. La representación 3D es una proyección. GRAFCET trabaja sobre conexiones y señales locales, sin editor jerárquico. Los módulos de fabricantes son E/S virtuales, sin ejecución de firmware ni protocolos industriales.

La documentación de referencia describe diálogos y deduce funciones sin ensayos eléctricos. En concreto, 12.26, 13.20–21, 14.5–11 y 17/18.21–23 requieren interpretación, al igual que las variantes de manguera. La prueba del catálogo verifica inventario e inserción. Las pruebas funcionales son por familias y circuitos de referencia. No se ha validado una equivalencia exacta con el programa original.
