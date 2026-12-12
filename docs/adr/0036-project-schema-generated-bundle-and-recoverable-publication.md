# ADR-0036: Project Schema Generated Bundle and Recoverable Publication

> 결정 이유를 보존한 기록이다. 현재 API·지원 범위는 [현행 아키텍처](../ARCHITECTURE.md)와
> [구현 현황](../status/IMPLEMENTATION_MATRIX.md)를 따른다. 옛 내부 파일 구성·단계별 검증 절차는 현재 호환 요구가 아니다.
> 당시의 전체 기록과 실행 증거는 [고정 원문](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/adr/0036-project-schema-generated-bundle-and-recoverable-publication.md)에 있다.

- 상태: Accepted
- 날짜: 2026-08-20
- 관련 work/contract: [GDJ-0037](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/work/0037-project-schema-generated-bundle-and-recoverable-publication.md), Q-010, Q-017
- 선행 결정: [ADR-0035](0035-pre-release-current-only-format-and-generated-publication.md)

## 맥락

GDJ-0036은 Schema IR, generated ABI와 migration lifecycle을 하나의 current 형식으로 재기준화했습니다. 그 terminal
baseline의 production publication은 파일별 `WriteFile` 경계였고, app/project renderer는 project 전체 snapshot과
output roster를 공동 소유하지 않았습니다. 여러 generated 파일을 순차 교체하면 중간 실패나 프로세스 중단 뒤 old/new 세대가
섞일 수 있으며, 그 GDJ-0036 baseline의 `generate-check`는 project 전체 manifest와 stale-file ownership을 검증하지 않습니다.

여러 디렉터리에 걸친 rename을 filesystem-atomic transaction으로 표현할 수는 없습니다. 대신 생성 입력을 한 번
normalize한 immutable bundle, target mutation 전 whole-candidate compile, manifest commit marker와 journal recovery,
mixed-generation compile seal을 결합해 제공 가능한 보장을 정확히 정의해야 합니다.

## 결정 기준

- 한 project schema snapshot이 모든 app/project generated output을 소유할 것
- 사용자 파일과 수정된 generated 파일을 자동 덮어쓰거나 삭제하지 않을 것
- candidate 전체가 compile되기 전에 target을 변경하지 않을 것
- 정상 오류는 prior committed bundle을 exact 보존할 것
- crash 뒤 exact old 또는 exact new 상태로 결정적으로 복구할 것
- 혼합 세대가 조용히 compile-success하지 않고 fail-closed할 것
- `generate --check`는 선택한 project tree와 Git 상태를 수정하지 않을 것. 격리 candidate workspace는 project 밖에서 정리할 것
- 개별 renderer는 pure helper로 유지하되 공식 generate/publication entry는 하나일 것

## 결정

1. `codegen.ProjectSpec`은 project package와 ordered app declarations, 선택한 `ir.AccountRole`을 소유하며
   Schema와 계정 참조를 clone, normalize, canonicalize합니다.
2. `codegen.GenerateProject(ProjectSpec)`은 opaque immutable `GeneratedBundle`을 반환합니다. Bundle은 fixed current
   roster, canonical manifest, snapshot digest와 cloned source accessors를 소유합니다.
3. Snapshot digest는 bundle format, generator ABI roster, package/layout identity, normalized schemas와 선택한 계정 역할에서
   계산합니다. Rendered output hash는 manifest에 기록하지만 snapshot 입력에는 넣지 않습니다.
4. 앱의 네 파일은 해당 앱의 입력으로 서로를 확인합니다. 프로젝트의 아홉 파일은 전체 snapshot을 확인하며,
   binding은 설치한 각 앱의 표시를 요구합니다. 서로 다른 입력으로 생성한 파일을 섞으면 컴파일에 실패합니다.
5. `internal/projectgenerate`가 whole-candidate overlay compile, read-only check, publication lock, journal과 recovery를
   소유합니다. 외부 사용자가 arbitrary file bundle이나 publisher를 조립하는 public API는 만들지 않습니다.
6. Publication은 prior manifest/file digest 재검증, same-filesystem staging+fsync, whole-candidate compile, durable
   journal, deterministic rename, manifest-last commit marker, directory fsync 순서로 수행합니다.
7. Manifest commit 전 중단은 exact old bundle로 rollback하고, commit 뒤 publisher cleanup 중단은 exact new bundle을
   검증한 뒤 cleanup을 재개합니다. 어느 상태도 증명할 수 없으면 structured recovery-required error로
   fail-closed합니다. Publisher가 성공한 뒤 outer private workspace 또는 retained root FD cleanup이 실패하면 target에
   새 snapshot이 이미 commit된 채 CLI가 success stdout 없이
   `project_generation_process_error/project_cleanup_failed`와 exit 3을 반환할 수 있습니다. 이때 caller는 재시도 전에
   `godj generate --check`로 상태를 확인합니다.
8. Stale file은 prior manifest가 소유하고 on-disk hash가 exact old value일 때만 이동/삭제합니다. Symlink,
   non-regular file, path traversal, root escape와 user modification은 conflict입니다.
9. `godj generate`만 recovery와 publication을 수행합니다. `godj generate --check`는 missing/extra/drift/interrupted
   상태를 read-only로 진단합니다.
10. 여러 디렉터리에서 external compiler가 publication 내내 성공한다는 보장은 하지 않습니다. 제공하는 보장은
    returned ordinary failure의 prior-bundle 보존, crash recovery와 mixed-generation compile fail-closed입니다.
11. Global orchestration은 선택한 project root의 device/inode identity를 `SealProjectRoot`로 고정해 `CheckRoot`,
    `NewGoCandidateVerifierRoot`, `PublishRoot` 전 과정에 전달합니다. Path rebound는 target mutation 전에 닫힌 오류로
    거부합니다. String 기반 함수는 호출 시 root를 새로 seal하는 internal convenience wrapper입니다.

## 앱을 다시 빌드하는 조건

Bundle 생성기 v2에서 로컬 앱의 입력은 Go 패키지 이름, 정규화한 앱 스키마와 앱 생성기 네 개의 ABI입니다.
메인 파일이 나머지 세 파일의 표시를 참조하고 세 파일은 메인 파일의 표시를 요구합니다.
프로젝트 binding은 각 로컬 앱의 메인 표시를 확인합니다. 앱의 네 파일을 이전 스키마로 생성한 파일로 모두 교체해도
프로젝트와 맞지 않아 컴파일에 실패합니다. 명시적인 import 별칭 때문에 실제 패키지 이름 변경이 가려질 수 있어 이름도 포함합니다.
외부 앱은 기존대로 네 파일의 표시를 개별 확인합니다. [앱 식별자](../../codegen/app_snapshot.go) · [묶음 생성](../../codegen/project_bundle.go)

다른 앱의 필드를 고치거나 binding 별칭을 바꿔도 입력이 같은 앱은 같은 바이트를 생성합니다.
앱 간 관계와 계정 역할, 경로, 설치 순서와 전체 생성기 버전은 프로젝트가 확인합니다.
생성 후보 전체의 컴파일, manifest의 소유권과 해시 대조, 바뀌지 않은 파일에 대한 사용자 수정 검사,
게시와 장애 복구 조건을 유지합니다. [캐시 재사용](../../codegen/consumertest/cache_test.go) · [서로 다른 입력의 혼합 거부](../../codegen/consumertest/project_bundle_test.go) · [게시 검증](../../internal/projectgenerate/publish_test.go)

## Current bundle roster

GDJ-0137에서 모델이 없는 앱도 같은 bundle에 포함한다. 앱 label·package·schema hash와 snapshot marker는
유지하고 모델용 import·descriptor·관계 wiring만 생략한다. 첫 모델 추가와 빈 앱의 추가/삭제도 project snapshot을
변경하며 기존 manifest 게시·복구·혼합 세대 거부 경계를 그대로 거친다. external 빈 앱에도 각 companion의 seal을 요구한다.

생성된 `InstalledApps() []apps.Config`는 같은 app package들의 import path와 IR app label을 caller 소유 목록으로
반환한다. 별도의 수동 설치 앱 선언 없이 `settings.New`에 전달할 수 있다. 순서는 canonical package alias 순서이며
startup hook 실행 순서·의존성을 선언하는 기능이 아니다. 함수는 resource를 열거나 callback을 실행하지 않는다.
추가된 생성 export는 project binding ABI `godj-codegen-rel-project-v2`에 포함한다.

App마다 다음 네 파일을 소유합니다.

- `zz_godj_generated.go`
- `zz_godj_relation.go`
- `zz_godj_relation_object.go`
- `zz_godj_relation_projection.go`

Project는 다음 아홉 파일을 소유합니다.

- `zz_godj_bindings.go`
- `zz_godj_account.go`
- `zz_godj_relation_query.go`
- `zz_godj_relation_object.go`
- `zz_godj_relation_reverse.go`
- `zz_godj_relation_prefetch.go`
- `zz_godj_relation_select_related.go`
- `zz_godj_relation_delete.go`
- `zz_godj_relation_facade.go`

Project root에는 canonical `.godj/generated-manifest.json` 하나를 둡니다.

Manifest는 map이 아닌 고정 struct 순서의 canonical JSON과 final LF를 사용합니다.

```json
{
  "format_version": 1,
  "snapshot_sha256": "<64 lowercase hex>",
  "generator_abi": [
    {"role": "<fixed role>", "filename": "<fixed filename>", "version": "<renderer ABI>"}
  ],
  "project": {"package_name": "...", "import_path": "...", "directory": "..."},
  "apps": [
    {
      "alias": "...",
      "app_label": "...",
      "package": {"package_name": "...", "import_path": "...", "directory": "..."},
      "schema_sha256": "<64 lowercase hex>"
    }
  ],
  "files": [
    {"path": "...", "owner": "project|app:<label>", "mode": "0644", "sha256": "<64 lowercase hex>"}
  ]
}
```

현재 producer ABI는 bundle/seal 1개, app renderer 4개, project renderer 9개의 고정 role 순서입니다. Apps는
app-label/alias/import/directory canonical 순서, files는 slash path lexical 순서입니다. Full normalized schema는
선택한 계정 역할과 함께 snapshot digest preimage에 넣고 manifest에는 진단용 app schema digest만 둡니다.
Account companion은 선택한 모델의 typed binding을 생성하며, 선택이 없을 때도 current ABI와 source marker를 유지합니다.
계정 선언과 runtime 권한의 경계는 [ADR-0076](0076-credential-snapshots-and-session-binding.md)을 따릅니다. Persisted format-1 decoder는
unknown/duplicate/trailing/noncanonical bytes와 순서·owner·path·mode·hash 위반을 fail-closed하지만, 안전한 prior
ABI version/roster는 소유권·stale-file upgrade 입력으로 읽습니다. 새 bundle publication은 별도 current validator가
exact current ABI와 roster를 요구합니다. 따라서 renderer version/roster 변화는 read-old/write-current로 수렴하며,
prior manifest를 현재 bytes와 같지 않다는 이유만으로 읽지 못하는 dead-end가 없습니다.

## 고려한 선택지

### 파일별 `WriteFile` 반복

각 파일의 last-good은 보존하지만 project 전체 old/new 혼합과 stale-file ownership을 닫지 못합니다. 공식 project
publication 경계로 채택하지 않습니다.

### app/project 디렉터리 swap

Generated 파일과 사용자 source가 같은 package directory에 있으므로 사용자 파일을 안전하게 보존하면서 project 전체를
원자 교체할 수 없습니다. generated-only subtree/import ownership을 다시 설계하지 않는 한 채택하지 않습니다.

### arbitrary `[]GeneratedFile` public publisher

파일이 동일 schema snapshot과 generator ABI에서 왔는지 증명하지 못합니다. Opaque `GeneratedBundle`만 공식 입력으로
사용합니다.

## 결과

- 현재 renderer 전체가 하나의 project snapshot과 manifest 아래 수렴합니다.
- Full candidate compile과 read-only drift check가 per-file write보다 앞섭니다.
- Normal failure와 crash recovery 보장이 구분됩니다.
- Manifest-owned stale deletion과 사용자 파일 보호가 명시됩니다.
- 현재 relation runtime 의미와 contract status는 바뀌지 않습니다.
- 이 ADR은 current 방향에 대해 계속 `Accepted`입니다. 구현은 GDJ-0037의 final
  full/386/repository-external source-clean-copy local gate와 exact correction head `d4643068...`의
  [EVID-105](https://github.com/progresshans/godj/blob/003afee4524a0294ada8f02c140781f3e1751a5c/docs/status/TEST_EVIDENCE.md#evid-20260821-105--gdj-0037-exact-head-hosted-completion) / CI #103
  26/26 jobs·326/326 steps를 통과해 packet 범위에서 completed/hosted-verified됐습니다. 이는 ADR 상태를 별도
  `Verified` 상태로 바꾸거나 Q-010/Q-017 전체를 닫는다는 뜻이 아닙니다.

## 비목표

- 일반-purpose filesystem transaction framework
- distributed/network filesystem atomicity
- publication 중 external compiler 무중단 성공
- arbitrary plugin generator/file layout
- user-edited generated source merge
- raw-model embedding/unwrap/sidecar 최종 UX
- 새 Field/Relation, PostgreSQL, Web, Form/Admin/API 구현
- migration writer/autodetector와 first-alpha 이후 upgrader/semver 정책
- 검증하지 않은 Windows publisher 지원
