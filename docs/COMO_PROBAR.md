# Cómo probar Empire Dominion

Necesitas una computadora con [Docker Desktop](https://www.docker.com/products/docker-desktop/) instalado y abierto.
No hace falta instalar Go ni Node. Todo queda en tu computadora: nada se publica en internet.

## La primera vez

1. Descarga la rama de trabajo:
   <https://github.com/jonilokoxon-beep/librehold/archive/refs/heads/empire-dominion-dev.zip>
2. Descomprime el ZIP.
3. Abre una terminal (en Windows, PowerShell) dentro de la carpeta descomprimida, la que tiene el archivo
   `docker-compose.play.yml`.
4. Ejecuta:

   ```sh
   docker compose -f docker-compose.play.yml up -d --build
   ```

   La primera vez descarga y compila; puede tardar varios minutos.
5. Abre <http://localhost:8080> en el navegador.

## Entrar y jugar

- Administrador: usuario `admin`, contraseña `adminadmin`. Desde el panel de administración puedes crear un mundo.
- Jugador: regístrate con otra cuenta y entra al mundo. Para probar alianzas y chat, usa una segunda cuenta en una
  ventana privada del navegador.
- El juego está en inglés o polaco; todavía no hay español.

## Dónde ver cada avance (dentro de un mundo)

| Avance | Dónde |
|---|---|
| Comandantes, habilidades y equipamiento | Commanders (tecla `c`) |
| Alianzas, chat y ayuda | Alliance (tecla `a`) |
| Tienda de prueba, paquete inicial, VIP | Store (tecla `t`) |
| Primeros pasos, eventos, pase de temporada | Quests |
| Aliados marcados en el mapa | Map |

En el teléfono o en ventanas estrechas, parte de estas pantallas está en **More**.

## Detener, actualizar, borrar

- Detener: `docker compose -f docker-compose.play.yml down`
- Actualizar: descarga el ZIP nuevo y repite el paso 4. Los datos se conservan.
- Borrar los datos del juego: `docker compose -f docker-compose.play.yml down -v`

La tienda usa coronas de prueba: no existe ningún pago. Este arranque es solo para probar; no sirve para un servidor
público (para eso, `deploy/README.md`).
