# 005 - Trabajos puntuales, navegación y flujo de alta de notas

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Agregar una sección “Trabajos” para registrar trabajos puntuales (balance,
cálculo de despido, etc.) con la misma mecánica de facturación/exportación que
las notas, y ajustar la navegación/flujo: la app inicia en Línea de tiempo y al
crear una nota el primer campo es el cliente.

## Alcance

- Incluye:
  - **Inicio en Línea de tiempo**: la ruta inicial (`/`) redirige a `/timeline`.
  - **Nueva nota**: al abrir “Nueva nota” (global), el primer campo/foco es el
    selector de Cliente; luego título y descripción.
  - **Nueva sección “Trabajos”** (nav lateral): registro de trabajos puntuales,
    vista compacta tipo tabla (sin vista timeline grande), con filtros de
    búsqueda/fecha, paginación y exportación a Excel respetando filtros.
  - **Datos del trabajo**: cliente (obligatorio), fecha (creación, como notas),
    título, descripción, estado de facturación (Pendiente/No se factura/Facturado,
    misma config/colores/permisos que notas), y “Registrado por”.
  - **Listado global de trabajos**: columnas Fecha, Cliente, Trabajo (título),
    Registrado por, Estado; detalle/descr. expandible.
  - **En el detalle del cliente**: pestañas/tabs para alternar **Notas** y
    **Trabajos** (evita mezclar y mantiene ordenado). La lista de trabajos del
    cliente se muestra en vista compacta; se puede registrar trabajo desde ahí
    (cliente preseleccionado) y exportar a Excel los trabajos del cliente (con
    los filtros actuales). También se agrega exportación a Excel de las notas del
    cliente desde su tab.
  - Permisos de facturación: reutiliza el permiso/config existente de facturación
    (mismo comportamiento que notas). Registrar/editar/eliminar trabajo: usuario
    autenticado dueño del dato (mismo modelo actual).
- No incluye:
  - Vista “timeline grande” para trabajos (solo compacta, como se pidió).
  - Adjuntos/archivos en trabajos.
  - Cambios en la exportación CSV completa existente.
  - Reportes contables/totalización de importes.
  - Edición inline tipo planilla.

## Cómo se implementa

### Datos / migración (integridad primero)

- **Migración nueva 000041** (no se edita ninguna migración existente):
  - Crea tabla `work_items` (nombre explícito, no reutiliza `notes` para no
    repurponer significado de datos existentes):
    - `id` PK, `created_at/updated_at/deleted_at` (gorm soft delete, consistente).
    - `user_id` NOT NULL, `contact_id` NOT NULL (trabajo siempre asociado a un
      cliente; se valida en API).
    - `title` TEXT, `content` TEXT NOT NULL, `date` DATETIME NOT NULL.
    - `billing_status` TEXT NOT NULL DEFAULT 'pending' (mismos valores que notas).
    - `author_id` INTEGER NOT NULL DEFAULT 0, `edited_by_id` INTEGER NOT NULL DEFAULT 0.
    - `original_title` TEXT, `original_content` TEXT.
  - Índices en `user_id`, `contact_id`, `date`.
  - Down: drop table `work_items` (tabla nueva, sin datos previos de usuarios;
    reversible).
- **Sin backfill destructivo**. No se tocan filas de `notes`/`contacts`.
- Modelo Go `WorkItem` (paralelo a `Note`), mismo snapshot de original en create.

### Backend

- Controlador `work_item_controller.go` (patrón de `note_controller`):
  - `GET /api/v1/works` (lista global filtrada/paginada: search, fromDate, toDate).
  - `GET /api/v1/works/export` (xlsx, respeta filtros, sin paginación).
  - `POST /api/v1/works` (crear; valida contact_id pertenece al usuario).
  - `GET /api/v1/contacts/:id/works` (por cliente, filtrado/paginado).
  - `GET /api/v1/contacts/:id/works/export` (xlsx del cliente).
  - `PUT /api/v1/works/:id`, `DELETE /api/v1/works/:id`.
  - `PATCH /api/v1/works/:id/billing-status` (reusa validación/permisos de
    facturación existentes).
- Reusar `GetNoteBillingConfig`/permisos (`CanManageBilling` ya aplica a notas;
  se extiende el chequeo a works con el mismo permiso para no duplicar config).
- Rutas en `routes.go` bajo el grupo autenticado.
- Tests: crear/listar/filtrar/exportar, scope por usuario, billing status
  permiso/validación, y que no afecta notas.

### Frontend

- `api/works.ts` (+ types) siguiendo `api/notes.ts`.
- `WorkListPage.tsx` (o `WorksPage.tsx`): filtros + botón Registrar trabajo +
  Exportar Excel + tabla compacta. Sin toggle timeline.
- Componente de tabla reutilizable/análoga a `NotesTable` pero con columna
  “Registrado por” y acciones de editar/eliminar; expansión para descripción.
  (Se evalúa extraer una base común; si no, componente `WorksTable` pequeño para
  no arriesgar regresión en notas.)
- `AddWorkDialog.tsx` (similar a AddNoteDialog): **Cliente primero** (autofocus),
  luego título, descripción. Fecha = ahora (como notas).
- `AddNoteDialog.tsx`: mover selector de Cliente al primer lugar y darle foco
  cuando `contactRequired` es true.
- `ContactDetailPage.tsx`: reemplazar el bloque único de Timeline por Tabs
  `Notas | Trabajos`.
  - Tab Notas: mantiene comportamiento actual + botón “Exportar Excel” (exporta
    notas del contacto con filtros actuales).
  - Tab Trabajos: tabla compacta + Registrar trabajo + Exportar Excel.
- `App.tsx`: nav agrega “Trabajos”; ruta `/` y fallbacks -> `/timeline`.
- i18n es/en/de/fr/it.

## Datos y migración

- Toca esquema/datos existentes: **sí, esquema nuevo (tabla nueva)**; **no**
  modifica datos existentes.
- Migración: `000041_add_work_items.up.sql` / `.down.sql`.
- Tablas existentes intactas; notas no cambian.
- Backup/restore: tabla nueva queda incluida en el snapshot SQLite normal.

## Riesgos para integridad

- Riesgo principal: migración sobre DB real. Mitigación: tabla nueva (solo ADD),
  sin DROP/ALTER de tablas existentes, sin tocar filas existentes; migration
  lint + upgrade tests.
- Reusar permiso/config de facturación evita divergencia de estados.
- Exportación es solo lectura.

## Pruebas

- Backend: tests de CRUD/list/filter/export de works, billing status permission,
  aislamiento por usuario/contacto; `make backend-test`; `make test-upgrade`;
  `make migrations-lint` + `migrations-checksum` para 000041.
- Frontend: typecheck + vitest + build (y test de API de works / render tabla
  básica si es estable).
- Manual: crear nota (cliente primero), inicio en timeline, crear/exportar
  trabajo global y por cliente.

## Criterio de terminado

- App inicia en Línea de tiempo.
- Nueva nota pide cliente primero.
- Existe sección Trabajos con registro, listado compacto, filtros, facturación y
  exportación Excel.
- En detalle de cliente hay tabs Notas/Trabajos, ambos exportables; trabajos en
  vista compacta con “Registrado por”.
- Migración 000041 aplica sobre DB existente sin perder datos; tests/lint pasan.

## Correcciones posteriores a la entrega

- Objetivo: alinear los trabajos con el comportamiento de las notas y quitar
  ruido en el detalle del cliente.
- Cambios:
  - En el detalle del cliente, los trabajos se muestran como una lista compacta
    (sin encabezados de tabla ni columnas anchas): título, “Registrado por”,
    fecha, estado de facturación y acciones en una sola fila; la descripción se
    despliega solo al abrirla. La tabla ancha sigue usándose solo en `/works`.
  - Edición/borrado de trabajos solo desde el detalle del cliente, con el mismo
    patrón de las notas: icono de editar en la fila, diálogo de edición y
    confirmación antes de borrar. El borrado sigue siendo soft delete
    (`deleted_at`) y se puede consultar en una vista discreta “Ver eliminados”.
    En `/works` se quitan las acciones de editar/borrar (solo alta, filtros y
    exportación).
  - `AddNoteDialog`: cuando el cliente es obligatorio, el foco va al selector
    de Cliente y el título deja de tener `autoFocus` (antes competían dos
    `autoFocus` y ganaba el título).
  - `/works` usa el mismo rango por defecto de meses hacia atrás que la línea
    de tiempo (configurable por el admin; `0` = sin filtro), y respeta cambios
    manuales del usuario.
- Datos/migración: sin migración nueva. `work_items.deleted_at` ya existe desde
  `000041`; el listado `?deleted=true` es solo lectura.
- Pruebas: backend de listado de trabajos eliminados, API de works (foco/URLs),
  foco de `AddNoteDialog`, y gate completo (`release-check`, `test-upgrade`).

## Resultado

- Qué se hizo realmente:
  - La app abre en `/timeline`; `/` y las rutas de fallback redirigen ahí y el
    primer ítem del menú es Línea de tiempo.
  - `AddNoteDialog` muestra el selector de Cliente como primer campo (con
    `autoFocus`) cuando el cliente es obligatorio, incluido el alta global de
    notas desde la línea de tiempo.
  - Migración `000041_add_work_items` crea `work_items` con `billing_status`
    pendiente por defecto, autor/editor y soft delete. No toca tablas ni filas
    existentes. `migrations.lock` se actualizó con `migrationtool checksum`.
  - Backend: CRUD de trabajos, listado global y por cliente con
    búsqueda/fechas/paginación, exportación XLSX global y por cliente, y
    `PATCH /works/:id/billing-status` con el mismo permiso/config de notas.
    También se agregó `GET /contacts/:id/notes/export` (XLSX de notas del
    cliente con filtros).
  - Frontend: página `/works` (solo tabla compacta, sin vista timeline) con
    filtros, paginación, registro/edición/eliminación, chip de facturación con
    popover y exportación Excel; `api/works.ts` y diálogos de alta/edición.
  - `ContactDetailPage` usa pestañas Notas/Trabajos. Cada pestaña tiene su
    exportación Excel con los filtros vigentes; los trabajos se muestran en
    tabla compacta con “Registrado por” y acciones.
  - Traducciones agregadas en es/en/de/fr/it.
  - Correcciones posteriores: lista compacta de trabajos en el detalle del
    cliente (sin columnas anchas ni filas vacías), edición/borrado solo desde
    el detalle con confirmación y soft delete consultable en “Ver eliminados”,
    foco del alta de notas en Cliente, y rango por defecto de meses compartido
    con la línea de tiempo en `/works`.
- Desvíos / qué quedó fuera:
  - Se incluyó editar/eliminar trabajos (el backend del spec ya lo contemplaba)
    para que el alta no quede sin corrección; no se agregó adjuntos ni vista
    timeline grande.
  - La fecha del trabajo se fija al crear (como en notas) y no se edita.
- Pruebas ejecutadas:
  - `make release-check` (lint de migraciones, `go test ./...`, typecheck,
    65 tests de Vitest y build de producción) — OK.
  - `make test-upgrade` (fixtures v23/v39 hasta schema 41 sin pérdida de filas,
    dirty schema y DB nueva) — OK.
  - `go test ./controllers -run TestWorkItemCRUDAndExport -count=1` — OK.
  - Tests nueva API de works, ruta inicial y orden del alta de notas — OK.
  - Correcciones: `go test ./...` (incluye archivado/listado de trabajos
    eliminados), test de foco de `AddNoteDialog`, test de confirmación de borrado
    de trabajo y tests de filtro por meses de `/works` — OK.
- Pendientes / seguimiento:
  - No se hicieron commit, bump de versión ni release; requieren solicitud
    explícita.
