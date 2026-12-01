# Arquitectura y Decisiones de Diseño (ADR)

Este documento registra las decisiones arquitectónicas y de producto tomadas al evolucionar **QR Studio** desde un generador monolítico en un único archivo hacia una arquitectura limpia en capas con soporte para **códigos QR dinámicos (actualizables sin reimprimir)**.

---

## ADR-001: Separación Estricta de Responsabilidades en Capas (`internal/`)

### Contexto
En la versión inicial, toda la aplicación residía en un único archivo `main.go` que mezclaba configuración, middlewares de rate limiting, decodificación HTTP, reglas de validación, codificación de imágenes, manejo de errores y llamadas HTTP directas a Supabase Storage.

### Decisión
Organizar el proyecto con un único punto de entrada (`main.go`) y paquetes planos de responsabilidad única dentro de `internal/`:

```text
main.go                             → Composición e inyección de dependencias
internal/
  ├── apperrors/                    → Errores de aplicación tipados (AppError) y traducción HTTP centralizada
  ├── config/                       → Lectura y valores por defecto de variables de entorno
  ├── domain/                       → Modelos puros (qr.go) e interfaces entre capas (ports.go)
  ├── repository/                   → Acceso a datos (Supabase PostgREST y repositorio en memoria)
  ├── storage/                      → Infraestructura de archivos (Supabase Storage) y codificador PNG
  ├── service/                      → Reglas de negocio (QRService, UploadService, DynamicQRService)
  ├── middleware/                   → Middlewares HTTP puros (RateLimiter, métodos permitidos, seguridad)
  ├── handler/                      → Controladores HTTP divididos por recurso (QR, Upload, DynamicQR)
  └── router/                       → Declaración de rutas conectando middlewares con handlers
```

### Flujo de una petición
`router` → `middleware` → `handler` → `service` → `domain` (interfaces) ← `repository` / `storage`
*(Cualquier error surgido en cualquier capa se construye mediante `apperrors` y se traduce en un único lugar con `apperrors.WriteHTTP`).*

---

## ADR-002: Edición de QRs Dinámicos sin Login Obligatorio (Capability Token + `localStorage`)

### Contexto y problema de diseño
Se requería resolver un caso muy habitual (como **el menú de un restaurante o una lista de precios**):
1. Cuando cambia el menú, **el código QR ya impreso debe seguir funcionando** sin tener que generar otro QR ni reimprimir cartelería.
2. Al mismo tiempo, la herramienta debía mantenerse **instantánea**, sin frenar a nadie obligándolo a crear cuentas y contraseñas solo para obtener un QR.

Durante el análisis evaluamos qué pasaría si permitiéramos crear el QR sin login y pidiéramos login recién al querer actualizarlo. Eso plantea un **problema de identidad**:
- Si alguien crea un QR de forma anónima hoy y vuelve semanas después e inicia sesión por primera vez, **el servidor no tiene forma legítima de saber que ese QR anónimo le pertenecía a esa persona** (y permitir reclamar cualquier QR público abriría la puerta a secuestrar menús ajenos).

### Alternativas evaluadas

| Alternativa | Ventajas | Desventajas / Por qué se descartó |
| :--- | :--- | :--- |
| **1. Login obligatorio desde el inicio** | Relación directa `user_id → QRs` en base de datos. | Frena al usuario con formularios de registro, sesiones y recuperación de contraseña incluso para un solo QR. |
| **2. Creación anónima + "Reclamo inmediato" con Login** | No bloquea la descarga inicial del QR. | Para poder actualizarlo después obliga igualmente a registrarse en ese momento antes de que se pierda el token temporal del navegador. |
| **3. Capability Token (`edit_token`) + `localStorage` + Link privado `#edit=...` *(Elegida)*** | **Cero cuentas** tanto para crear como para editar; seguro criptográficamente; inmediato en el mismo dispositivo y portable a otros. | Si el usuario borra los datos del navegador **y** no guardó su link privado de respaldo, no hay email de recuperación (mitigado con botón de copia rápida). |

### Cómo funciona la solución elegida

1. **Clave secreta de alta entropía (`Capability Token`):**
   - Al crear un QR dinámico, `DynamicQRService` genera un `slug` corto aleatorio (ej. `k8m2x9p4`) y una clave secreta de 192 bits (`ed_` + 48 caracteres hexadecimales con `crypto/rand`).
   - En Supabase **solo se almacena `SHA-256(edit_token)`** (`edit_token_hash`), nunca la clave en texto plano.
   - Para editar o borrar el QR, el cliente envía `X-Edit-Token` y el servicio lo compara en **tiempo constante** (`subtle.ConstantTimeCompare`).

2. **Experiencia directa en el mismo dispositivo (`localStorage`):**
   - El navegador guarda automáticamente los QRs creados en la sección **"Mis códigos QR editables"**, permitiendo subir el menú nuevo en dos clics cuando el usuario vuelve a entrar.

3. **Portabilidad segura entre dispositivos con Fragmento URL (`#edit=...`):**
   - El link privado tiene el formato `https://dominio/#edit=<slug>:<editToken>`.
   - Al ir detrás de `#`, el navegador **jamás envía la clave en peticiones HTTP ni en cabeceras `Referer`** (no queda expuesta en logs de servidores ni proxies). Al abrirse, `app.js` importa el QR, limpia la URL con `history.replaceState` y habilita la edición.

4. **Preparado para cuentas opcionales en el futuro:**
   - El esquema en `supabase/schema.sql` contempla añadir `user_id uuid null` sin romper ninguno de los QRs existentes si más adelante se desea ofrecer login opcional.

---

## ADR-003: Redirección `302 Found` sin Caché y Reemplazo Limpio de Archivos

1. **Evitar caché de menús antiguos:** `GET /r/{slug}` responde con `302 Found` y `Cache-Control: no-store, no-cache, must-revalidate, max-age=0` (nunca `301`), garantizando que al escanear el QR siempre se abra la versión más reciente.
2. **Validación anti-XSS / Open Redirect:** Solo se aceptan destinos con esquema `http://` o `https://` y host válido.
3. **Limpieza automática en Supabase Storage:** Al reemplazar el archivo de un QR dinámico por uno nuevo, el servicio persiste la nueva URL y elimina automáticamente el archivo anterior del bucket para no acumular archivos huérfanos.
4. **Convivencia con QRs estáticos:** Los modos **Wi-Fi** y **Texto** se generan siempre como QRs estáticos directos para que la cámara nativa del teléfono reconozca la red automáticamente, y el usuario siempre puede crear nuevos QRs independientes cuando lo necesite.
