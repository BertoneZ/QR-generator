# QR Studio (Go)

Generador web de códigos QR **estáticos y dinámicos** con backend en Go organizado en capas desacopladas.

- **QRs dinámicos (editables sin reimprimir):** ideales para menús de restaurantes, cartas o catálogos. El QR impreso apunta a una ruta corta (`/r/{slug}`) cuyo archivo o enlace de destino puede actualizarse cuantas veces sea necesario conservando el mismo código físico.
- **QRs estáticos:** enlaces directos, texto libre, credenciales de redes Wi-Fi y archivos puntuales.
- **Sin registro obligatorio:** los QRs editables se gestionan al instante desde el navegador (`localStorage`) y cuentan con un link privado de edición (`#edit=...`) respaldado criptográficamente (`SHA-256`) para abrirlos en otros dispositivos.

> Consulta [docs/DECISIONES_DE_DISENO.md](./docs/DECISIONES_DE_DISENO.md) para ver en detalle la arquitectura en capas y las decisiones de diseño adoptadas.

## Estructura en capas

```text
├── main.go                         # Punto de entrada único e inyección de dependencias
├── internal/
│   ├── apperrors/                  # Manejo centralizado de errores tipados y mapeo HTTP
│   ├── config/                     # Carga de variables de entorno
│   ├── domain/                     # Entidades de negocio e interfaces (contratos)
│   ├── repository/                 # Persistencia de QRs dinámicos (Supabase PostgREST y Memoria)
│   ├── storage/                    # Almacenamiento de archivos (Supabase Storage) y codificador PNG
│   ├── service/                    # Lógica de negocio (QRService, UploadService, DynamicQRService)
│   ├── middleware/                 # Middlewares HTTP (RateLimiter, validación de métodos, cabeceras)
│   ├── handler/                    # Controladores HTTP separados por recurso
│   └── router/                     # Registro de rutas HTTP y composición de middlewares
├── public/                         # Interfaz web estática (HTML, CSS y JS)
├── supabase/schema.sql             # Script SQL para crear la tabla dynamic_qrs
└── docs/DECISIONES_DE_DISENO.md    # Documentación arquitectónica y ADRs
```

