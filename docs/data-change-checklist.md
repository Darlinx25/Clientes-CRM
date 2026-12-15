---
title: Data Change Checklist
parent: Development
nav_order: 8
---

# Data-change checklist

Use this when a change touches a stored field, a model, import/export, sync, or
any persisted format. The goal is to avoid "logical data loss" (data exists but
is dropped, misread, or not carried across paths).

- [ ] **Spec first:** feature spec exists and states data impact (`docs/features/`).
- [ ] **Schema:** change is a NEW SQL migration (never edit an old one); works on
      existing rows (defaults/backfill), has a down migration, and passes
      `make migrations-lint` + `make test-upgrade`.
- [ ] **Model & validation:** GORM model / input validation updated; meaning/format
      of an existing field is not repurposed without a compatible migration.
- [ ] **API & UI:** handlers/routes and frontend types/UI/i18n updated; empty/missing
      values handled safely.
- [ ] **All data paths reviewed:** import (CSV/VCF/Excel/Monica), export, CardDAV
      /calendar sync, webhooks, and any search/filter that reads the field.
- [ ] **Backup/restore:** impact considered (DB vs photos); backup format stays
      restorable.
- [ ] **Tests:** new/updated tests for the changed paths + a regression test for
      bugs; upgrade fixture/assertion updated when stored shape/values change.
- [ ] **No runtime AutoMigrate:** schema comes from migrations only.

See [Upgrades](upgrades.md) and [Backups](getting-started.md#restore).
