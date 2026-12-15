# Boilerplates
자주 사용되는 코드 조각 모음

## boil

`@diligentp/ui` 사용 규약을 프로젝트의 oxlint 설정(`.oxlintrc.json`)으로 강제하는 CLI.
다른 UI 라이브러리(antd, @mui/*, @radix-ui/*, styled-components) import를 `no-restricted-imports`로 차단한다.

저장소가 private이라 설치에는 `gh auth login`이 필요하다.

```sh
# Windows (PowerShell)
gh api repos/DiligentP/Boilerplates/contents/scripts/install.ps1 -H "Accept: application/vnd.github.raw" | Out-String | iex

# macOS / Linux
gh api repos/DiligentP/Boilerplates/contents/scripts/install.sh -H "Accept: application/vnd.github.raw" | sh

# Go가 있다면
go env -w GOPRIVATE=github.com/DiligentP/*
go install github.com/DiligentP/Boilerplates/cmd/boil@latest
```

설치 위치는 `BOIL_INSTALL_DIR`로 바꿀 수 있다. 릴리스는 `v*` 태그를 push하면 GitHub Actions가 빌드해서 올린다.

Nexus npm 레지스트리가 설정된 프로젝트라면 npm으로도 설치할 수 있다 (CI에 `NEXUS_NPM_REGISTRY` repository variable과 `NEXUS_NPM_TOKEN` secret이 설정된 이후 릴리스부터 사용 가능).

```sh
pnpm add -D @diligentp/boil
pnpm boil guard check
```

```sh
boil guard init            # 대화형(huh?)으로 규칙 병합
boil guard init -y         # 대화형 없이 기본값 적용 (CI / AI 에이전트용)
boil guard check           # 규약 적용 여부 검사, 미적용 시 exit 1 (CI용)
```

공통 플래그: `-p, --path <dir>` 대상 프로젝트(기본 `.`), `--block <pkg>` 추가 차단 패키지(반복 가능).

기존 설정과 사용자가 추가한 제한 항목은 보존하고 누락된 패키지만 추가한다. 단, 저장 시 `.oxlintrc.json` 안의 주석은 제거된다.
