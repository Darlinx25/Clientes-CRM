# 007 - Notas compactas en el detalle del cliente

- Estado: Hecho
- Fecha: 2026-12-15

## Objetivo

Que las notas en el detalle del cliente se muestren con el mismo formato
compacto que los trabajos (7.1), en lugar de la timeline actual de tarjetas
grandes.

## Alcance

- Incluye:
  - Refactorizar `ContactTimeline.tsx` (su único consumidor es
    `ContactDetailPage`) para mostrar cada nota como una fila compacta:
    expandir/contraer, título con “Registrado por”, fecha, botón editar y chip
    de facturación a la derecha; descripción e “editada” plegables.
  - Mantener filtros, paginación, alta de nota, “Ver eliminadas”, edición en
    `EditTimelineItemDialog` y permisos de facturación.
  - Misma línea visual que `ContactWorksList` ( Papers pequeños, sin
    encabezados de tabla ni columnas anchas).
- No incluye:
  - Cambios en la Línea de tiempo global (sigue con modos línea de tiempo /
    tabla).
  - Cambios de esquema, API ni borrado directo.
  - Mover edición o borrado a la lista global.
  - Cambiar filtros, orden ni paginación.

## Cómo se implementa

### Frontend

- `frontend/src/components/ContactTimeline.tsx`: reemplazar los componentes
  `Timeline`/`TimelineItem`/`TimelineDot` por una lista de `Paper` similar a
  `ContactWorksList`:
  - Fila superior: `IconButton` de expandir con tooltip/aria-label, título
    (fallback “Nota”), caption `Registrado por: {author_name}`, y a la derecha
    fecha + `IconButton` de editar (mismo `onEditNote`) + `NoteBillingChip`
    con su popover y `Guardar`.
  - `Collapse` con el contenido `white-space: pre-wrap` y
    `NoteEditedInfo note={note} showEditorName`.
  - Se conservan tal cual la barra de filtros compacta, el botón “Nueva nota”,
    la paginación y el botón discreto “Ver eliminadas”.
- `ContactDetailPage.tsx`: sin cambios; pasa los mismos props.
- i18n: reutilizar claves existentes (`works.registeredBy`,
  `timelinePage.detail/hideDetail`, `common.edit`, `noteBilling.*`). Solo se
  agregarían claves nuevas si falta alguna en es/en/de/fr/it.
- Tests: actualizar/agregar un test de componente que verifique que una nota
  se renderiza compacta (sin `MuiTimeline`) y que conserva editar y chip de
  facturación.

## Datos y migración

- Sin migración: es un cambio de presentación.
- No se tocan notas, fechas, `billing_status` ni `deleted_at`.
- Backup/restore no se ve afectado.

## Riesgos para integridad

- Regresión visual: el cambio se aísla al detalle del cliente; la timeline
  global no se modifica.
- Acciones: se conservan los mismos handlers; el borrado sigue dentro del
  diálogo de edición con confirmación, sin botón de un clic.
- Accesibilidad: los iconos llevan `aria-label` y tooltip, como en trabajos.

## Pruebas

- `yarn tsc --noEmit`, `yarn test --run`, `make release-check`.
- Manual: abrir un cliente con varias notas, plegar/desplegar, editar, cambiar
  facturación, filtrar, paginar y consultar “Ver eliminadas”; comparar con la
  pestaña Trabajos.

## Criterio de terminado

- Notas y trabajos del cliente comparten el estilo compacto y ya no aparecen
  tarjetas grandes de timeline.
- Siguen disponibles todas las acciones y filtros actuales.
- La timeline global queda intacta y el gate pasa.

## Resultado

- Qué se hizo realmente:
  - `ContactTimeline.tsx` pasó de tarjetas `Timeline` grandes a filas
    compactas con expandir, “Registrado por”, fecha, edición y chip de
    facturación, con el mismo patrón visual que `ContactWorksList`.
  - Se conservaron filtros, paginación, alta de nota, “Ver eliminadas” y el
    flujo de edición/borrado existente.
- Desvíos / qué quedó fuera:
  - La Línea de tiempo global no cambia.
  - Sin migración ni cambios de backend.
- Pruebas ejecutadas:
  - `yarn tsc --noEmit` — OK.
  - `yarn test --run` (70 tests, incluye test de render compacto) — OK.
  - `make release-check` y `make test-upgrade` — OK.
- Pendientes / seguimiento:
  - Verificación manual visual en un cliente con notas.
