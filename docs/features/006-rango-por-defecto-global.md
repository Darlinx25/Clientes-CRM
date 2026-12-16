# 006 - Rango por defecto global para todos los usuarios

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Que el valor `timeline_default_months` configurado por el admin desde Ajustes
se aplique a la Línea de tiempo y a Trabajos de **todos** los usuarios, no solo
al admin. El admin sigue siendo el único que puede cambiarlo: es una política
global para controlar la carga inicial de la base de datos.

## Alcance

- Incluye:
  - Un endpoint de lectura autenticado (sin permiso de admin) que devuelve el
    setting vigente.
  - `TimelinePage` y `WorksPage` leen ese endpoint, así cualquier usuario
    recibe el mismo rango inicial.
  - El panel de Ajustes del admin puede seguir editando el valor (`PUT`) y
    leyendo el mismo setting.
  - Texto de ayuda que aclara que el valor aplica a todos los usuarios.
- No incluye:
  - Migraciones ni cambios de esquema.
  - Valores por usuario o por rol.
  - Cambios en el filtro manual: sigue teniendo prioridad sobre el default.

## Cómo se implementa

### Backend

- `backend/routes/routes.go`: agregar
  `protected.GET("/timeline-settings", controllers.GetTimelineSettings)` dentro
  del grupo autenticado (rate limit + `AuthMiddleware`).
- Mantener `admin.GET("/timeline-settings", ...)` y
  `admin.PUT("/timeline-settings", ...)` actuales por compatibilidad; el `PUT`
  sigue detrás de `AdminMiddleware`, así solo el admin puede escribir.
- `backend/controllers/backup_controller.go`: reutilizar
  `GetTimelineSettings` sin lógica nueva (ya solo lee `app_settings`) y
  actualizar el comentario del endpoint.
- Sin cambios en servicios ni DTO.

### Frontend

- `frontend/src/api/timelineSettings.ts`:
  - `getTimelineSettings()` apunta a `/api/v1/timeline-settings` (autenticado).
  - `updateTimelineSettings()` sigue en `/api/v1/admin/timeline-settings`.
- `TimelinePage.tsx` y `WorksPage.tsx`: no cambia su lógica; ya llaman a
  `getTimelineSettings()`, por lo que ahora reciben el valor global también
  cuando el usuario no es admin. Se conservan el fallback técnico de 2 meses
  si falla la lectura y la referencia `fromDateTouched` para no pisar un filtro
  manual.
- `TimelineSettingsSection.tsx`: sigue usando la misma API; actualizar el texto
  de ayuda en es/en/de/fr/it para indicar que el valor rige para todos los
  usuarios.
- Tests:
  - `frontend/src/api/timelineSettings.test.ts`: nueva URL de lectura; el
    `PUT` sigue apuntando a la ruta admin.
  - `backend/controllers/timeline_settings_controller_test.go`: caso nuevo de
    usuario no admin que sí puede leer `GET /timeline-settings` y sigue
    recibiendo `403` en las rutas admin.
  - Los mocks de `WorksPage.test.tsx` y `App.test.tsx` siguen válidos porque
    no cambia la función `getTimelineSettings`.

## Datos y migración

- No toca esquema: reutiliza `app_settings` (clave `timeline_default_months`,
  migración `000038`).
- Sin backfill ni borrado; un valor ausente o inválido cae al fallback `2`.
- Backup/restore: el setting ya viaja dentro del snapshot de SQLite.

## Riesgos para integridad

- Exponer la lectura a usuarios autenticados no revela datos de clientes: solo
  devuelve un entero global.
- Los clientes con frontend 7.1 siguen funcionando: el `GET` admin se mantiene.
- Si falla la red, se mantiene el fallback de 2 meses para no romper la
  pantalla.

## Pruebas

- `go test ./controllers -run TestTimelineSettings -count=1`.
- `make backend-test`, `make migrations-lint`.
- `yarn tsc --noEmit`, `yarn test --run`, `make release-check`.
- Manual: iniciar sesión como usuario no admin y confirmar que Línea de tiempo
  y Trabajos respetan el valor cambiado por el admin.

## Criterio de terminado

- Un usuario no admin ve el mismo rango inicial que el admin.
- Solo el admin puede cambiar el valor.
- El filtro manual sigue ganando y `0 = sin filtro` sigue igual.
- Tests y gate pasan; no hay migración nueva.

## Resultado

- Qué se hizo realmente:
  - Se agregó `GET /api/v1/timeline-settings` para usuarios autenticados y se
    mantuvo `GET/PUT /api/v1/admin/timeline-settings` (solo admin para escribir).
  - El frontend lee ahora el rango global desde el endpoint autenticado; `PUT`
    de Ajustes sigue usando la ruta admin.
  - Se actualizó la ayuda en Ajustes (es/en/de/fr/it) para aclarar que el valor
    aplica a todos los usuarios.
- Desvíos / qué quedó fuera:
  - Sin migración ni cambio de esquema; se reutiliza `app_settings`.
- Pruebas ejecutadas:
  - `go test ./controllers -run TestTimelineSettings -count=1` — OK.
  - `make backend-test`, `make migrations-lint` — OK.
  - `make test-upgrade` — OK.
  - `yarn tsc --noEmit`, `yarn test --run` (70 tests), `make release-check` — OK.
- Pendientes / seguimiento:
  - Verificación manual en un usuario no admin.
