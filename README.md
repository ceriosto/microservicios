# Miniactividad: Arquitectura de Microservicios

Proyecto básico de cuatro APIs REST independientes con SQLite y Docker Compose.

| API | Lenguaje | Puerto | Base de datos | Volumen |
|---|---|---|---|---|
| Users | Python (FastAPI) | 8000 | users.db | users_data |
| Auth | Java (HttpServer) | 8001 | auth.db | auth_data |
| Orders | Go (net/http) | 8002 | orders.db | orders_data |
| Products | JavaScript (Node.js) | 8003 | products.db | products_data |

Las bases de datos y las tablas se crean automáticamente al iniciar. Cada contenedor tiene su propio volumen montado en `/data`. No existe comunicación entre servicios. Los IDs de usuario y producto de un pedido son datos de referencia, no se validan contra otras APIs. La cuenta de Auth es independiente de los usuarios de Users.

## 1. Ejecutar el proyecto

Requisitos: Docker Desktop iniciado (o Docker Engine con Docker Compose v2) y conexión a internet para la primera construcción de imágenes. No hace falta instalar los cuatro lenguajes en el equipo.

Descomprimir el ZIP, abrir la carpeta `microservicios` en VS Code y ejecutar en la terminal:

```bash
docker compose up -d --build
docker compose ps
docker compose logs
```

Si algún puerto está ocupado, liberar ese puerto antes de iniciar. Esperar a que los servicios terminen de arrancar; si alguno falla, consultar `docker compose logs nombre-del-servicio`.

Abrir en el navegador para comprobar el estado de cada API:

- http://localhost:8000/ (Swagger: http://localhost:8000/docs)
- http://localhost:8001/health
- http://localhost:8002/
- http://localhost:8003/

## 2. Probar los endpoints

Se puede utilizar Postman o Thunder Client (VS Code). Para POST y PUT seleccionar Body > raw > JSON (o Body > JSON). La cabecera debe ser `Content-Type: application/json`. Las consultas GET y DELETE no necesitan cuerpo.

Los ejemplos utilizan el ID 1, que corresponde al primer registro de una base nueva. Si la API devuelve otro ID al crear, reemplazar el 1 en las rutas por el ID recibido.

### Users API — Python

| Método | URL | Acción |
|---|---|---|
| POST | http://localhost:8000/users | Crear usuario |
| GET | http://localhost:8000/users | Listar usuarios |
| GET | http://localhost:8000/users/1 | Consultar usuario |
| PUT | http://localhost:8000/users/1 | Actualizar usuario |
| DELETE | http://localhost:8000/users/1 | Eliminar usuario |

JSON para POST:

```json
{"nombre":"Juan Perez","correo":"juan@demo.com","password":"1234"}
```

JSON para PUT:

```json
{"nombre":"Juan Carlos Perez","correo":"juan@demo.com","password":"1234"}
```

Se almacena el hash de la contraseña y no se devuelve en las consultas. Un correo repetido devuelve 409.

### Auth API — Java

| Método | URL | Acción |
|---|---|---|
| GET | http://localhost:8001/health | Estado del servicio |
| POST | http://localhost:8001/login | Validar credenciales |

JSON para login correcto (200):

```json
{"correo":"admin@demo.com","password":"1234"}
```

Respuesta esperada: `{"valido":true,"mensaje":"Credenciales validas"}`.

JSON para login incorrecto (401):

```json
{"correo":"admin@demo.com","password":"incorrecta"}
```

Respuesta esperada: `{"valido":false,"mensaje":"Credenciales invalidas"}`.

Auth crea la cuenta de demostración al iniciar y guarda cada intento válido o inválido en `auth.db`. La contraseña se almacena como hash. No se implementan JWT, registro de cuentas ni sesiones porque no son necesarios para la consigna. Las credenciales de prueba son exclusivamente para la actividad.

### Orders API — Go

| Método | URL | Acción |
|---|---|---|
| POST | http://localhost:8002/orders | Crear pedido |
| GET | http://localhost:8002/orders | Listar pedidos |
| GET | http://localhost:8002/orders/1 | Consultar pedido |
| PUT | http://localhost:8002/orders/1 | Actualizar estado |
| DELETE | http://localhost:8002/orders/1 | Eliminar pedido |

JSON para POST (la fecha se genera automáticamente y el estado comienza como pendiente):

```json
{"usuario_id":1,"producto_id":1,"cantidad":2}
```

JSON para PUT:

```json
{"estado":"entregado"}
```

### Products API — JavaScript

| Método | URL | Acción |
|---|---|---|
| POST | http://localhost:8003/products | Crear producto |
| GET | http://localhost:8003/products | Listar productos |
| GET | http://localhost:8003/products/1 | Consultar producto |
| PUT | http://localhost:8003/products/1 | Actualizar producto |
| DELETE | http://localhost:8003/products/1 | Eliminar producto |

JSON para POST:

```json
{"nombre":"Cuaderno","precio":2.50,"descripcion":"Cuaderno de 100 hojas","stock":20}
```

JSON para PUT:

```json
{"nombre":"Cuaderno","precio":3.00,"descripcion":"Cuaderno de 100 hojas","stock":30}
```

Node 22.16 incluye SQLite y HTTP como módulos nativos. No necesita paquetes externos; por eso `package.json` tiene dependencias vacías. Puede aparecer una advertencia de SQLite experimental que no impide la ejecución.

## 3. Comprobar las bases de datos y los volúmenes

Ejecutar los siguientes comandos para mostrar los archivos independientes (cada servicio debe mostrar su propia base de datos):

```bash
docker compose exec users-api ls -l /data
docker compose exec auth-api ls -l /data
docker compose exec orders-api ls -l /data
docker compose exec products-api ls -l /data
docker volume ls
```

Consultar los registros de Auth desde un contenedor temporal de Python que monta el volumen de Auth en modo solo lectura. No forma parte de los cuatro microservicios y se elimina al terminar. Primero consultar el nombre del volumen con `docker volume ls` (normalmente `microservicios_auth_data`):

```bash
docker run --rm -v microservicios_auth_data:/data:ro python:3.12-slim python -c "import sqlite3; c=sqlite3.connect('file:/data/auth.db?mode=ro',uri=True); print(c.execute('SELECT id, correo, valido, fecha FROM autenticaciones').fetchall())"
```

## 4. Demostrar la persistencia

1. Crear un usuario, un producto, un pedido y realizar un login. Consultar los registros y guardar una captura. **No eliminar estos registros todavía.**
2. Detener y eliminar los contenedores sin eliminar sus volúmenes:

```bash
docker compose down
docker volume ls
```

3. Recrear los contenedores:

```bash
docker compose up -d
docker compose ps
```

4. Volver a realizar GET `/users`, `/orders` y `/products`; comprobar que los registros siguen existiendo. Repetir la consulta de registros de Auth del paso 3 y verificar que los intentos anteriores siguen presentes.
5. Probar DELETE de los registros creados para evidenciar el CRUD y consultar nuevamente por ID (debe devolver 404).

**Importante:** `docker compose down -v` elimina también los volúmenes y, por tanto, los datos. No utilizarlo durante la prueba de persistencia.

Para detener y arrancar sin eliminar los contenedores:

```bash
docker compose stop
docker compose start
```

## 5. Demostración para el profesor

- Mostrar el archivo `docker-compose.yml`, sus cuatro servicios y sus cuatro volúmenes.
- Mostrar `docker compose ps` con los cuatro contenedores activos.
- Abrir los cuatro puertos y probar las operaciones CRUD y el login válido e inválido.
- Mostrar los cuatro archivos SQLite y los logs con `docker compose logs`.
- Mostrar `docker compose down` y `docker compose up -d`; consultar los datos conservados.
- Mostrar DELETE y su resultado.

## 6. Entregar en GitHub

Crear un repositorio vacío en GitHub (sin README inicial). Desde la carpeta del proyecto:

```bash
git init
git add .
git commit -m "Miniactividad microservicios Docker SQLite"
git branch -M main
git remote add origin URL_DE_TU_REPOSITORIO
git push -u origin main
```

Reemplazar `URL_DE_TU_REPOSITORIO` por la URL real. No es necesario subir las bases de datos, porque cada API las inicializa automáticamente.
