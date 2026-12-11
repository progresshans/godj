# Third-party notices

## Server rendering, descriptors and images

GoDj imports the MIT-licensed [templ v0.3.1118](https://github.com/a-h/templ/tree/v0.3.1118) runtime for generated views and the same version of its generator for development. The CLI reads descriptors using [go-toml/v2 v2.4.3](https://github.com/pelletier/go-toml/tree/v2.4.3). ImageField uses the pure-Go PNG animation classifier from [pngn v0.1.3](https://github.com/gen2brain/pngn/tree/v0.1.3) alongside the Go standard library JPEG and PNG decoders. go-toml and pngn also use the MIT license.

## Account translations

The account and application runtimes decode GNU MO catalogs with gettext-go v1.0.3 (BSD-3-Clause). The authoring CLI writes PO templates with spreak v1.0.0 (MIT). GoDj supplies its Korean account messages and the library-desk example translations. GNU msginit, msgmerge and msgfmt run during development. [gettext-go source](https://github.com/chai2010/gettext-go/tree/v1.0.3) · [gettext-go license](LICENSE.gettext-go) · [spreak source](https://github.com/vorlif/spreak/tree/v1.0.0) · [spreak license](LICENSE.spreak)

## Admin interface translations

The Admin ships English, Korean, French and Polish GNU catalogs. Seventeen common captions use the translations from the pinned Django 6.1 distribution, including the labels of its nullable Boolean widget. GoDj supplies the other interface sentences. The independent Django observer opens authenticated Admin pages and records their visible controls. GNU gettext is used when authoring the catalogs. The Go application embeds the compiled MO files. [GoDj catalogs](admin/locale/admin.pot) · [Django Admin translations](https://github.com/django/django/tree/6.1/django/contrib/admin/locale) · [Django license](LICENSE.django) · [Observer](conformance/runners/django/admin_interface_reference.py)

## Form locale data

The generated Go form-format table records the public input layouts, decimal separators and grouping settings of Django 6.1. The reference runner exercises Django with Python's C locale for month and weekday names. GoDj parses inputs and renders editable values in Go. [Django 6.1 locale data](https://github.com/django/django/tree/6.1/django/conf/locale) · [Django license](LICENSE.django) · [Reproduction](conformance/runners/django/locale_format_reference.py)

The read-only calendar table records the seven named date and time presets and their translated vocabulary from the same Django 6.1 distribution. The runner independently records `date_format` and `time_format` results with the pinned IANA archive. [Display data and reproduction](conformance/runners/django/locale_display_reference.py) · [Django BSD-3-Clause license](LICENSE.django)

The validation archive bundles the form, field and formset messages selected from the 98 compiled Django 6.1 locale catalogs. The archive retains each locale’s plural rule. GoDj supplies English source messages and additional Korean, French, Polish and Spanish translations for its own validation behavior. GNU gettext filters and compiles the archive at development time. Go programs embed the compiled data. [Django source catalogs](https://github.com/django/django/tree/6.1/django/conf/locale) · [BSD-3-Clause license](LICENSE.django) · [Reproducible archive builder](conformance/runners/django/validation_catalog.py)

## IANA time zone data

`internal/zonerules/zoneinfo.zip` contains the public-domain IANA Time Zone
Database 2025c, distributed by Go 1.26.5. Its bytes match
`lib/time/zoneinfo.zip` at Go commit
`c19862e5f8415b4f24b189d065ed739517c548ba`; the archive hash, version, file
inventory and upstream build source are recorded in
`internal/zonerules/source.json`. The IANA database is in the public domain.
GoDj's catalog, immutable values and TZif/recurrence implementation are
independently written from RFC 9636. Public Location copies use Go's standard
`time.LoadLocationFromTZData`; no Go timezone implementation is copied.

The independent named-timezone observer builds the official IANA
`tzcode2025c.tar.gz` and `tzdata2025c.tar.gz` release archives only in its
development reference environment. Their LICENSE and public-domain notice
remain in the extracted source. Release URLs, archive hashes, build policy
(`backzone/zone.tab`), compiled source hash and individual TZif hashes are recorded in
`conformance/runners/django/zoned_calendar_reference/data-source.json`.
It is a separate upstream build, is not copied from GoDj's embedded archive,
and is not included in a GoDj binary or generated application.

## PostgreSQL numeric division scale

The division-scale rule in `db/sqlite/decimal_aggregate.go` is adapted from
PostgreSQL 17.10, `src/backend/utils/adt/numeric.c`, `select_div_scale`, to
match native NUMERIC averages. Portions Copyright (c) 1998-2024, PostgreSQL
Global Development Group. The PostgreSQL License is preserved in
`LICENSE.postgresql` from the pinned `REL_17_10` source.

GoDj computes the scale from decimal strings and uses Go `math/big` for exact
accumulation, division and half-away rounding. It does not include PostgreSQL
object layouts, digit-array storage or native division implementation. This
notice applies to the adapted scale rule, not to independently authored Django
reference scenarios or to GoDj's overall project license.

## Django

GoDj uses Django 6.1 as a development-time behavioral reference and test
dependency. Django is installed from PyPI by the conformance workflow and is not
part of a GoDj binary or generated source.

GoDj's conformance scenarios, including the query, write, migration, Save
lifecycle, QuerySet evaluation/cache, and migration planning fixtures, are
independently written behavioral scenarios. This also includes the
multi-migration plan execution and before-write operation/recorder failure
fixtures, the recorder-backed fresh restart planning fixtures, and the
historical project-state reconstruction and migration definition source
fixtures. Their manifest entries point to pinned Django documentation, source
symbols, and tests for provenance but do not copy or translate Django source,
fixtures, comments, or assertion structure. This notice does not classify those
scenarios as derivative works.

GDJ-0017 independently authored the migration lifecycle scenarios for fresh,
targeted, failed, and restarted execution. MIG-047..056 use GoDj-specific apps,
tables, operations, sentinels, and assertions; every provenance entry is marked
`derived=false`. The separate revision-fence feasibility harness is GoDj test
code and does not embed Django source or fixtures.

GDJ-0019 independently authored MIG-057..064 with GoDj-specific documents,
identities, operations, values, diagnostics, and assertions. The pre-release
compatibility reset rebaselined the current eight-contract corpus to the single
current format defined by Accepted ADR-0035; every current contract records
that decision as `derived=false`. The former ADR-0019 compatibility-tuple
corpus remains historical Git/evidence, not a supported input format. MIG-057
and MIG-064 additionally cite pinned Django 6.1 source or tests for observed
migration identity, graph, ordered-operation, and public executor behavior.
Those Django entries are behavioral provenance, not a claim that Django uses
GoDj's data format, and do not make the other six decision-oracle contracts
Django observations. All eight contracts retain their existing `passing`
status and registered GoDj product adapter coverage; the reference assets and
their provenance do not attribute the product format to Django.

GDJ-0021 independently authored MIG-065..074 with GoDj-specific project
selection, descriptor, flat source catalog, private runner protocol, failure,
counter, and publication observations. All ten current contracts record
Accepted ADR-0021 as `kind=decision` and `derived=false`; the definition-format
touching MIG-065..068 and MIG-073 additionally record Accepted ADR-0035 after
the current-only reset. None cites or derives from Django source, tests,
fixtures, comments, or assertion structure. The
Django-named profile, runner namespace, and oracle directory are reused only
to keep one protocol-v2 reference corpus and checksum gate. These ten
contracts retain their existing `passing` status and registered GoDj
project-check product adapter coverage; none of that claims Django provides
GoDj's descriptor, protocol, or CLI semantics.

GDJ-0023 independently authored REL-001..012 with GoDj-specific `authors` and
`blog` apps, rows, capture windows, normalized SQL-shape observations, and
mutation assertions. The scenarios cite exact Django 6.1 documentation, source
symbols, and tests only as behavioral provenance; all entries are
`derived=false` and do not copy or translate upstream source, fixture, comment,
or assertion structure. The relation fixture and oracle cover cross-app
ForeignKey metadata, forward/reverse access, nullable relations,
`PROTECT`/`SET_NULL`, `select_related`, and reverse `prefetch_related`. Their
current 12 contracts are all `passing` through registered GoDj product adapters.
That product coverage does not attribute the behavior to copied Django code and
does not claim non-SQLite backend implementation.

GDJ-0035 Phase A historically locked an independently authored, reference-only
set of 12 MIG-075..086 contracts while evaluating candidates from Proposed
ADR-0034. Those original bytes retain historical `kind=proposal`, decision ID
`GDJ-0035`, and `derived=false` provenance in Git/evidence. The current
checked-in same-ID diagnostic corpus was regenerated for the ADR-0035
current-only format and records ADR-0035 (plus ADR-0017 for MIG-086) as
`kind=decision`, `derived=false`. All twelve contracts remain `oracle_locked`
and unregistered, so this rebaseline is neither Django parity nor product
publication. Pinned Django BSD 3-Clause source and test references are limited
to the portions actually observed. GoDj scenarios, fixtures, payloads, and
assertions are written independently and do not copy or translate Django
source, fixtures, comments, or assertion structure. Any future copied,
translated, or adapted expression requires separate derived-work provenance and
file-level notices. EVID-085 and EVID-086 retain the original local and hosted
Phase A proof; they do not prove the current reset bytes.

GDJ-0014 connected a GoDj product adapter to the existing recorder-restart
scenarios and changed their implementation status; it did not add a new
upstream-derived scenario corpus. GDJ-0015 independently authored the
historical-state scenarios with GoDj-specific apps, models, tables, values, and
assertions. Their pinned Django source and test symbols record behavioral
provenance only; MIG-037..046 are all marked `derived=false`.

Django is licensed under the BSD 3-Clause license. A copy is included in
[`LICENSE.django`](LICENSE.django). If a future file copies, translates, or
adapts upstream expression, that file must be marked as derived in the contract
manifest and carry source commit, path, symbol, modification, and license
metadata close to the file.

Django is a trademark of the Django Software Foundation. GoDj is an independent
project and is not endorsed by the Django Software Foundation.

The Identity Admin input grammar adapts Django's username/email validation
character ranges and form semantics. The affected files, symbols, pinned source
and modifications are identified in [identity/admin/NOTICE.md](identity/admin/NOTICE.md).
This is separate from the independently authored input scenarios and observer.

## modernc.org/sqlite and modernc.org/libc

GoDj's M1/M2 SQLite backend directly uses `modernc.org/sqlite v1.56.0`, whose
locked dependency graph includes `modernc.org/libc v1.74.4`. Both packages are
licensed under BSD 3-Clause terms. Their upstream license texts are preserved
as [`LICENSE.modernc-sqlite`](LICENSE.modernc-sqlite) and
[`LICENSE.modernc-libc`](LICENSE.modernc-libc).

These notices cover the two selected packages, not a completed audit of every
transitive dependency in a future distributed binary. GoDj has not selected
its own distribution license yet, and no release artifact should be published
until the full dependency notice set and root project license are approved.

## pgx

GoDj's GDJ-0038 PostgreSQL backend directly uses
`github.com/jackc/pgx/v5 v5.10.0` through its `database/sql` bridge. pgx is
licensed under the MIT License; its upstream license text is preserved as
[`LICENSE.pgx`](LICENSE.pgx).

The selected module graph also includes `pgpassfile`, `pgservicefile`, and
`puddle` under MIT terms and `golang.org/x/sync` and `golang.org/x/text` under
BSD 3-Clause terms. This notice records the implementation dependency; it is
not the complete binary-distribution audit required before a release. GoDj's
own distribution license and the full transitive notice set remain release
gates.

## Duration input grammar

`internal/durationinput/duration.go` adapts Django 6.1 duration regular expressions (derived=true), with source, symbols, modifications and copyright recorded in
[`internal/durationinput/NOTICE.md`](internal/durationinput/NOTICE.md). The BSD-3-Clause notice is preserved in [`LICENSE.django`](LICENSE.django).
The Duration public-API observations remain independently written; the derived classification applies to these grammar expressions.

## Pinned Unicode text data

Identity input uses Unicode 16.0.0 tables and compressed upstream data under the
[Unicode license](internal/unicode16/LICENSE.unicode). Exact source URLs, hashes,
generation rules and independent verification are recorded in
[internal/unicode16/NOTICE.md](internal/unicode16/NOTICE.md).

## Identity password validation

Built-in password validator behavior and the embedded common-password dictionary
come from the pinned Django 6.1 distribution under [BSD-3-Clause](LICENSE.django).
Source hashes, attribution, adaptations and configuration boundaries are recorded
in [identity/PASSWORD_VALIDATION.md](identity/PASSWORD_VALIDATION.md).

## Conditional scalar and read-expression reference

The independently written
[computed-expression observer](conformance/runners/django/computed_expression_reference/observe.py)
uses synthetic inputs and Django 6.1 public query APIs to observe CASE, arithmetic,
projection, grouping, aggregates, and update behavior on SQLite and PostgreSQL.
It does not consume GoDj output or expected-result fixtures. Its observations are
development-time behavioral evidence, not an implementation copied from Django.
The [source manifest](conformance/runners/django/computed_expression_reference/source-verification.json)
records exact URLs and hashes for ten relevant modules at Django commit
`fe0a859f537d4238cf49fca39073513206f83122`, including `expressions.py`, `query.py`,
`aggregates.py`, and the SQL compilers/backend operations. Django copyright and
BSD 3-Clause terms are preserved in [LICENSE.django](LICENSE.django).
The checked-in raw observations retain their observer/source hashes; product
implementation and environment-specific verification are recorded separately.

The [Decimal expression observer](conformance/runners/django/decimal_expression_reference/observe.py)
also independently exercises the pinned Django public API, verifies twenty module
identities, and retains native SQL and rollback/cleanup evidence. Django remains
BSD-3-Clause, with its license in LICENSE.django.
The SQLite `decimalDivisionScale` helper in `db/sqlite/decimal_expression.go`
extends the PostgreSQL 17.10 `select_div_scale` semantic adaptation already used
for averages (derived=true). It uses canonical operand scales and Go big integers,
not PostgreSQL internal representations. PostgreSQL copyright and its license
remain in LICENSE.postgresql; native trailing display scale is not reproduced.
