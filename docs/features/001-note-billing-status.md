# 001 - Estado de facturación en notas

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Agregar a cada nota una etiqueta de facturación visible en la línea de tiempo,
con tres estados por defecto (“Facturado”, “No se factura”, “Pendiente de
facturar”). El admin debe poder editar el texto y el color de esas etiquetas, y
asignar a usuarios no-admin el permiso para cambiar el estado de las notas.

## Alcance

- Incluye:
  - Campo de estado de facturación persistido por nota.
  - Backfill de notas existentes al estado “pendiente” (no se pierde contenido).
  - Configuración admin editable del texto/color de los tres estados.
  - Permiso por usuario (no-admin) para cambiar el estado; admin siempre puede.
  - Etiqueta visible debajo de la fecha, alineada a la derecha, en la timeline
    global y en la timeline del contacto.
  - Export CSV de notas incluye el estado;
    el estado viaja en los webhooks de nota a través de la serialización del
    modelo.
- No incluye:
  - Crear estados nuevos ni borrar los tres estados fijos.
  - Cambiar título, contenido o fecha desde el control de facturación.
  - Funcionalidad 2 (default del rango de fechas de la timeline), que tendrá su
    propio spec.

## Cómo se implementa

### Datos y migración

1. Nueva migración numerada, sin editar migraciones históricas:
   - `notes.billing_status TEXT NOT NULL DEFAULT 'pending'` con backfill
     explícito a `'pending'` para las filas existentes.
   - `users.can_manage_note_billing BOOLEAN NOT NULL DEFAULT 0`.
   - Defaults internos de texto/color en `app_settings` (clave JSON), sin
     migración adicional: el servicio los crea con valores por defecto si no
     existen (patrón auto-backup).
2. `Makefile`/checksums: `make -C backend migrations-checksum`.

### Backend

- `models/note.go`: campo `BillingStatus` + constantes de estados.
- `models/dtos.go`: DTO propio `NoteBillingStatusInput` (validado a tres valores)
  y `NoteBillingConfig` para texto/color. `NoteInput` no acepta
  `billing_status` para evitar cambios por la edición normal de nota.
- `models/user.go` y DTOs de admin/current-user: exponer
  `can_manage_note_billing` (nunca passwords).
- Servicio nuevo de configuración de facturación en `app_settings`:
  - `GetNoteBillingConfig(db)` con defaults si no hay fila.
  - `SaveNoteBillingConfig(db)` validando los tres estados, texto no vacío y
    color `hex` simple (`#RRGGBB`) o token seguro equivalente.
- Handler `PATCH /api/v1/notes/:id/billing-status`: autenticado, verifica
  `is_admin || can_manage_note_billing`; 403 si no; 400 si valor inválido;
  no toca otros campos de la nota.
- Handler admin `GET/PUT /api/v1/admin/note-billing-config` (admin only).
- `PUT /notes/:id` continúa sin modificar `billing_status`.
- Admin update de usuario acepta el booleano de permiso; `GET /users/me` lo
  devuelve para habilitar la UI.
- Export CSV: agregar columna `Billing Status` en la sección `=== NOTES ===`.

### Frontend

- `api/notes.ts`: tipo `billing_status` en `Note`, función
  `updateNoteBillingStatus(id, status)`, tipos de configuración.
- `api/admin.ts`: `getNoteBillingConfig` / `updateNoteBillingConfig` (admin).
- `types` de usuario: campo `can_manage_note_billing`.
- `TimelinePage.tsx` y `components/ContactTimeline.tsx`: chip debajo de la
  fecha, alineado a la derecha, con texto/color configurados. Si el usuario
  tiene permiso, menú simple con tres opciones; si no, solo lectura.
- `components/UserManagementSection.tsx`: toggle de permiso por usuario.
- `SettingsPage.tsx` (sección admin): editar texto y color de los tres estados,
  con vista previa simple.
- i18n: claves es/en para etiquetas, permiso y mensajes.

## Datos y migración

- Toca esquema/datos existentes: sí.
- Migración nueva (nunca editar histórica). Backfill: todas las notas existentes
  quedan con `billing_status = 'pending'`; no se cambia contenido, fecha ni
  relaciones.
- `can_manage_note_billing` default `false`; admin siempre puede.
- Configuración de etiquetas en `app_settings` con defaults del producto;
  valores inválidos se rechazan y conservan la configuración anterior.

## Riesgos para integridad

- Un usuario sin permiso podría intentar cambiar el estado editando la nota:
  se evita porque `NoteInput` no incluye el campo y el handler de update no lo
  asigna; endpoint dedicado con autorización.
- Pérdida de notas antiguas: el backfill es `UPDATE ... SET` con valor fijo;
  la migración se prueba con fixture existente (`test-upgrade`) para confirmar
  que el conteo y el contenido no cambian.
- Config inválida: validación estricta y persistencia atómica (no overwrite
  parcial).
- Backup/restore: las columnas nuevas y el `app_settings` viajan en el snapshot
  de VACUUM INTO; al restaurar una DB older, `InitDB` aplica la migración
  `000040` y el backfill sin requerir datos externos.

## Pruebas

- Backend: migración/backfill y upgrade fixture (conteo y unchanged content),
  handler de estado (200/403/400), admin update de permiso, config get/put con
  validación, export CSV con `Billing Status`.
- Frontend: typecheck y tests de componentes/API tocados; build.
- Comandos:
  - `make migrations-lint`
  - `make test-upgrade`
  - `make backend-test`
  - `make frontend-typecheck`
  - `make frontend-test`
  - `make frontend-build`

## Criterio de terminado

- Todas las notas existentes muestran “Pendiente de facturar” por defecto.
- Solo admin o usuarios con permiso pueden cambiar el estado.
- Admin puede editar texto/color de los tres estados sin tocar código.
- Etiqueta visible debajo de la fecha, alineada a la derecha, en ambas
  timelines.
- Export incluye el estado; tests y migración pasan.

## Resultado

- Qué se hizo realmente:
  - Migración `000040` agrega `notes.billing_status` (default y backfill `pending`)
    y `users.can_manage_note_billing` (default `false`), con `down` reversible.
  - Endpoint `PATCH /notes/:id/billing-status` con permiso admin o del usuario
    habilitado; la edición normal de nota no toca el estado.
  - Configuración admin de texto/color de los 3 estados en `app_settings`
    (`GET /note-billing-config` autenticado, `PUT /admin/note-billing-config`
    solo admin), con defaults amarillo/gris/verde.
  - Chip con la etiqueta debajo de la fecha, a derecha, en timeline global y
    de contacto; menú de cambio solo para usuarios con permiso.
  - Toggle de permiso por usuario en ajustes y sección admin para editar
    etiquetas; i18n en es/en/de/fr/it; export CSV incluye `Billing Status`.
- Desvíos / qué quedó fuera:
  - El `GET` de configuración es autenticado (no solo admin) para que todos los
    usuarios vean las etiquetas configuradas; la escritura sigue siendo admin.
  - Los cambios de permiso se reflejan en la UI al volver a cargar la sesión
    (mismo patrón que el cache de `is_admin`).
- Pruebas ejecutadas:
  - `make migrations-lint`: OK.
  - `make test-upgrade`: OK (fixtures antiguas conservan filas; notas quedan
    `pending`; permiso queda desactivado).
  - `make backend-test`: OK (permisos 200/403/400/404, configuración, toggle
    admin, export, regresión de edición normal).
- Pruebas frontend ejecutadas:
  - `tsc --noEmit` (app y `tsconfig.node.json`): OK.
  - `vitest run`: 56 tests OK (incluye el nuevo test de la API de facturación).
  - Build de producción: compilado correctamente (`react-scripts build`).
- Pendientes / seguimiento:
  - Ninguno para la funcionalidad 1. La funcionalidad 2 (default del rango de
    fechas de la timeline) se hará en un spec separado.
