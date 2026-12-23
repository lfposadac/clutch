# 0002. Reglas del bracket

**Estado:** aceptada

## Decisión

- **Sembrado estándar:** en un cuadro de 2^k, la semilla 1 enfrenta a la 2^k, y las dos mejores quedan en mitades opuestas: solo se cruzan en la final (propiedad probada con todas las cantidades entre 2 y 256).
- **Byes para las mejores semillas** cuando el número de participantes no es potencia de dos. El motor marca la partida como `bye` y, si ya sabe quién avanza, lo pone en la siguiente. Un cupo que espera al perdedor de un bye queda vacío para siempre, y así se propaga por el cuadro de perdedores.
- **Eliminación doble con una sola gran final**, sin reinicio si la gana quien viene del cuadro de perdedores. Es lo común en torneos amateur con poco tiempo; el reinicio queda como opción futura del formato.
- **Liga (todos contra todos):** método del círculo; 3 puntos por victoria y 1 por empate; desempate por diferencia, marcador a favor, enfrentamiento directo (solo entre dos) y semilla.
- **Límites:** 256 participantes en eliminación y 32 en liga (496 partidas).

## Consecuencias

- La API de Go no necesita conocer los formatos: sigue `winner_to` y `loser_to` y completa sola los byes.
- Cambiar una regla obliga a que las pruebas de propiedades sigan en verde con torneos simulados al azar.
