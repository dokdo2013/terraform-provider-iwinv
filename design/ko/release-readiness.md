# 릴리스 준비와 절차

[English](../en/release-readiness.md) · [목차](../../README.md)

v0.1.0을 준비했지만 아직 게시하지 않았습니다. T077은 서명 없는 패키지 준비, T078은 일회용 키의 서명을 검증합니다. 운영 키 서명·게시·새 환경의 Registry 설치가 검증되기 전까지 T053은 미완료입니다. Provider는 Data Source 18개·리소스 7개를 제공하며 실환경 검증의 한정된 범위는 기능 대장을 따릅니다.

## 릴리스 절차

게시한 버전은 바꿀 수 없습니다. Terraform은 Registry에 등록한 키로 릴리스를 검증하고, 사용자의 lock 파일에는 체크섬이 남습니다.

1. `CHANGELOG.md`의 `(Unreleased)`를 출시일(예: `(2026-12-31)`)로 바꿔 `main`에 병합하고 `main` workflow 네 개가 모두 통과할 때까지 기다립니다.
2. 그 커밋에 태그 하나를 만들어 push합니다: `git tag -a v0.1.0 -m v0.1.0 && git push origin v0.1.0`. 같은 이름의 브랜치는 만들지 않습니다.
3. `.github/workflows/release.yml`이 태그를 검사하고 7개 대상을 빌드한 뒤 체크섬에 서명해 **초안(draft)** 릴리스를 만듭니다. 이때까지는 공개되지 않습니다.
4. 초안에 ZIP 7개, `_SHA256SUMS`, `_SHA256SUMS.sig`, `_manifest.json`이 있는지 확인하고 공개키 `release/signing-key.asc`로 서명을 검증합니다. 잘못됐으면 게시하지 말고 초안을 삭제한 뒤 고칩니다.
5. 초안을 게시합니다. 이후에는 저장소의 변경 불가 릴리스·태그 규칙이 파일과 태그 변경을 막습니다.
6. 첫 릴리스에만: [registry.terraform.io](https://registry.terraform.io)에 `dokdo2013` GitHub 계정으로 로그인해 **User Settings → Signing Keys**에 `release/signing-key.asc`를 등록하고, **Publish → Provider**에서 이 저장소를 선택합니다. 이후 릴리스를 알리는 webhook이 생깁니다.
7. 개발 override가 없는 빈 폴더에서 `version = "0.1.0"`으로 `terraform init`을 실행해 서명키가 표시되는지 확인합니다. 그다음 README 상태와 T053을 갱신합니다.

서명키는 비공개 금고와 `release` environment의 secret `GPG_PRIVATE_KEY`에만 있습니다. 이 environment는 `v*` 태그만 받으며 PR과 `main` workflow는 읽을 수 없습니다. 키를 잃으면 Registry에 새 키를 추가하되, 이전 키로 서명한 릴리스를 쓰는 동안에는 이전 공개키를 지우지 않습니다.

## 서명 없는 반복 검증

Go 1.26.12 또는 1.27.5, GoReleaser **2.18.2**, Python 3.10 이상과 실제 Terraform **1.14.2 실행 파일**을 사용합니다. 사용자 홈 디렉터리 설정에 의존하는 버전 관리 도구의 wrapper 경로는 사용하지 않습니다.

```sh
goreleaser check
goreleaser release --snapshot --clean --skip=sign,publish --parallelism=2
cp terraform-registry-manifest.json dist/terraform-provider-iwinv_0.0.0-dev_manifest.json
python3 scripts/check_snapshot.py dist --terraform /absolute/path/to/terraform
python3 -m unittest discover -s scripts -p 'test_check_snapshot.py' -v
```

Snapshot 버전은 태그와 관계없이 `0.0.0-dev`입니다. GoReleaser는 manifest의 출시 파일명으로 체크섬을 계산합니다. 게시를 생략하면 위의 복사 명령으로 동일 파일을 배치해 오프라인 검사합니다. `dist/`는 Git에서 제외합니다. `--clean`은 이전 빌드 결과를 지우므로 보관할 로컬 근거는 먼저 다른 경로에 옮깁니다.

빌드 대상은 Darwin amd64/arm64, Linux amd64/arm64/arm(ARMv6)/s390x, Windows amd64입니다. CGO를 끄고 로컬 경로를 제거하며 Provider 버전을 주입합니다. 이는 교차 컴파일이며 모든 대상의 네이티브 실행을 검증한 것은 아닙니다. 검증기는 정확한 ZIP·내부 파일 집합, 실행 권한, CRC, 체크섬, 프로토콜 6 manifest와 Go 대상 메타데이터를 확인합니다. 합성 테스트는 손상, 체크섬 누락·중복, 잘못된 프로토콜, 추가·경로 이탈 파일, 실행 권한 누락을 거절합니다.

현재 호스트에서는 `-version`을 확인하고 격리된 filesystem mirror의 ZIP으로 실제 `terraform init`을 수행한 뒤 Provider 스키마의 등록 이름을 구현 대장과 비교합니다. dev override, 직접 다운로드 경로, 사용자 캐시, 클라우드 키를 사용하지 않습니다. 서명 없는 mirror 설치는 **서명이나 Registry 검증이 아닙니다**. 임시 설정과 lock 파일은 자동으로 지웁니다. plan/apply나 클라우드 요청은 하지 않습니다.

## 일회용 키 서명 검증

GnuPG 2.x(`gpg`, `gpgconf`)를 설치한 뒤 실행합니다.

```sh
python3 scripts/check_signing.py --goreleaser /absolute/path/to/goreleaser --terraform /absolute/path/to/terraform
```

같은 GoReleaser 설정에 `--snapshot --clean --skip=publish`를 전달하여 `dist/`를 다시 빌드합니다. 0700 임시 홈에 유효기간 하루인 RSA-3072 서명키를 만듭니다. 암호 없는 테스트 전용 키이므로 운영 서명키로 사용하면 안 됩니다. 설정된 서명 명령은 SHA-256 기반 바이너리 분리 서명을 만들고, `--no-options`로 사용자 GPG 기본 설정이 armor 등 형식을 바꾸지 못하게 합니다.

별도 키 저장소에는 공개키만 가져옵니다. GPG 성공 결과와 생성한 키의 정확한 fingerprint를 확인한 뒤 서명된 체크섬으로 ZIP 7개와 manifest를 검증합니다. 체크섬 변경, 서명 바이트 변경, ZIP 변경, 서명 누락, armor 형식, 예상과 다른 fingerprint, 알 수 없는 공개키의 7가지 실패를 거부합니다. 원본 결과를 검증한 뒤 네이티브 filesystem mirror 설치를 수행합니다. Terraform의 mirror 설치 자체가 이 GPG 서명을 인증하는 것은 아니며 Registry의 키 신뢰는 미검증입니다.

실행기는 상속된 클라우드·게시 자격증명과 사용자 Git/GPG 설정을 제외하고 공개 Go 캐시만 재사용합니다. 정상 종료와 예외 처리에서 자기 임시 키 저장소의 agent만 종료하고 임시 키 저장소와 `dist/`의 일회용 서명을 제거합니다. 키나 산출물을 업로드하지 않습니다. 강제 프로세스 종료 시에는 로컬 임시 파일을 별도로 정리해야 할 수 있습니다.

패키지 workflow는 저장소 읽기 권한, 고정된 action·도구 버전으로 이 검증을 실행하며 저장된 서명 비밀키나 릴리스 업로드를 사용하지 않습니다. 기존 프로토콜 CI는 Terraform 1.14.0/1.14.2/1.16.3을 독립적으로 검증합니다. 로컬 서명은 Darwin arm64의 GnuPG 2.5.22로 확인했으며 CI는 runner의 GnuPG 버전을 로그에 기록합니다.

## Workflow 권한과 검토 (T055)

2026-09-19 GitHub API로 저장소 설정을 조회했습니다. 기본 workflow 토큰은 읽기 전용이며 workflow의 PR 승인 권한은 꺼져 있고 첫 fork 기여자는 실행 승인이 필요합니다. 저장소 Actions secret과 environment는 없었습니다. 전체 commit SHA 고정을 저장소 정책으로 활성화한 뒤 다시 조회해 반영을 확인했습니다. 허용 Action 범위는 `all`입니다. SHA 고정은 실행 리비전을 고정할 뿐 작성자를 신뢰할 수 있다는 보장은 아닙니다. 이 결과는 조회 시점의 관측값입니다.

검증 workflow 4개는 `main` push와 `pull_request`, `contents: read`, GitHub 호스팅 Ubuntu runner, 인증정보를 남기지 않는 checkout을 사용합니다. 저장된 secret, OIDC 쓰기 권한, 릴리스 environment, `pull_request_target`, `workflow_run`, 게시 단계는 참조하지 않습니다. PR 코드는 네트워크에 접근할 수 있는 runner에서 임의 코드를 실행하므로 정적 검사가 sandbox는 아닙니다. 일반 fork 이벤트의 secret 차단과 토큰 제한은 GitHub 정책을 따릅니다. 이번 점검에서 실제 외부 fork 실행은 수행하지 않았습니다.

`Workflow audit`는 actionlint **1.7.12**로 문법·표현식·셸을, zizmor **1.30.1** 오프라인 pedantic 모드로 workflow 보안 패턴을 검사하며 low 이상 발견 시 실패합니다. zizmor는 `scripts/requirements-workflow.txt`의 정확한 SHA-256 해시를 확인해 임시 가상환경에 wheel만 설치하며 추가 의존성은 없습니다. 분석기에 API 토큰을 전달하지 않으며 온라인 보안 공지나 Action 소유자 검토를 수행하지 않습니다. actionlint에는 Go 모듈 체크섬 검증을 유지합니다. 분석 도구도 의존성이므로 갱신 시 검토가 필요합니다.

첫 검사에서 패키지 작업의 공유 Go 캐시가 산출물 캐시 오염 가능 경로로 표시됐습니다. 해당 GoReleaser 단계는 설치만 하고 서명 실행기는 게시를 생략하므로 실제 게시 릴리스의 취약점이 확인된 것은 아닙니다. 다만 서명 검증 산출물이 다른 실행의 빌드 캐시에 의존하지 않도록 패키지 작업의 공유 캐시 복원·저장을 제거했습니다. 한 실행 안의 Go 캐시는 유지하며 프로토콜 테스트 캐시는 게시와 분리합니다. 변경 후 actionlint와 zizmor의 오프라인 pedantic 검사를 low 기준으로 통과했습니다. 기준 아래 정보 수준의 작업 표시 이름 누락 5건은 남아 있으며 권한에는 영향을 주지 않습니다. 임시 합성 파일의 제목 템플릿 삽입과 잘못된 표현식 context가 실행 없이 거부됐습니다. write-all 권한은 pedantic 모드에서만 발견되어 CI에서 이 모드를 명시합니다.

도구 설치 후 재현 명령:

```sh
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 -color
zizmor --offline --no-progress --persona pedantic --min-severity low .github/workflows
```

zizmor는 해시를 고정한 요구사항 파일로 설치한 1.30.1을 사용합니다. 정확한 격리 설치 명령은 workflow에 있습니다. 정적 검사 성공이 런타임 secret 격리, 의존성 안전성, 릴리스 권한을 증명하지는 않습니다. 실제 외부 fork 실행과 향후 운영 서명·게시 workflow 검토가 남아 있어 T055는 진행 중입니다. 운영 키를 추가하기 전에 보호 environment, 변경 불가능한 버전·태그 선택, 게시 job의 최소 권한, PR 산출물·캐시와의 분리, 키 정리, 릴리스 실패 복구를 검토해야 합니다. 현재 PR job에 해당 권한을 부여하지 않습니다.

출처: [GitHub 저장소 Actions 설정](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository), [GitHub 권한 API](https://docs.github.com/en/rest/actions/permissions), [zizmor 실행 모드와 한계](https://docs.zizmor.sh/usage/), [actionlint](https://github.com/rhysd/actionlint).

## Terraform CLI 호환성

최소 버전은 Terraform 1.14.0을 유지합니다. 합성 프로토콜·문서 CI 행렬은 1.14.2와 **1.16.3**도 검증하며, 1.16.3은 2026-09-19 확인한 안정 릴리스입니다. [공식 1.16.3 릴리스](https://github.com/hashicorp/terraform/releases/tag/v1.16.3)에는 import 시 Provider 선택과 수명주기 관련 수정이 있어 이 Provider의 import·교체 동작에 관련됩니다. 최소 버전 제약만으로 이후의 모든 CLI를 검증했다고 보지 않습니다.

각 버전에서 기존 합성 `TestProtocol` 수명주기·import·drift·실패 테스트, 실제 빌드 Provider로 전체 예제 검증, 양언어 전체 스키마 비교, 공식 문서 형식 검사와 문서 오류 주입 6개 거절을 실행합니다. 이 작업에는 실키가 없습니다. 로컬 1.16.3 검증은 공식 Darwin ARM64 압축 파일의 SHA-256을 공급사 HTTPS 체크섬 파일과 비교한 뒤 임시 바이너리로 수행하며 사용자 기본 Terraform을 교체하지 않습니다.

로컬 1.16.3 프로토콜 테스트는 race detector를 켜고 통과했으며(84.978초), HCL 코드 52개·양언어 실행 스키마·공식 문서 형식·문서 오류 거절 6개도 통과했습니다. 검증한 Darwin ARM64 압축 파일 SHA-256은 `c2c45425ea4568da9803e127e589186cb3798a5944d9aff5a5bc15dd18267560`입니다. HTTPS 체크섬 비교이며 공급사의 GPG 서명을 별도로 검증했다는 뜻은 아닙니다.

이는 개별 CLI 버전의 지원 동작 검증입니다. 이전에 게시한 Provider의 기존 state 업그레이드, 모든 중간 CLI 버전, 패키지 대상 7개의 네이티브 실행이나 실환경 API 수명주기를 입증하지 않습니다. 이전 Provider 릴리스가 없어 migration 항목 T054는 `not_run`을 유지합니다.

## 남은 출시 조건

- 미해결 기능 계약과 정리 실패 T056을 해결하거나 정확한 출시 범위에 반영합니다. 작업에서 만든 웹메일 서비스는 이후 콘솔 삭제 이력과 빈 목록으로 정리를 확인했습니다. 동의하지 않은 MCP 클라이언트 등록은 여전히 정리 미확인이며, 웹메일 한 건으로 전체 T056을 합격 처리하지 않습니다.
- Provider 소개와 등록된 기능별 문서는 한·영으로 마련했습니다. 공식 형식 검사와 본문 56개 미리보기를 통과했으며 현재 페이지 28쌍의 [설명 검토 범위](guide-review.md)를 기록했습니다. 게시된 Registry 메뉴와 버전별 링크 검증(T052)은 남았습니다. 정확한 미리보기 시점·범위는 문서 정책을 따릅니다.
- 프로젝트 전용 RSA-4096 서명키를 만들어 금고와 `release` environment에 보관했습니다. 공개키를 `dokdo2013` Registry namespace에 등록하는 일이 남았습니다.
- `release.yml`은 태그에서만 실행되며 초안 릴리스까지만 만듭니다. 체크섬 서명은 일회용 키로 실행했습니다. GitHub에서 운영 키로 서명하고 초안을 올리는 과정은 첫 태그 전까지 **검증하지 않았습니다**.
- 변경할 수 없는 semantic version을 정하고 manifest·ZIP·체크섬·바이너리 형식의 분리 GPG 서명을 검증한 뒤 게시 및 새 환경의 Registry 설치를 확인합니다. 이미 게시한 버전을 덮어쓰지 않습니다. 프로토콜 6만으로 CLI 최소 버전이 표현되지 않으므로 최소 Terraform 버전도 별도로 확인합니다.
- 이전 릴리스가 생기면 지원 업그레이드 경로를 검증합니다(T054). 현재 출시된 이전 state 버전이 없으므로 migration 합격을 주장하지 않습니다. workflow 권한·외부 PR 검토(T055)도 완료해야 합니다.

T077 근거: `.goreleaser.yml`, `terraform-registry-manifest.json`, `scripts/check_snapshot.py`, `scripts/test_check_snapshot.py`, `.github/workflows/package.yml` 및 [실행 기록](contract-progress.md).

T078 근거: `scripts/check_signing.py`, `.goreleaser.yml`, `.github/workflows/package.yml` 및 같은 실행 기록입니다. [GoReleaser 서명](https://goreleaser.com/customization/sign/sign/)과 [GnuPG 테스트 키 생성](https://www.gnupg.org/documentation/manuals/gnupg/Unattended-GPG-key-generation.html)을 참고하세요.

출처: [HashiCorp 게시 요건](https://developer.hashicorp.com/terraform/registry/providers/publishing), [권장 대상](https://developer.hashicorp.com/terraform/registry/providers/os-arch), [공식 scaffold 설정](https://github.com/hashicorp/terraform-provider-scaffolding-framework/blob/main/.goreleaser.yml), [GoReleaser snapshot](https://goreleaser.com/customization/publish/snapshots/).
