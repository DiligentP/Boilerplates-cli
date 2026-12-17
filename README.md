# Boilerplates-cli
AI 에이전트/CI용 비대화형 개발 규약 CLI입니다. 프로젝트에 규약을 적용(`init`)하고 검사(`check`)합니다.

`templates/`는 `boil`이 향후 활용할 템플릿 모음입니다. 연결 작업은 [#2](https://github.com/DiligentP/Boilerplates-cli/issues/2)에서 진행합니다.

## boil

AI 에이전트/CI 전용 비대화형 CLI이며 `boil <domain> <action>` 패턴을 따릅니다.

### 설치

[GitHub 릴리즈](https://github.com/DiligentP/Boilerplates-cli/releases)의 바이너리를 설치 스크립트로 받습니다. 설치하면 어디서든 맨 `boil`로 실행할 수 있습니다.

```sh
# macOS / Linux (Windows는 Git Bash)
curl -fsSL https://github.com/DiligentP/Boilerplates-cli/releases/latest/download/install.sh | sh

# Windows (PowerShell)
irm https://github.com/DiligentP/Boilerplates-cli/releases/latest/download/install.ps1 | iex
```

기본 설치 위치는 `~/.local/bin`(Windows는 `%LOCALAPPDATA%\boil\bin`)이며, `BOIL_INSTALL_DIR`로 바꿀 수 있습니다.
`BOIL_VERSION=v0.3.2`처럼 태그를 주면 특정 버전을 설치합니다. 업데이트는 같은 명령을 다시 실행하면 됩니다.
`boil version --check`로 최신 버전 여부를 확인할 수 있습니다.

### boil lint

`@diligentp/ui` 사용 규약을 프로젝트의 oxlint 설정(`.oxlintrc.json`)으로 강제합니다.
다른 UI 라이브러리(antd, @mui/*, @radix-ui/*, styled-components) import를 `no-restricted-imports`로 차단합니다.

현재는 `@diligentp/ui` 규약만 지원합니다. 범용화는 [#1](https://github.com/DiligentP/Boilerplates-cli/issues/1)에서 진행합니다.

```sh
boil lint init             # .oxlintrc.json에 규칙 병합 (없으면 생성)
boil lint check            # 규약 적용 여부 검사, 미적용 시 exit 1 (CI용)
```

기존 설정과 사용자가 추가한 제한 항목은 보존하고 누락된 패키지만 추가합니다. 단, 저장 시 `.oxlintrc.json` 안의 주석은 제거됩니다.
`check`는 `.oxlintrc.json` 규칙뿐 아니라 `package.json`의 dependencies/devDependencies에서도 금지 패키지를 탐지합니다.

### boil react

리액트 프로젝트를 준비하고 `lint init`과 동일한 규약을 적용합니다.
현재는 `@diligentp/ui` 규약만 지원합니다. 범용화는 [#1](https://github.com/DiligentP/Boilerplates-cli/issues/1)에서 진행합니다.

```sh
boil react init                    # 이미 리액트 프로젝트면 바로 규약 적용
boil react init --create           # 리액트 프로젝트가 아니면 vite로 새로 생성(대상 디렉터리가 비어있어야 함) 후 규약 적용
boil react init --create --pm pnpm # 생성에 쓸 패키지 매니저 지정 (npm/pnpm/yarn, 기본 npm)
```

`package.json`에 `react` 또는 `react-dom`이 없으면 리액트 프로젝트가 아닌 것으로 봅니다. 이 경우 `--create` 없이 실행하면
에러로 즉시 종료하고(프로젝트를 함부로 만들지 않음), `--create`를 줬는데 대상 디렉터리가 비어있지 않아도 에러로 종료합니다.

### boil go

Go 프로젝트의 gofmt / go vet / golangci-lint 규약을 강제합니다. golangci-lint v2 형식(`.golangci.yml`, `version: "2"`)만 지원합니다.

```sh
boil go init     # .golangci.yml에 errcheck/staticcheck/revive 병합 (없으면 생성)
boil go check    # gofmt -l, go vet, golangci-lint를 실제 실행, 실패 시 exit 1 (CI용)
boil go doctor   # go/golangci-lint 설치·버전, 설정 파일 진단 (항상 exit 0)
```

세 명령 모두 대상 디렉터리에 `go.mod`가 없으면 에러로 종료합니다. `check`는 `.golangci.yml`이 없거나 `go`/`gofmt`/`golangci-lint`가
PATH에 없으면 도구를 실행하지 않고 바로 FAIL하며, 실패 종류별로 해결 방법(`boil go init`, `gofmt -w`, 코드 직접 수정)을 안내합니다.
`init`은 기존 설정/주석/사용자가 켠 린터를 보존하고 빠진 린터만 추가합니다(`--enable <linter>`로 추가 린터 지정). v1 형식이나
한 줄(flow) 형식 설정은 망가뜨리지 않도록 에러로 종료합니다.

### boil version

```sh
boil --version           # 현재 버전 (릴리즈 바이너리는 태그, 로컬 빌드는 dev)
boil version --check     # GitHub 최신 릴리즈와 비교해 새 버전 안내 (항상 exit 0)
```

다른 명령은 버전을 자동으로 확인하지 않습니다(CI/에이전트가 stdout을 파싱하고, 네트워크가 막혀 있으면 지연될 수 있기 때문입니다).
`--check`는 GitHub API에 닿아야 하며 주소는 `BOIL_RELEASE_URL` 환경변수로 바꿀 수 있습니다.

### 공통 플래그

`-p, --path <dir>` 대상 프로젝트(기본 `.`), `--block <pkg>` 추가 차단 패키지(반복 가능).
