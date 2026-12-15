---
title: Feature Specs
parent: Development
nav_order: 7
---

# Feature specs

Every non-trivial feature or behavior/data change gets a short spec **before**
implementation. The spec is the agreement on what will be built and the record
of what was actually built.

## Rules

- Create a spec before coding. Do not implement until the user approves it.
- One implementation = one spec. Split large work into small specs that can
  start and finish independently.
- Keep it brief and concrete (what, how, data impact, tests). No long design
  docs.
- If the plan changes during implementation, update the spec; do not drift
  silently.
- When finished, update the same file: set status to `Hecho`, record the real
  outcome, and list tests run. If it stops midway, set `Pausado` and record
  what is missing and what is/is not safe.
- If the change touches stored data, state the migration/backfill plan and
  confirm existing rows remain compatible (see [Upgrades](../upgrades.md) and
  the `db-upgrade-safety` skill). Never edit a historical migration.

## Naming

- Folder: `docs/features/`
- File: `NNN-short-name.md` (zero-padded number, short kebab-case name), e.g.
  `001-export-filtered-contacts.md`.
- Numbers are sequential; never reuse a number.

## Status values

`Borrador` (draft) -> `Aprobado` (approved, may implement) -> `En progreso` ->
`Hecho` or `Pausado`.

## Template

Copy this into a new file:

```md
# NNN - Short name

- Estado: Borrador | Aprobado | En progreso | Hecho | Pausado
- Fecha: YYYY-MM-DD

## Objetivo
What this change achieves (1-3 lines).

## Alcance
- Incluye:
- No incluye:

## Cómo se implementa
Concrete steps. Files/modules to touch. Key decisions.

## Datos y migración
- Toca esquema/datos existentes: sí / no
- Si sí: migración nueva (nunca editar histórica), backfill, compatibilidad con
  filas existentes, y rutas afectadas (modelo/API/UI/import-export/sync/backup).
- Si no: "No toca esquema ni datos existentes."

## Riesgos para integridad
What could affect existing data and how it is prevented.

## Pruebas
New/updated tests and the exact commands to run.

## Criterio de terminado
Observable conditions that mean this is done.

## Resultado
(Complete when finished or paused)
- Qué se hizo realmente:
- Desvíos / qué quedó fuera:
- Pruebas ejecutadas:
- Pendientes / seguimiento:
```
