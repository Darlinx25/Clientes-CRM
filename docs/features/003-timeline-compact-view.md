# 003 - Vista compacta tipo tabla en la línea de tiempo

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Agregar una opción para cambiar la forma de ver las notas de la línea de
tiempo: además de la vista actual (timeline vertical), una vista compacta tipo
tabla (filas/columnas, estilo Excel) para escanear muchas notas más rápido.

## Alcance

- Incluye:
  - Toggle de vista en la timeline global (`/notes`): `Timeline` (actual) y
    `Tabla` (nueva).
  - Vista tabla con columnas compactas: Fecha, Cliente, Título, Estado de
    facturación.
  - En vista tabla se muestra el título por defecto; la descripción se ve al
    expandir la fila (o acción “ver detalle”) sin salir de la página.
  - La vista tabla respeta los filtros actuales (búsqueda, desde/hasta) y la
    paginación existente.
  - La etiqueta de facturación mantiene su comportamiento actual (solo lectura
    o editable según permiso), pero cambiarla requiere confirmar con “Guardar”
    en un popover pequeño (no guarda al seleccionar la opción) para evitar
    cambios accidentales sin agregar un diálogo grande.
  - La preferencia de vista se recuerda en el navegador (localStorage), no en la
    DB.
- No incluye:
  - Cambios de esquema/migración.
  - Edición inline tipo planilla.
  - Ordenamiento por columna en el servidor (se puede evaluar después; la
    paginación/orden actual por fecha se mantiene).
  - Exportar a Excel (ya existe exportación CSV).
  - Cambiar la timeline del contacto en esta iteración (se puede hacer después
    reusando el mismo componente, si se aprueba).

## Cómo se implementa

### Frontend

- `TimelinePage.tsx`: agregar estado `viewMode` (`'timeline' | 'table'`) con
  lectura/escritura en `localStorage` (clave local, ej.
  `meerkat.timeline.viewMode`), y un `ToggleButtonGroup`/botones junto al título.
- Nuevo componente `frontend/src/components/NotesTable.tsx` (reusa MUI `Table`):
  - Props: `notes`, `loading/empty`, `billingConfig`, `onBillingChanged`,
    navegación al contacto.
  - Columnas: Fecha, Cliente (link/avatar como hoy), Título, Estado.
  - Fila expandible (`Collapse`) para mostrar `content` completo y metadatos
    discretos (autor/editado) solo cuando el usuario lo abre.
  - Sin contenido en la fila principal; solo título + indicador de “ver
    detalle”.
- `NotesFilterBar.tsx` no cambia.
- `ContactTimeline.tsx` no cambia en esta iteración.
- i18n: claves es/en/de/fr/it para “Vista”, “Tabla”, “Línea de tiempo”,
  “Ver detalle/Ocultar detalle”, “Sin título”.

### Backend

- Sin cambios. La API/listado actual ya devuelve los campos necesarios.

## Datos y migración

- Toca esquema/datos existentes: no.
- No hay migración nueva. No se agregan campos ni settings de servidor.
- La preferencia de vista es solo UI local (localStorage).

## Riesgos para integridad

- Ningún riesgo de datos: no se modifican notas, permisos ni configuraciones.
- Riesgo UX: no perder acciones existentes; la vista timeline actual sigue siendo
  la default y se mantiene intacta.

## Pruebas

- Frontend:
  - Test de render de `NotesTable` (columnas, sin descripción visible por
    defecto, expandir muestra descripción).
  - Test de que el estado de facturación se renderiza y respeta el permiso
    (reusar lógica existente).
  - `tsc --noEmit`, `tsc -p tsconfig.node.json --noEmit`, `vitest run`,
    build de producción.
- Backend: sin cambios (no requiere tests nuevos).

## Criterio de terminado

- En `/notes` el usuario puede alternar entre vista timeline y vista tabla.
- La vista tabla muestra notas en filas/columnas, con título visible y detalle
  expandible.
- Filtros, paginación y etiqueta de facturación funcionan igual en ambas vistas.
- La preferencia de vista se mantiene al recargar (localStorage).
- Sin cambios de DB; typecheck/tests/build pasan.

## Resultado

- Qué se hizo realmente:
  - Toggle `Línea de tiempo / Tabla` en la timeline global (`/notes`), con
    preferencia recordada en `localStorage` (`meerkat.timeline.viewMode`).
  - Nueva vista tabla (Fecha, Cliente, Título, Estado) con descripción oculta
    por defecto y expandible por fila.
  - Cambio de facturación más seguro: el chip abre un popover; seleccionar una
    opción no guarda, solo al confirmar con “Guardar”.
  - La columna Estado reutiliza el mismo chip en la vista tabla (editable solo
    con permiso, igual que antes).
  - Bump de versión a `0.6.0` y artefactos Windows/Linux generados.
- Desvíos / qué quedó fuera:
  - La timeline del contacto no cambió (queda para otra iteración si se pide).
  - Sin ordenamiento por columna ni edición inline.
- Pruebas ejecutadas:
  - `make release-check` (migrations lint, backend tests, frontend typecheck,
    frontend tests, frontend build): OK.
  - `scripts/build-windows-exe.sh` + empaquetado zip: OK
    (`dist/historial-windows-v0.6.0.zip`).
- Pendientes / seguimiento:
  - Verificación manual en app real por parte del usuario.
