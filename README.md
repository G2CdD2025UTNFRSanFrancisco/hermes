# Hermes - Backend para detección de ocupación en Sistema de Estacionamiento Inteligente

Este proyecto forma parte de la cátedra **Comunicación de Datos 2025** de la carrera **Ingeniería en Sistemas de Información** en la **UTN Facultad Regional San Francisco**. Nuestro grupo está desarrollando una solución para la detección de ocupación en el parque de estacionamiento de la facultad mediante sensores de distancia conectados a microcontroladores ESP32.

---

## 📆 Descripción general

Este backend tiene como objetivo:

* Recibir datos desde dispositivos físicos (ESP32) conectados por red WiFi.
* Detectar si un lugar de estacionamiento está **ocupado**, **libre** o **offline**.
* Comunicar los cambios con el sistema de gestion de estacionamiento **Atenea**, que se encarga de mostrar el estado en tiempo real a los usuarios.

La comunicación entre dispositivos y el backend se realiza a través de un protocolo binario personalizado sobre **UDP**, mientras que Hermes se comunica con Atenea usando **RabbitMQ** como broker.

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

* `0` - `ServerboundHandshake`: timestamp del dispositivo.
* `129` - `ClientboundHandshake`: timestamp de respuesta del servidor.

#### Etapa: Authentication
* `1` - `ServerboundAuthenticateRequest`: UID y token de autenticación.
* `130` - `ClientboundAuthenticationResponse`: resultado del login.

#### Etapa: READY

* `2` - `ServerboundHeartbeat`: el dispositivo envia constantemente este packet para informar al servidor que se encuentra ONLINE
* `3` - `ServerboundSlotStatusUpdate`: el dispositivo informa su estado (libre/ocupado).
* `4` - `ServerboundErrorReport`: el dispositivo informa al servidor en caso de error.
* `131` - `ClientboundHearbeatAck`: el servidor responde al Heartbeat del cliente para informar que se encuentra ONLINE.

---

## 🛠️ Tecnologías utilizadas

* `Go >= 1.21`
* `PostgreSQL`
* `bcrypt` para autenticación de dispositivos
* `github.com/jackc/pgx/v5` para acceso a PostgreSQL
* `golang-migrate/migrate` para migraciones
* `github.com/streadway/amqp` para comunicación con RabbitMQ
---

## © Créditos

Proyecto desarrollado por estudiantes de la UTN Facultad Regional San Francisco para la materia Comunicación de Datos.
