# NGINX como API Gateway para Microservicios
## Tutorial completo desde cero

---

> **Nivel:** Principiante → Producción  
> **Tiempo estimado:** 45–60 minutos  
> **Objetivo:** Entender NGINX a fondo y configurarlo como puerta de enlace para dos microservicios reales

---

## Tabla de contenido

- [NGINX como API Gateway para Microservicios](#nginx-como-api-gateway-para-microservicios)
  - [Tutorial completo desde cero](#tutorial-completo-desde-cero)
  - [Tabla de contenido](#tabla-de-contenido)
  - [1. ¿Qué es NGINX?](#1-qué-es-nginx)
    - [¿Por qué es tan rápido?](#por-qué-es-tan-rápido)
    - [¿Qué puede hacer NGINX?](#qué-puede-hacer-nginx)
  - [2. Conceptos clave](#2-conceptos-clave)
    - [2.1 Reverse Proxy (Proxy Inverso)](#21-reverse-proxy-proxy-inverso)
    - [2.2 Load Balancer (Balanceador de carga)](#22-load-balancer-balanceador-de-carga)
    - [2.3 API Gateway (Puerta de enlace)](#23-api-gateway-puerta-de-enlace)
    - [2.4 TLS Termination](#24-tls-termination)
  - [3. Arquitectura de ejemplo con nginx como puerta de enlace](#3-arquitectura-de-ejemplo-con-nginx-como-puerta-de-enlace)
  - [6. El archivo nginx.conf explicado línea por línea](#6-el-archivo-nginxconf-explicado-línea-por-línea)
  - [7. Configuración completa como API Gateway](#7-configuración-completa-como-api-gateway)
  - [9. Flujo completo de una petición](#9-flujo-completo-de-una-petición)

---

## 1. ¿Qué es NGINX?

NGINX (pronunciado "engine-x") es un servidor web de alto rendimiento creado en 2004 por Igor Sysoev. Fue diseñado para resolver el **"C10K problem"**: la incapacidad de Apache para manejar más de 10.000 conexiones simultáneas.

### ¿Por qué es tan rápido?

La diferencia fundamental está en el modelo de procesamiento:

```
APACHE (modelo tradicional)
─────────────────────────────────────────────────
  Petición 1 ──→ Thread 1 (bloqueado hasta respuesta)
  Petición 2 ──→ Thread 2 (bloqueado hasta respuesta)
  Petición 3 ──→ Thread 3 (bloqueado hasta respuesta)
  ...
  Petición N ──→ Thread N (memoria ×N, límite ~1000)

NGINX (modelo event-driven asíncrono)
─────────────────────────────────────────────────
  Petición 1 ──→ ╮
  Petición 2 ──→ ║  Worker 1  ──→ Event Loop
  Petición 3 ──→ ╯  (un solo proceso maneja miles)
  ...
  Petición N ──→ Worker 2  ──→ Event Loop
```

**Un solo worker de NGINX puede manejar 10.000+ conexiones simultáneas** sin crear un thread por cada una. Esto lo hace ideal como capa de entrada para microservicios.

### ¿Qué puede hacer NGINX?

| Función | Descripción |
|---------|-------------|
| **Servidor web** | Sirve archivos estáticos (HTML, CSS, imágenes) |
| **Reverse Proxy** | Reenvía peticiones a servidores backend |
| **Load Balancer** | Distribuye tráfico entre múltiples instancias |
| **API Gateway** | Punto de entrada único para microservicios |
| **TLS Termination** | Gestiona el cifrado HTTPS centralizadamente |
| **Rate Limiting** | Controla cuántas peticiones acepta por cliente |
| **Caché** | Almacena respuestas para no consultar el backend |
| **Compresión** | Comprime respuestas en gzip/brotli |

---

## 2. Conceptos clave

### 2.1 Reverse Proxy (Proxy Inverso)

Un **proxy directo** es un intermediario que el cliente usa para acceder a Internet (como un proxy corporativo). Un **proxy inverso** es un intermediario que vive del lado del servidor.

```
PROXY DIRECTO
──────────────────────────────────────────────────────
  Cliente ──→ [Proxy] ──→ Internet
  (el cliente lo configura manualmente)

PROXY INVERSO (NGINX)
──────────────────────────────────────────────────────
  Cliente ──→ [NGINX] ──→ Servicio A
                     ╰──→ Servicio B
                     ╰──→ Servicio C
  (el cliente no sabe que existe — es transparente)
```

**¿Por qué usarlo?**

- El cliente nunca habla directamente con tus servicios internos
- Tus puertos internos (:3001, :3002, etc.) nunca quedan expuestos
- Puedes cambiar la arquitectura interna sin que el cliente lo note
- Un único punto donde aplicar seguridad, logs y control de tráfico

**Ejemplo concreto:**

```
SIN proxy inverso:
  Cliente sabe que Users API está en 10.0.0.1:3001
  Cliente sabe que Orders API está en 10.0.0.2:3002
  Cualquier cambio interno rompe los clientes

CON proxy inverso (NGINX):
  Cliente solo conoce: api.miapp.com
  NGINX decide internamente a dónde va cada petición
  Puedes mover servicios, escalarlos o reemplazarlos sin tocar clientes
```

---

### 2.2 Load Balancer (Balanceador de carga)

El load balancing distribuye el tráfico entrante entre múltiples instancias del mismo servicio. Sirve para dos cosas: **escalar** (más capacidad) y **alta disponibilidad** (si una instancia falla, las otras siguen funcionando).

```
SIN load balancing (punto único de fallo)
──────────────────────────────────────────────────────
                         ┌──────────────────┐
  Clientes ──────────────│ Users API :3001  │
                         └──────────────────┘
                           ↑ Si cae, todo cae

CON load balancing (NGINX distribuye)
──────────────────────────────────────────────────────
                         ┌──────────────────┐
               ╭─────────│ Users API :3001  │ (instancia 1)
  Clientes ────│─ NGINX  ├──────────────────┤
               ╰─────────│ Users API :3002  │ (instancia 2)
                         ├──────────────────┤
                         │ Users API :3003  │ (backup)
                         └──────────────────┘
                           Si una cae, NGINX redirige
```

**Algoritmos de distribución disponibles en NGINX:**

| Algoritmo | Directiva | Cuándo usarlo |
|-----------|-----------|---------------|
| **Round Robin** | (default, sin directiva) | Todos los servidores son iguales en capacidad |
| **Least Connections** | `least_conn` | Requests de duración variable (uploads, queries lentas) |
| **IP Hash** | `ip_hash` | Necesitas que el mismo cliente vaya siempre al mismo servidor (sesiones sin store compartido) |
| **Random** | `random` | Alta concurrencia, alternativa moderna al round-robin |
| **Weighted** | `weight=N` | Servidores con diferente capacidad de hardware |

```
ROUND ROBIN — distribución secuencial
  req 1 → servidor A
  req 2 → servidor B
  req 3 → servidor C
  req 4 → servidor A  (vuelve al inicio)

LEAST CONNECTIONS — el menos ocupado primero
  servidor A: 50 conexiones activas
  servidor B: 12 conexiones activas  ← NGINX elige este
  servidor C: 38 conexiones activas

WEIGHTED — proporcional al peso
  servidor A weight=3: recibe 60% del tráfico
  servidor B weight=2: recibe 40% del tráfico
```

---

### 2.3 API Gateway (Puerta de enlace)

Un API Gateway es un patrón arquitectural donde **un único punto de entrada** gestiona todas las peticiones a tus microservicios. NGINX puede cumplir este rol.

```
ARQUITECTURA SIN API GATEWAY
──────────────────────────────────────────────────────
  App Web    ──→ Users API    (necesita saber su URL)
  App Web    ──→ Orders API   (necesita saber su URL)
  App Móvil  ──→ Users API    (duplica la lógica)
  App Móvil  ──→ Orders API   (duplica la lógica)
  Partner    ──→ Users API    (¿auth? ¿rate limit? en cada servicio)

  Resultado: N clientes × M servicios = caos

ARQUITECTURA CON API GATEWAY (NGINX)
──────────────────────────────────────────────────────
                              ┌─────────────────────┐
                         ╭───│   Users API :3001   │
  App Web    ─────╮      │   └─────────────────────┘
  App Móvil  ──── NGINX ─┤   ┌─────────────────────┐
  Partner    ─────╯      ╰───│   Orders API :3002  │
                             └─────────────────────┘
  
  NGINX aplica una vez para todos:
  ✓ Autenticación / rate limiting
  ✓ TLS termination
  ✓ Logging centralizado
  ✓ Routing por URL
  ✓ CORS headers
```

**Lo que el API Gateway centraliza:**

- **Routing:** `/api/users/*` → servicio de usuarios, `/api/orders/*` → servicio de órdenes
- **Autenticación:** verificar tokens JWT antes de que lleguen a los servicios
- **Rate limiting:** controlar cuántas peticiones acepta cada cliente
- **Logging:** un solo lugar donde registrar todo el tráfico
- **TLS:** un solo certificado SSL para todos los servicios

---

### 2.4 TLS Termination

HTTPS cifra el tráfico entre cliente y servidor usando TLS (Transport Layer Security). La **TLS termination** significa que NGINX es quien descifra el tráfico, y a partir de ahí la comunicación interna puede ser HTTP plano.

```
TLS TERMINATION EN NGINX
──────────────────────────────────────────────────────

  Cliente          NGINX             Microservicio
     │                │                    │
     │── HTTPS ───────│                    │
     │  (cifrado      │── HTTP (plano) ────│
     │   TLS 1.3)     │  (red privada)     │
     │                │                    │

  Ventajas:
  ✓ Un solo certificado SSL (en NGINX, no en cada servicio)
  ✓ Los microservicios son más simples (no manejan TLS)
  ✓ Mejor rendimiento (TLS es costoso en CPU)
  ✓ Rotación de certificados centralizada
```

---

## 3. Arquitectura de ejemplo con nginx como puerta de enlace


```
┌──────────────────────────────────────────────────────────────────┐
│                          INTERNET                                │
└────────────────────────────┬─────────────────────────────────────┘
                             │ HTTPS :443 / HTTP :80
                             ▼
┌──────────────────────────────────────────────────────────────────┐
│                    NGINX (API Gateway)                           │
│                                                                  │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │  Rate Limiting · TLS Termination · Logging · CORS       │    │
│  └──────────────────────────┬──────────────────────────────┘    │
│                             │                                    │
│          ┌──────────────────┴───────────────────┐               │
│          │  Location Routing                    │               │
│          │  /api/users/*  → upstream users_svc  │               │
│          │  /api/orders/* → upstream orders_svc │               │
│          └──────────────────┬───────────────────┘               │
└─────────────────────────────┼────────────────────────────────────┘
                              │ HTTP (red interna)
              ┌───────────────┴────────────────┐
              │                                │
              ▼                                ▼
┌─────────────────────────┐    ┌─────────────────────────┐
│   MICROSERVICIO 1       │    │   MICROSERVICIO 2       │
│   Users API             │    │   Orders API            │
│                         │    │                         │
│   Instancia A :3001     │    │   Instancia A :4001     │
│   Instancia B :3002     │    │   Instancia B :4002     │
│   (load balancing)      │    │   (load balancing)      │
└─────────────────────────┘    └─────────────────────────┘
```

**Flujo de una petición real:**

```
1. Cliente: GET https://api.miapp.com/api/users/123

2. NGINX recibe la petición en :443
   → Descifra TLS
   → Verifica rate limit (¿esta IP ha excedido el límite?)
   → Hace match: /api/users/ → upstream users_svc

3. NGINX reenvía a Users API (elige instancia con least_conn)
   → Añade headers: X-Real-IP, X-Forwarded-For, X-Request-ID
   → GET http://10.0.0.1:3001/users/123

4. Users API responde: 200 OK { "id": 123, "name": "Ana" }

5. NGINX recibe la respuesta
   → Añade headers CORS
   → Escribe en access.log
   → Reenvía al cliente

Tiempo total del gateway: ~1ms overhead
```


## 6. El archivo nginx.conf explicado línea por línea

Este es el archivo de configuración global. Vamos a ver cada bloque y directiva:

```nginx
# ═══════════════════════════════════════════════════════════════
# CONTEXTO GLOBAL
# Directivas que aplican al proceso NGINX completo
# ═══════════════════════════════════════════════════════════════

# Usuario del sistema con el que corren los worker processes.
# Por seguridad, nunca uses root. 'nginx' o 'www-data' son los estándar.
user nginx;

# Número de worker processes.
# 'auto' = un worker por CPU core disponible. Recomendado en producción.
# Ejemplo: servidor con 4 cores → 4 workers.
# Cada worker puede manejar miles de conexiones simultáneas.
worker_processes auto;

# Aumenta el límite de file descriptors por worker.
# Cada conexión usa un file descriptor. En producción necesitas esto alto.
# Debe ser mayor o igual a worker_connections.
worker_rlimit_nofile 65535;

# Archivo donde NGINX escribe el PID del proceso master.
# Usado por systemctl y scripts de init para gestionar el proceso.
pid /var/run/nginx.pid;

# Nivel de log para errores del servidor (no de las peticiones HTTP).
# Niveles: debug | info | notice | warn | error | crit | alert | emerg
# En producción: 'warn' es el balance correcto (no demasiado verboso)
error_log /var/log/nginx/error.log warn;


# ═══════════════════════════════════════════════════════════════
# BLOQUE EVENTS
# Controla cómo NGINX maneja las conexiones a bajo nivel
# ═══════════════════════════════════════════════════════════════
events {
    # Máximo de conexiones simultáneas por worker.
    # Total máximo del servidor = worker_processes × worker_connections
    # Ejemplo: 4 workers × 4096 = 16.384 conexiones simultáneas
    worker_connections 4096;

    # Mecanismo de notificación de eventos del kernel.
    # epoll: Linux (el más eficiente, úsalo siempre en Linux)
    # kqueue: macOS / FreeBSD
    # select: universal pero lento (no usar en producción)
    use epoll;

    # Permite que un worker acepte múltiples conexiones a la vez
    # en lugar de una sola por ciclo del event loop.
    # Mejora el throughput en servidores con mucho tráfico.
    multi_accept on;
}


# ═══════════════════════════════════════════════════════════════
# BLOQUE HTTP
# Todo lo relacionado con el protocolo HTTP vive aquí.
# Los bloques server{} y upstream{} son hijos de este bloque.
# ═══════════════════════════════════════════════════════════════
http {
    # ── Tipos de contenido ───────────────────────────────────
    # Incluye el archivo mime.types que mapea extensiones a Content-Type.
    # Ejemplo: .html → text/html, .png → image/png
    include /etc/nginx/mime.types;

    # Tipo de contenido por defecto cuando NGINX no sabe qué es.
    # Para APIs, application/json es más apropiado que octet-stream.
    default_type application/json;


    # ── Rendimiento de transferencia ─────────────────────────
    # Usa la llamada al sistema sendfile() para enviar archivos.
    # Mucho más eficiente que read() + write(). Siempre activar.
    sendfile on;

    # Optimización de paquetes TCP: acumula datos antes de enviar.
    # Reduce el número de paquetes de red. Activa solo con sendfile on.
    tcp_nopush on;

    # Desactiva el algoritmo de Nagle: envía datos sin esperar.
    # Reduce latencia en conexiones keepalive. Complementa tcp_nopush.
    tcp_nodelay on;


    # ── Keepalive con clientes ──────────────────────────────
    # Tiempo que NGINX mantiene una conexión TCP abierta con el cliente
    # después de servir una respuesta. Evita el overhead de reconectar
    # en cada petición (especialmente útil con HTTP/1.1 y HTTP/2).
    keepalive_timeout 65s;

    # Máximo de peticiones que se sirven en una conexión keepalive
    # antes de cerrarla. Evita que una conexión viva para siempre.
    keepalive_requests 1000;


    # ── Compresión ───────────────────────────────────────────
    # Activa compresión gzip. Reduce el tamaño de respuesta JSON ~70%.
    gzip on;

    # Tamaño mínimo de respuesta para comprimir.
    # No vale la pena comprimir respuestas muy pequeñas.
    gzip_min_length 1024;

    # Tipos de contenido a comprimir.
    # No comprimas imágenes (ya están comprimidas) ni binarios.
    gzip_types
        application/json
        application/javascript
        text/plain
        text/css
        text/xml
        application/xml;

    # Nivel de compresión: 1 (rápido, menos compresión) a 9 (lento, más compresión).
    # 5-6 es el balance óptimo entre CPU y ratio de compresión.
    gzip_comp_level 5;

    # Añade el header "Vary: Accept-Encoding" para que proxies intermedios
    # cacheen versiones comprimidas y no comprimidas por separado.
    gzip_vary on;


    # ── Seguridad global ─────────────────────────────────────
    # Oculta la versión de NGINX en headers de respuesta y páginas de error.
    # Sin esto: Server: nginx/1.24.0 (revela versión exacta a atacantes)
    # Con esto: Server: nginx
    server_tokens off;

    # Tamaño máximo del cuerpo de una petición (POST/PUT body, uploads).
    # Protege contra envío de payloads gigantes que consuman memoria.
    # Para APIs: 10m es generoso. Para solo JSON: puedes usar 1m.
    client_max_body_size 10m;

    # Timeout para leer el body completo de la petición del cliente.
    # Si el cliente no termina de enviar en este tiempo, NGINX cierra.
    client_body_timeout 30s;

    # Timeout para leer los headers de la petición del cliente.
    client_header_timeout 30s;

    # Tamaño máximo de los buffers para headers de petición.
    # Protege contra ataques de header flooding.
    large_client_header_buffers 4 16k;

    # Timeout para enviar la respuesta al cliente.
    # Si el cliente no lee en este tiempo, NGINX cierra la conexión.
    send_timeout 30s;


    # ── Rate Limiting — definición de zonas ─────────────────
    # Las zonas de rate limit se definen AQUÍ (en http{}) y se APLICAN
    # dentro de los bloques location{} de cada server{}.
    #
    # Sintaxis: limit_req_zone <llave> zone=<nombre>:<tamaño> rate=<tasa>;
    #
    # <llave>: qué identifica al cliente para contar sus peticiones
    #   $binary_remote_addr = IP del cliente (4 bytes, eficiente)
    #   $http_x_api_key     = valor del header X-API-Key
    #   $server_name        = el dominio (zona global)
    #
    # <tamaño>: RAM para almacenar el estado de los clientes
    #   1MB almacena ~16.000 IPs. 10m = 10MB = ~160.000 IPs
    #
    # <tasa>: velocidad de procesamiento
    #   10r/s = 10 requests por segundo
    #   60r/m = 60 requests por minuto

    # Zona por IP: cada IP tiene su propio contador
    limit_req_zone $binary_remote_addr zone=per_ip:10m rate=20r/s;

    # Zona por API Key: cada key tiene su propio límite (más justo para APIs con auth)
    limit_req_zone $http_x_api_key zone=per_key:10m rate=100r/s;

    # Zona global: límite total de peticiones al servidor entero
    limit_req_zone $server_name zone=global:5m rate=500r/s;

    # Zona para limit_conn (conexiones simultáneas, diferente a rate)
    limit_conn_zone $binary_remote_addr zone=addr:10m;

    # Código HTTP que NGINX devuelve cuando se supera el rate limit.
    # 429 = "Too Many Requests" (el correcto según RFC 6585)
    # Por defecto NGINX usa 503, que es incorrecto para rate limiting.
    limit_req_status 429;
    limit_conn_status 429;


    # ── Caché de proxy ───────────────────────────────────────
    # Define una zona de caché en disco para respuestas del upstream.
    #
    # /var/cache/nginx  = directorio en disco donde se guardan los archivos
    # levels=1:2        = estructura de subdirectorios (evita demasiados archivos en uno)
    # keys_zone=nombre:tamaño = nombre de la zona y RAM para el índice
    # max_size=1g       = máximo espacio en disco para la caché
    # inactive=60m      = borra entradas no accedidas en 60 minutos
    # use_temp_path=off = escribe directamente al directorio (más eficiente)
    proxy_cache_path /var/cache/nginx
        levels=1:2
        keys_zone=api_cache:10m
        max_size=1g
        inactive=60m
        use_temp_path=off;


    # ── Formato de logs ──────────────────────────────────────
    # Definimos un formato JSON estructurado. Esto es compatible con
    # Elasticsearch, Datadog, Splunk, CloudWatch y cualquier sistema de logs.
    #
    # escape=json: escapa caracteres especiales en las variables para JSON válido
    log_format api_json escape=json
        '{'
            '"timestamp":"$time_iso8601",'
            '"method":"$request_method",'
            '"path":"$uri",'
            '"query_string":"$args",'
            '"http_status":$status,'
            '"bytes_sent":$bytes_sent,'
            '"request_time_s":$request_time,'
            '"upstream_addr":"$upstream_addr",'
            '"upstream_status":"$upstream_status",'
            '"upstream_response_time_s":"$upstream_response_time",'
            '"client_ip":"$remote_addr",'
            '"x_forwarded_for":"$http_x_forwarded_for",'
            '"host":"$host",'
            '"user_agent":"$http_user_agent",'
            '"request_id":"$request_id",'
            '"http_referrer":"$http_referer"'
        '}';

    # Activa el formato JSON para el access log global.
    access_log /var/log/nginx/access.log api_json;


    # ── Incluir configuraciones por servicio ─────────────────
    # Cualquier archivo .conf en conf.d/ se incluye automáticamente.
    # Así mantenemos una config por servicio o por dominio.
    include /etc/nginx/conf.d/*.conf;
}
```

---

## 7. Configuración completa como API Gateway

Este es el archivo principal que crearemos en `/etc/nginx/conf.d/api-gateway.conf`. Cada parámetro está explicado con detalle:

```nginx
# ═══════════════════════════════════════════════════════════════
# /etc/nginx/conf.d/api-gateway.conf
#
# API Gateway para dos microservicios:
#   - Users API  (MS1): maneja usuarios
#   - Orders API (MS2): maneja órdenes
# ═══════════════════════════════════════════════════════════════


# ───────────────────────────────────────────────────────────────
# SECCIÓN 1: UPSTREAM — Define los grupos de servidores backend
#
# Un bloque upstream es un "pool" de servidores para un servicio.
# NGINX elige automáticamente a cuál enviar cada petición según
# el algoritmo de balanceo configurado.
# ───────────────────────────────────────────────────────────────

upstream users_service {
    # Algoritmo de balanceo.
    # least_conn: envía al servidor con menos conexiones activas.
    # Es el mejor algoritmo para APIs con requests de duración variable.
    # Alternativas: (ninguna directiva) = round-robin, ip_hash, random
    least_conn;

    # Lista de servidores del pool.
    # Formato: server <ip>:<puerto> [opciones];
    #
    # weight=N     → este servidor recibe N veces más tráfico que weight=1
    # max_fails=N  → después de N errores consecutivos, lo marca como caído
    # fail_timeout → duración de la ventana para contar fails + cuánto espera antes de reintentar
    # backup       → solo recibe tráfico si TODOS los demás están caídos
    # down         → excluido del balanceo (útil para mantenimiento)
    server 10.0.1.10:3001 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.1.11:3001 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.1.12:3001 backup;

    # Mantiene conexiones TCP abiertas con el upstream entre peticiones.
    # Sin esto, cada petición abre y cierra una conexión (muy costoso).
    # 32 = máximo de conexiones keepalive inactivas en el pool.
    # REQUIERE proxy_http_version 1.1 y proxy_set_header Connection "" en location{}.
    keepalive 32;

    # Máximo de peticiones por conexión keepalive antes de cerrarla.
    keepalive_requests 100;

    # Timeout de inactividad de una conexión keepalive.
    # Si no hay tráfico en 60s, NGINX cierra la conexión con el upstream.
    keepalive_timeout 60s;
}


upstream orders_service {
    # ip_hash: garantiza que el mismo cliente siempre va al mismo servidor.
    # Útil si Orders tiene estado en memoria y no hay session store compartido.
    # ADVERTENCIA: si un servidor cae, sus sesiones se pierden.
    least_conn;

    server 10.0.2.10:4001 weight=2 max_fails=3 fail_timeout=30s;
    server 10.0.2.11:4001 weight=1 max_fails=3 fail_timeout=30s;

    # Servidor de backup — solo entra en acción si los anteriores fallan
    server 10.0.2.12:4001 backup;

    keepalive 32;
    keepalive_requests 100;
    keepalive_timeout 60s;
}


# ───────────────────────────────────────────────────────────────
# SECCIÓN 2: MAP — Variables condicionales
#
# El bloque map define variables cuyo valor depende de otra variable.
# Es más eficiente que bloques if{} porque se evalúa una sola vez.
# ───────────────────────────────────────────────────────────────

# Determina si una petición debe registrarse en el log.
# Los health checks y las peticiones de métricas llenarían el log.
# Valor 0 = no loguear, 1 = loguear.
map $request_uri $loggable {
    ~/health   0;   # no loguea /health, /api/health, etc.
    ~/metrics  0;   # no loguea endpoints de métricas
    ~/favicon  0;   # no loguea favicon.ico
    default    1;   # loguea todo lo demás
}

# Determina el upstream correcto basándose en la URL.
# Alternativa al uso de múltiples bloques location{} para routing complejo.
map $uri $backend {
    ~^/api/users   users_service;
    ~^/api/orders  orders_service;
    default        "";
}

# Propaga o genera un Request ID único por petición.
# Si el cliente manda X-Request-ID, lo respeta. Si no, genera uno nuevo.
# Esto permite correlacionar logs entre NGINX y todos los microservicios.
map $http_x_request_id $req_id {
    ""      $request_id;          # NGINX genera uno (UUID v4 automático)
    default $http_x_request_id;  # usa el que mandó el cliente
}


# ───────────────────────────────────────────────────────────────
# SECCIÓN 3: SERVER — Redirect HTTP → HTTPS
#
# Cualquier petición que llegue por HTTP :80 se redirige a HTTPS.
# Es una buena práctica en producción: NUNCA servir APIs sin TLS.
# ───────────────────────────────────────────────────────────────

server {
    # Escucha en el puerto 80 (HTTP) en todas las interfaces de red.
    listen 80;
    listen [::]:80;  # también IPv6

    # Este bloque aplica solo a peticiones con este Host header.
    # Para múltiples dominios, puedes poner varios separados por espacio.
    server_name api.miapp.com;

    # 301 = redirect permanente (el navegador y los proxies lo cachean).
    # Redirige preservando la URL completa (path + query string).
    return 301 https://$host$request_uri;
}


# ───────────────────────────────────────────────────────────────
# SECCIÓN 4: SERVER PRINCIPAL — El API Gateway
#
# Este es el bloque principal. Escucha en :443 (HTTPS) y maneja
# todo el routing hacia los microservicios.
# ───────────────────────────────────────────────────────────────

server {
    # Escucha en :443 con SSL y HTTP/2 activados.
    # http2: permite multiplexación de peticiones en una sola conexión TCP.
    # Mejora significativamente el rendimiento frente a HTTP/1.1.
    listen 443 ssl http2;
    listen [::]:443 ssl http2;  # IPv6

    # Este server block aplica solo para este dominio.
    server_name api.miapp.com;

    # Oculta la versión de NGINX en todos los headers y páginas de error.
    # Sobreescribe el valor global por si se olvidó poner en http{}.
    server_tokens off;


    # ── TLS / SSL ──────────────────────────────────────────
    # Ruta al certificado público (incluye la cadena de certificación completa).
    # Para Let's Encrypt: usa fullchain.pem, NO cert.pem.
    ssl_certificate /etc/letsencrypt/live/api.miapp.com/fullchain.pem;

    # Clave privada del certificado. Mantener con permisos 600.
    ssl_certificate_key /etc/letsencrypt/live/api.miapp.com/privkey.pem;

    # Parámetros DH para el intercambio de claves (forward secrecy).
    # Generar con: openssl dhparam -out /etc/nginx/dhparam.pem 2048
    ssl_dhparam /etc/nginx/dhparam.pem;

    # Solo versiones modernas y seguras de TLS.
    # TLS 1.0 y 1.1 están deprecados y son vulnerables.
    ssl_protocols TLSv1.2 TLSv1.3;

    # Suite de cifrado moderna. Prioriza AES-GCM y ChaCha20.
    # Configuración recomendada por Mozilla para "intermediate" compatibility.
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305;

    # off = el cliente elige el cipher (preferible en TLS 1.3).
    # Permite que clientes modernos usen ciphers más eficientes.
    ssl_prefer_server_ciphers off;

    # Cachea las sesiones TLS en memoria compartida entre workers.
    # Evita el handshake TLS completo en reconexiones (mejora rendimiento).
    # SSL:10m = zona llamada "SSL" de 10MB (~40.000 sesiones).
    ssl_session_cache shared:SSL:10m;

    # Tiempo que una sesión TLS en caché es válida.
    ssl_session_timeout 1d;

    # Desactiva los session tickets (mejora forward secrecy).
    # Si un atacante obtiene la ticket key, puede descifrar sesiones pasadas.
    ssl_session_tickets off;

    # OCSP Stapling: NGINX verifica proactivamente que el certificado
    # no ha sido revocado, y adjunta la prueba a la respuesta TLS.
    # Sin esto, el cliente debe contactar al CA en cada conexión (lento).
    ssl_stapling on;
    ssl_stapling_verify on;

    # DNS resolver para OCSP. Usamos los de Cloudflare y Google.
    resolver 1.1.1.1 8.8.8.8 valid=300s;
    resolver_timeout 5s;


    # ── Headers de seguridad HTTP ───────────────────────────
    # Estos headers se envían en CADA respuesta del servidor.
    # 'always' = se envían incluso en respuestas de error (4xx, 5xx).

    # HSTS: fuerza HTTPS en el navegador durante 1 año.
    # includeSubDomains: aplica también a todos los subdominios.
    # preload: permite incluir el dominio en la lista HSTS de navegadores.
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains; preload" always;

    # Evita que el navegador intente adivinar el Content-Type.
    # Previene ataques de MIME sniffing.
    add_header X-Content-Type-Options "nosniff" always;

    # Evita que la respuesta se muestre dentro de un iframe.
    # Protege contra ataques de clickjacking.
    # Para APIs esto siempre debe ser DENY.
    add_header X-Frame-Options "DENY" always;

    # Controla cuánta información del referrer se envía.
    # no-referrer: no envía ningún referrer. Privacidad máxima.
    add_header Referrer-Policy "no-referrer" always;

    # Content-Security-Policy para APIs: solo permite el origen propio.
    # Para APIs puras (no sirven HTML) esto es suficiente.
    add_header Content-Security-Policy "default-src 'self'" always;

    # Activa el filtro XSS del navegador (aunque está obsoleto en Chrome,
    # Firefox aún lo soporta y es buena práctica incluirlo).
    add_header X-XSS-Protection "1; mode=block" always;


    # ── Límites y timeouts del servidor ─────────────────────
    # Tamaño máximo del body de la petición (POST, PUT, PATCH).
    client_max_body_size 10m;

    # Timeout para leer headers de la petición.
    client_header_timeout 10s;

    # Timeout para leer el body de la petición.
    client_body_timeout 30s;

    # Timeout para enviar la respuesta completa al cliente.
    send_timeout 30s;


    # ── Logging ──────────────────────────────────────────────
    # Usa el formato JSON definido en nginx.conf.
    # La variable $loggable (definida en el bloque map{}) filtra
    # peticiones que no queremos loguear (health checks, etc.).
    access_log /var/log/nginx/api.log api_json if=$loggable;

    # Log de errores específico para este servidor virtual.
    error_log /var/log/nginx/api-error.log warn;


    # ── Headers comunes para todos los proxies ───────────────
    # Estos headers se aplican a TODOS los location{} de este server{}.
    # Los location{} hijos los heredan y pueden sobreescribirlos.

    # Versión HTTP para hablar con el upstream.
    # 1.1 es obligatorio para keepalive con upstream.
    # HTTP/2 al upstream es posible pero más complejo (no lo cubrimos aquí).
    proxy_http_version 1.1;

    # Necesario para que keepalive con upstream funcione correctamente.
    # HTTP/1.1 reutiliza conexiones por defecto; este header vacío
    # elimina el "Connection: close" que enviaría el cliente.
    proxy_set_header Connection "";

    # Pasa el host original de la petición al backend.
    # Sin esto, el backend vería "localhost" o la IP interna como Host.
    proxy_set_header Host $host;

    # IP real del cliente. Sin esto, el backend solo vería la IP de NGINX.
    proxy_set_header X-Real-IP $remote_addr;

    # Lista de IPs por las que pasó la petición.
    # $proxy_add_x_forwarded_for añade $remote_addr al header existente.
    # Formato: "IP-cliente, IP-proxy1, IP-proxy2"
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

    # Indica al backend si la petición original fue http o https.
    # Tu backend puede usarlo para generar URLs correctas.
    proxy_set_header X-Forwarded-Proto $scheme;

    # Propaga el Request ID único a los backends.
    # Permite correlacionar una petición en los logs de NGINX con
    # los logs de Users API, Orders API, base de datos, etc.
    proxy_set_header X-Request-ID $req_id;

    # Devuelve el Request ID al cliente en la respuesta.
    # Útil para que el cliente pueda reportar un ID específico en soporte.
    add_header X-Request-ID $req_id always;

    # Oculta headers internos que no deben llegar al cliente.
    proxy_hide_header X-Powered-By;
    proxy_hide_header Server;

    # ── Timeouts del proxy ───────────────────────────────────
    # Máximo tiempo para establecer conexión TCP con el upstream.
    # Si el upstream tarda más de 5s en aceptar la conexión → error.
    proxy_connect_timeout 5s;

    # Máximo tiempo para enviar la petición completa al upstream.
    proxy_send_timeout 30s;

    # Máximo tiempo esperando que el upstream empiece a responder.
    # Esto es tiempo hasta el PRIMER byte de respuesta, no la respuesta completa.
    proxy_read_timeout 30s;

    # ── Buffering del proxy ──────────────────────────────────
    # Activa el buffering: NGINX acumula la respuesta del upstream
    # antes de enviarla al cliente. Libera conexiones upstream más rápido.
    proxy_buffering on;

    # Número y tamaño de buffers para leer la respuesta del upstream.
    # 4 buffers de 8KB = 32KB total en RAM por petición.
    proxy_buffers 4 8k;

    # Buffer para la primera parte de la respuesta (headers).
    proxy_buffer_size 8k;

    # Si la respuesta no cabe en los buffers RAM, se escribe a disco temporalmente.
    proxy_temp_file_write_size 64k;

    # ── Retry y failover automático ──────────────────────────
    # Si el upstream falla, NGINX automáticamente reintenta con otro
    # servidor del grupo upstream (definido en los bloques upstream{}).
    # Lista de condiciones que disparan el retry:
    #   error        = error de conexión (servidor caído)
    #   timeout      = timeout al conectar o leer
    #   http_500/502/503/504 = el servidor respondió con error
    # ADVERTENCIA: no incluir métodos no idempotentes (POST) puede
    # causar duplicados. Considera excluirlos en updates críticos.
    proxy_next_upstream error timeout http_500 http_502 http_503 http_504;

    # Máximo de intentos de retry por petición.
    proxy_next_upstream_tries 3;

    # Timeout total para todos los intentos combinados.
    proxy_next_upstream_timeout 10s;


    # ═══════════════════════════════════════════════════════
    # LOCATION BLOCKS — Routing y reglas por ruta
    #
    # Los bloques location definen qué hacer con cada URL.
    # Se evalúan en orden de prioridad:
    #   1. = (exacto)
    #   2. ^~ (prefijo con prioridad, no evalúa regex)
    #   3. ~ / ~* (regex, en orden de aparición)
    #   4. /prefix (el más largo gana)
    # ═══════════════════════════════════════════════════════

    # ── Health Check ────────────────────────────────────────
    # El símbolo = indica match exacto: solo "/health" exacto.
    # Es la prioridad más alta y la más rápida de evaluar.
    location = /health {
        # No registra peticiones de health check en el log.
        # Sin esto, los pings de Kubernetes/load balancer llenarían el log.
        access_log off;

        # Responde directamente desde NGINX sin llegar al backend.
        # 200 OK + body JSON simple.
        return 200 '{"status":"ok","service":"nginx-gateway","ts":"$time_iso8601"}';

        # Especifica el Content-Type de la respuesta.
        add_header Content-Type application/json;

        # No aplica rate limit aquí — el health check debe responder siempre.
    }


    # ── Métricas (stub_status) ───────────────────────────────
    # Expone métricas básicas de NGINX para Prometheus y monitoreo.
    # Solo accesible desde la red interna.
    location = /nginx_status {
        stub_status;                  # activa el módulo de métricas
        access_log off;

        allow 127.0.0.1;              # solo desde localhost
        allow 10.0.0.0/8;            # red privada clase A
        deny all;                     # cualquier otra IP → 403
    }


    # ── API de Usuarios (Microservicio 1) ────────────────────
    # ^~ indica prefijo con prioridad alta. Si hace match aquí,
    # NGINX NO evalúa los bloques ~ (regex) posteriores.
    # Esto es más eficiente para rutas bien definidas.
    location ^~ /api/users/ {

        # Rate limiting: aplica dos límites simultáneamente.
        # burst=N: permite una cola de N peticiones extras.
        # nodelay: las peticiones en el burst se procesan INMEDIATO
        #          (sin esperar a que "quepan" en la tasa configurada),
        #          pero se cuentan contra el límite.
        # Sin nodelay: las peticiones de burst esperan en cola.
        limit_req zone=per_ip  burst=30  nodelay;
        limit_req zone=per_key burst=100 nodelay;
        limit_req zone=global  burst=200 nodelay;

        # Límite de conexiones simultáneas por IP (diferente al rate limit).
        # Protege contra clientes que abren muchas conexiones lentas (Slowloris).
        limit_conn addr 20;

        # Manejo de CORS (Cross-Origin Resource Sharing).
        # Necesario cuando el frontend está en un dominio diferente a la API.
        if ($request_method = OPTIONS) {
            # Responde al preflight request de CORS directamente.
            # Esto evita que la petición OPTIONS llegue al backend.
            add_header Access-Control-Allow-Origin  "$http_origin";
            add_header Access-Control-Allow-Methods "GET, POST, PUT, PATCH, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-API-Key, X-Request-ID";
            add_header Access-Control-Allow-Credentials "true";
            add_header Access-Control-Max-Age "3600";
            return 204;  # No Content — sin body para preflight
        }

        # Añade headers CORS en todas las respuestas normales.
        add_header Access-Control-Allow-Origin "$http_origin" always;
        add_header Access-Control-Allow-Credentials "true" always;

        # Caché para GETs (solo cachea métodos seguros).
        proxy_cache api_cache;

        # ¿Qué métodos se cachean?
        proxy_cache_methods GET HEAD;

        # Tiempo de vida de las respuestas cacheadas según su código HTTP.
        proxy_cache_valid 200 60s;     # 200 OK → cachea 1 minuto
        proxy_cache_valid 404 30s;     # 404 Not Found → cachea 30 segundos
        proxy_cache_valid any 10s;     # cualquier otro código → 10 segundos

        # La clave que identifica una entrada en el caché.
        # Incluir $http_authorization para que cada usuario tenga su caché.
        proxy_cache_key "$request_method:$uri:$args:$http_authorization";

        # Sirve la caché aunque esté vencida si el upstream está caído.
        proxy_cache_use_stale error timeout http_500 http_502 http_503;

        # Si un header Cache-Control: no-cache viene del cliente, ignora caché.
        proxy_cache_bypass $http_cache_control;

        # Informa al cliente si la respuesta vino de caché o no.
        # HIT = desde caché, MISS = del backend, BYPASS = ignoró caché
        add_header X-Cache-Status $upstream_cache_status always;

        # El destino del proxy: el grupo de servidores "users_service".
        # Con la / al final, NGINX ELIMINA el prefijo /api/users/ de la URL.
        # Ejemplo: /api/users/123 → backend recibe /123
        # Sin la /, backend recibe /api/users/123
        proxy_pass http://users_service/;
    }


    # ── API de Órdenes (Microservicio 2) ─────────────────────
    location ^~ /api/orders/ {

        # Rate limiting más estricto para órdenes (son transacciones)
        limit_req zone=per_ip  burst=15 nodelay;
        limit_req zone=per_key burst=50 nodelay;
        limit_conn addr 10;

        # CORS — igual que para users
        if ($request_method = OPTIONS) {
            add_header Access-Control-Allow-Origin  "$http_origin";
            add_header Access-Control-Allow-Methods "GET, POST, PUT, PATCH, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-API-Key, X-Request-ID";
            add_header Access-Control-Allow-Credentials "true";
            add_header Access-Control-Max-Age "3600";
            return 204;
        }

        add_header Access-Control-Allow-Origin "$http_origin" always;
        add_header Access-Control-Allow-Credentials "true" always;

        # Caché solo para GETs de órdenes (no cachees POSTs — son mutaciones)
        proxy_cache api_cache;
        proxy_cache_methods GET HEAD;
        proxy_cache_valid 200 30s;   # órdenes cambian más → TTL más corto
        proxy_cache_valid 404 10s;
        proxy_cache_key "$request_method:$uri:$args:$http_authorization";
        proxy_cache_use_stale error timeout;
        add_header X-Cache-Status $upstream_cache_status always;

        # No cachear si el request tiene body (POST, PUT, PATCH)
        proxy_cache_bypass $request_body;

        proxy_pass http://orders_service/;
    }


    # ── Rutas de administración — solo red interna ───────────
    # Protección por IP: solo accesible desde la red privada.
    # Útil para endpoints de admin, métricas privadas, etc.
    location ^~ /api/admin/ {
        # Lista de IPs/rangos permitidos.
        allow 127.0.0.1;          # localhost
        allow 10.0.0.0/8;        # red privada clase A (10.x.x.x)
        allow 172.16.0.0/12;     # red privada clase B (172.16-31.x.x)
        allow 192.168.0.0/16;    # red privada clase C (192.168.x.x)

        # Cualquier otra IP recibe 403 Forbidden.
        deny all;

        # Sin rate limit en admin (solo red interna de confianza)
        proxy_pass http://users_service/admin/;
    }


    # ── Catch-all: rutas no definidas ───────────────────────
    # Este location captura todo lo que no haya hecho match antes.
    # Es la última opción porque "/" es el prefijo más corto.
    location / {
        # Devuelve un 404 en JSON limpio.
        # add_header Content-Type antes del return no funciona bien con return.
        # La forma correcta es especificarlo en default_type.
        default_type application/json;
        return 404 '{"error":"not_found","message":"El endpoint solicitado no existe","path":"$request_uri"}';
    }


    # ── Páginas de error personalizadas ─────────────────────
    # Cuando ocurre un error de proxy, NGINX redirige internamente
    # a estos named locations (@nombre).

    # Mapea los códigos de error HTTP a los named locations.
    error_page 429 @rate_limited;
    error_page 502 503 504 @upstream_error;
    error_page 403 @forbidden;
    error_page 404 @not_found;

    # Error por rate limiting
    location @rate_limited {
        default_type application/json;
        add_header Retry-After 1 always;   # indica cuántos segundos esperar
        return 429 '{"error":"too_many_requests","message":"Has excedido el límite de peticiones. Intenta de nuevo en 1 segundo.","retry_after":1}';
    }

    # Error de upstream no disponible
    location @upstream_error {
        default_type application/json;
        return 503 '{"error":"service_unavailable","message":"El servicio no está disponible temporalmente. Intenta de nuevo."}';
    }

    # Error de acceso no permitido
    location @forbidden {
        default_type application/json;
        return 403 '{"error":"forbidden","message":"No tienes permisos para acceder a este recurso."}';
    }

    # Error 404 genérico
    location @not_found {
        default_type application/json;
        return 404 '{"error":"not_found","message":"El recurso solicitado no existe."}';
    }
}
```
---

## 9. Flujo completo de una petición

Veamos paso a paso qué ocurre cuando un cliente hace `GET https://api.miapp.com/api/users/2`:

```
PASO 1 — El cliente envía la petición
─────────────────────────────────────────────────────────────
  GET /api/users/2 HTTP/1.1
  Host: api.miapp.com
  Authorization: Bearer eyJhbGciOiJSUzI1NiJ9...
  X-API-Key: mi-api-key-secreta
  Accept: application/json

PASO 2 — NGINX recibe en :443
─────────────────────────────────────────────────────────────
  ✓ TLS handshake completado (descifra la petición)
  ✓ server_name: coincide con "api.miapp.com"
  ✓ server_tokens off → el cliente no sabrá la versión de NGINX

PASO 3 — Evaluación de location blocks
─────────────────────────────────────────────────────────────
  ¿Hace match "= /health"?          NO → siguiente
  ¿Hace match "= /nginx_status"?    NO → siguiente
  ¿Hace match "^~ /api/users/"?     SÍ → entra aquí, PARA la búsqueda

PASO 4 — Rate limiting
─────────────────────────────────────────────────────────────
  ¿IP 203.0.113.5 supera 20r/s?    NO → continúa
  ¿API Key supera 100r/s?           NO → continúa
  ¿Global supera 500r/s?            NO → continúa
  ¿Más de 20 conexiones desde IP?   NO → continúa

PASO 5 — CORS (no es OPTIONS, es GET → se salta el if)
─────────────────────────────────────────────────────────────
  Añade: Access-Control-Allow-Origin: https://app.miapp.com
  Añade: Access-Control-Allow-Credentials: true

PASO 6 — Caché
─────────────────────────────────────────────────────────────
  Clave de caché: "GET:/api/users/2::Bearer eyJ..."
  ¿Existe en caché? NO → va al backend (proxy MISS)

PASO 7 — Proxy hacia upstream users_service
─────────────────────────────────────────────────────────────
  Algoritmo least_conn elige: users-api-1:3001 (11 conexiones)
  sobre users-api-2:3001 (18 conexiones)

  NGINX reenvía al backend con estos headers añadidos:
    Host: api.miapp.com
    X-Real-IP: 203.0.113.5
    X-Forwarded-For: 203.0.113.5
    X-Forwarded-Proto: https
    X-Request-ID: 550e8400-e29b-41d4-a716-446655440000
    Connection: (vacío)
  
  URL en el backend:
    GET http://users-api-1:3001/2
    (el prefijo /api/users/ fue eliminado por la / en proxy_pass)

PASO 8 — Users API procesa
─────────────────────────────────────────────────────────────
  El servicio recibe GET /2
  Busca en base de datos usuario id=2
  Responde: 200 OK
  {
    "id": 2,
    "name": "Carlos López",
    "email": "carlos@ejemplo.com",
    "role": "user"
  }

PASO 9 — NGINX recibe la respuesta del backend
─────────────────────────────────────────────────────────────
  ✓ Guarda en caché (TTL: 60 segundos)
  ✓ Escribe en access.log:
    {
      "timestamp": "2024-01-15T10:30:45+00:00",
      "method": "GET",
      "path": "/api/users/2",
      "http_status": 200,
      "request_time_s": 0.012,
      "upstream_addr": "172.20.0.3:3001",
      "client_ip": "203.0.113.5",
      "request_id": "550e8400-e29b-41d4-a716-446655440000"
    }

PASO 10 — NGINX responde al cliente
─────────────────────────────────────────────────────────────
  HTTP/2 200 OK
  Content-Type: application/json
  X-Request-ID: 550e8400-e29b-41d4-a716-446655440000
  X-Cache-Status: MISS
  Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
  X-Content-Type-Options: nosniff
  X-Frame-Options: DENY
  Access-Control-Allow-Origin: https://app.miapp.com
  
  {"id":2,"name":"Carlos López","email":"carlos@ejemplo.com","role":"user"}

Tiempo total: ~12ms (de los cuales ~11ms son el backend)
Overhead de NGINX: ~1ms
```

```
Petición HTTPS
     │
     ▼
┌────────────────────────────────────────────────────────────┐
│                    NGINX API Gateway                       │
│                                                            │
│  :80 ──→ redirect 301 → :443                               │
│                                                            │
│  :443 (ssl http2)                                          │
│    │                                                       │
│    ├── TLS termination (certificado único)                 │
│    ├── Rate limiting (per_ip, per_key, global)             │
│    ├── Security headers (HSTS, X-Frame, CSP...)            │
│    ├── CORS (preflight en NGINX, no llega al backend)      │
│    ├── Request ID propagation                              │
│    ├── JSON structured logging                             │
│    │                                                       │
│    ├── location = /health      → 200 directo               │
│    ├── location ^~ /api/users/ → upstream users_service    │
│    │     ├── least_conn load balancing                     │
│    │     ├── proxy cache (60s TTL)                         │
│    │     └── failover automático                           │
│    │                                                       │
│    ├── location ^~ /api/orders/ → upstream orders_service  │
│    │     ├── least_conn load balancing                     │
│    │     ├── proxy cache (30s TTL)                         │
│    │     └── failover automático                           │
│    │                                                       │
│    ├── location ^~ /api/admin/ → solo red interna          │
│    └── location /              → 404 JSON                  │
│                                                            │
└────────────────────────────────────────────────────────────┘
         │                              │
         ▼                              ▼
┌─────────────────┐           ┌─────────────────┐
│  users_service  │           │ orders_service  │
│                 │           │                 │
│  :3001 (inst A) │           │  :4001 (inst A) │
│  :3001 (inst B) │           │  :4001 (inst B) │
│  :3001 (backup) │           │                 │
└─────────────────┘           └─────────────────┘
```


