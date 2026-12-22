# Changelog

Versions follow [semantic versioning](https://semver.org). Before 1.0.0, a minor version may contain breaking changes; they are listed here.
버전은 유의적 버전을 따릅니다. 1.0.0 전에는 마이너 버전에 호환되지 않는 변경이 있을 수 있으며 여기에 적습니다.

## 0.1.0 (2026-12-23)

First release. 첫 릴리스입니다.

**Resources / 리소스**

- `iwinv_security_group`, `iwinv_security_group_ingress_rule`, `iwinv_security_group_egress_rule`
- `iwinv_webhosting`, `iwinv_db_instance`, `iwinv_content_cache`, `iwinv_shared_storage`

**Data sources / 데이터 소스**

- Zones, images, instance types, SSH keys, security groups, block storage types, hosted-service products and billing summaries (eighteen in total)
- 존, 이미지, 서버 상품, SSH 키, 보안 그룹, 블록 스토리지 타입, 서비스 상품, 청구 요약 (모두 18개)

**Known limits / 알려진 한계**

- Compute instances, disks and attachments cannot be created. 서버 인스턴스·디스크의 생성과 연결은 지원하지 않습니다.
- Webhosting, DBMS, cache and NAS changes other than allowlists replace the service and delete its data. 웹호스팅·DBMS·캐시·NAS는 허용 목록 외의 설정을 바꾸면 서비스를 교체하고 데이터를 삭제합니다.
- The resource lifecycles were tested against the live iwinv API in September 2026. Fixes made later for this release were tested with synthetic APIs only. 리소스 수명주기는 2026년 9월에 실제 iwinv API로 시험했습니다. 이후 출시 준비 중에 고친 부분은 합성 API로만 시험했습니다.
- Requires Terraform 1.14 or later. Terraform 1.14 이상이 필요합니다.
