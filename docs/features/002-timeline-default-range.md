# 002 - Default del rango de fechas de la timeline

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Reemplazar el default hardcodeado de la timeline global (notas desde hace 2
meses) por un valor configurable por el admin desde Ajustes. El usuario siempre
podrá cambiar el rango manualmente como hasta ahora.

## Alcance

- Incluye:
  - Configuración global `timeline_default_months` (entero 0-60; default 2).
  - `0` significa “sin filtro de fecha” (mostrar todas las notas).
  - La timeline global (`TimelinePage`) aplica el valor configurado al cargar.
  - El filtro manual de fecha sigue funcionando y no se persiste.
  - Sección admin en Ajustes para editar el valor.
- No incluye:
  - La timeline del contacto (hoy no tiene default de fecha; sigue mostrando
    todas las notas del contacto).
  - Cambiar el default por usuario: es una política global de la app.
  - Migraciones de esquema (la tabla `app_settings` ya existe).
  - Fecha fija absoluta: se configura como meses hacia atrás para que el
    default se mantenga actualizado con el tiempo.

## Cómo se implementa

### Backend

- Servicio nuevo `services/timeline_settings.go` usando el patrón de
  `auto_backup.go`:
  - Clave `timeline_default_months` en `app_settings`, guardada como texto.
  - `GetTimelineSettings(db)` devuelve `2` si no existe la clave o si el valor
    almacenado no es un entero válido.
  - `SaveTimelineSettings(db, in)` valida rango `0..60` y devuelve
    `ConfigValidationError` con `field = "months"` para mensajes claros.
- Handlers en `backup_controller.go` (donde ya viven los settings admin):
  - `GET /api/v1/admin/timeline-settings` (solo admin).
  - `PUT /api/v1/admin/timeline-settings` (solo admin, con
    `ValidateJSONMiddleware`).
- DTO `TimelineSettingsInput { Months int json:"months" }` en `models/dtos.go`.
- Rutas nuevas en `backend/routes/routes.go`.

### Frontend

- `api/timelineSettings.ts` (usa `api/client.ts`): `getTimelineSettings` y
  `updateTimelineSettings`.
- `TimelinePage.tsx`:
  - Quitar `isoMonthsAgo(2)` hardcodeado como valor inicial fijo.
  - Al cargar, consultar el setting y setear `fromDate` con
    `isoMonthsAgo(months)`; si `months === 0`, dejar `fromDate` vacío.
  - Usar una referencia interna para no sobrescribir el filtro si el usuario
    ya lo cambió manualmente antes de que llegue la respuesta.
  - Mantener `isoMonthsAgo(2)` solo como fallback técnico si falla la
    consulta (para no romper la pantalla).
- `SettingsPage.tsx`: sección admin “Línea de tiempo” con un campo numérico
  (`0-60`) y texto de ayuda (“0 = sin filtro”). Guardar vía el endpoint admin.
- i18n: claves es/en (y de/fr/it para no dejar huecos) para título, ayuda,
  etiqueta, guardado y errores.

## Datos y migración

- Toca esquema/datos existentes: no.
- No hay migración nueva: se reutiliza `app_settings` (migración `000038`).
- Un valor inválido o ausente cae al default `2` sin borrar nada.
- Backup/restore: el setting ya viaja en el snapshot de la DB; no hay nuevos
  archivos ni formatos.

## Riesgos para integridad

- No se tocan notas ni fechas almacenadas: solo cambia el filtro inicial de la
  lista.
- El usuario manualmente tiene prioridad: la carga del setting no sobrescribe
  un `fromDate` ya editado en esa sesión.
- Solo el admin puede escribir el setting; validación estricta `0..60`.

## Pruebas

- Backend: servicio (default, valores válidos e inválidos, persisted value), y
  endpoints GET/PUT con y sin admin (403 para no-admin).
- Frontend: test de la API (URLs y payload) y de la conversión
  `months -> fromDate` (incluye `0 = sin filtro`).
- Comandos:
  - `make backend-test`
  - `make migrations-lint` (sin cambios de migración, pero se verifica que no
    se rompió el lock)
  - `make frontend-typecheck`
  - `make frontend-test`
  - `make frontend-build`

## Criterio de terminado

- Con setting por defecto (2), la timeline global muestra notas desde hace 2
  meses igual que hoy.
- El admin puede cambiar el valor desde Ajustes sin tocar código.
- Con valor `0`, la timeline global no aplica filtro de fecha.
- El filtro manual sigue funcionando y no se guarda.
- Tests y build pasan; backup/restore no se ve afectado.

## Resultado

- Qué se hizo realmente:
  - `app_settings` guarda `timeline_default_months` (default 2, rango 0-60;
    0 = sin filtro) mediante un servicio con validación y fallback.
  - Endpoints admin `GET/PUT /admin/timeline-settings`.
  - `TimelinePage` carga el setting al entrar, aplica el rango inicial y no
    sobrescribe el filtro si el usuario ya lo cambió en esa sesión; muestra
    skeleton mientras carga para evitar un flash con el default anterior.
  - Sección admin en Ajustes para editar el valor, con ayuda y validación.
  - i18n en es/en/de/fr/it; docs de ajustes, API y modelo actualizados.
- Desvíos / qué quedó fuera:
  - La timeline del contacto no cambia (no tenía default de fecha).
  - El fallback técnico de 2 meses solo se usa si falla la lectura del setting.
- Pruebas ejecutadas:
  - `make backend-test`: OK.
  - `make migrations-lint`: OK (sin migraciones nuevas).
  - `tsc --noEmit` (app y `tsconfig.node.json`): OK.
  - `vitest run`: 60 tests OK (incluye API y helper de timeline).
  - Build de producción: compilado correctamente.
- Pendientes / seguimiento:
  - Ninguno. Sin release ni bump de versión; pendiente de prueba en la app
    por parte del usuario.
