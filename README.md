# Backend Sistema de Estacionamiento

Este proyecto forma parte de la cátedra **Comunicación de Datos 2025** de la carrera **Ingeniería en Sistemas de Información** en la **UTN Facultad Regional San Francisco**. Nuestro grupo está desarrollando una solución para la detección de ocupación en el parque de estacionamiento de la facultad mediante sensores de distancia conectados a microcontroladores ESP32.

---

## 📆 Descripción general

Este backend tiene como objetivo:

* Recibir datos desde dispositivos físicos (ESP32) conectados por red.
* Detectar si un lugar de estacionamiento está **ocupado**, **libre** o **offline**.
* Almacenar esta información en una base de datos.
* Exponer el estado en tiempo real en una página web mediante el uso de WebSockets.

La comunicación entre dispositivos y el backend se realiza a través de un protocolo binario personalizado sobre **UDP**, mientras que el backend se comunica con el frontend usando un servidor **WebSocket**.

---

## 🌐 ¿Qué es un servidor UDP?

**UDP (User Datagram Protocol)** es un protocolo de red liviano y sin conexión. Es ideal para microcontroladores porque:

* Tiene menor latencia que TCP.
* No requiere mantener el estado de la conexión.
* Reduce el consumo de recursos.

En este proyecto, el servidor UDP:

* Escucha mensajes desde los dispositivos.
* Valida, interpreta y responde paquetes binarios.
* Lleva el seguimiento de cada dispositivo conectado.

---

## 🚫 ¿Y el servidor WebSocket?

El servidor WebSocket permite la comunicación **en tiempo real** entre el backend y la aplicación web del frontend. Cada vez que un dispositivo reporta un cambio de estado (por ejemplo, un lugar pasa de libre a ocupado), este cambio se envía automáticamente al frontend a través del canal WebSocket.

Esto evita la necesidad de hacer polling constante y permite una visualización reactiva del estado del estacionamiento.

---

## 🛠️ Protocolo binario

Cada mensaje es un paquete con estructura binaria:

```
[HEADER (4 bytes)]
{packet_id (1 byte)}{protocol_version (1 byte)}{payload_size (2 bytes)}
[Payload]
{payload (N bytes)}
```

### Lista de packets

#### Etapa: Handshake

* `0x01` - `ServerboundHandshake`: timestamp del dispositivo.
* `0x02` - `ClientboundHandshake`: timestamp de respuesta del servidor.

#### Etapa: Authentication
* `0x03` - `ServerboundAuthenticateRequest`: UID y token de autenticación.
* `0x04` - `ClientboundAuthenticationResponse`: resultado del login.

#### Etapa: READY

* `0x05` - `ServerboundSlotStatusUpdate`: el dispositivo informa su estado (libre/ocupado).
* `0x06` - `ServerboundHeartbeat`: el dispositivo envia constantemente este packet para informar al servidor que se encuentra ONLINE
* `0x06` - `ServerboundErrorReport`: el dispositivo informa al servidor en caso de error.
* `0x06` - `ClientboundHearbeatAck`: el servidor responde al Heartbeat del cliente para informar que se encuentra ONLINE.

---

## 📂 Base de datos

Se utiliza PostgreSQL para almacenar:

* Información de los dispositivos (ubicación, uid, secrets, etc.).
* Historial de estados (libre, ocupado, offline, unknown).

### Estructura de tablas

```sql
CREATE TABLE devices (
    uid TEXT PRIMARY KEY,
    secret TEXT NOT NULL,
    col INT NOT NULL,
    row INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    last_seen_at TIMESTAMPTZ NOT NULL,
    UNIQUE (col, row)
);

CREATE TABLE devices_status_history (
    id SERIAL PRIMARY KEY,
    device_uid TEXT REFERENCES devices(uid),
    status SMALLINT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### Estados posibles

* `0` - LIBRE
* `1` - OCUPADO
* `2` - OFFLINE
* `3` - UNKNOWN (durante handshake/autenticación)

---

## 📅 Estructura del proyecto

```
/cmd/server/           → punto de entrada del servidor UDP
/internal/
  network/                 → servidor UDP, lector/escritor de paquetes
  ws/                  → servidor WebSocket y broadcaster
  device/              → DeviceManager, lógica de conexión y estado
  db/                  → repositorios de acceso a la base de datos
  protocol/            → definición de packets y serialización binaria
/migrations/           → archivos SQL para la base de datos
```

---

## 🚀 Ejecutar el servidor

```bash
go run ./cmd/server
```

Requiere variables de entorno:

* `DB_DSN`: cadena de conexión PostgreSQL
* `UDP_PORT`: puerto de escucha UDP
* `WS_PORT`: puerto para el servidor WebSocket

---

## 🛠️ Tecnologías utilizadas

* `Go >= 1.21`
* `PostgreSQL`
* `bcrypt` para autenticación de dispositivos
* `github.com/jackc/pgx/v5` para acceso a PostgreSQL
* `golang-migrate/migrate` para migraciones
* `gorilla/websocket` para comunicación en tiempo real con el frontend
---

## 📚 Futuras mejoras

* [ ] Interfaz web de administración
* [ ] Dashboard con gráficas y KPIs
* [ ] Monitoreo y métricas en tiempo real

---

## © Créditos

Proyecto desarrollado por estudiantes de la UTN Facultad Regional San Francisco para la materia Comunicación de Datos.
