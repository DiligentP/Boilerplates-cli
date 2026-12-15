# Boilerplates
자주 사용되는 코드 조각 모음

## boil

AI 에이전트/CI 전용 비대화형 CLI. `boil <domain> <action>` 패턴을 따른다.

`@diligentp/boil`은 Nexus npm 레지스트리(`npm-hosted`에 publish, `npm-public`으로 조회)에만 있고 공개 npm
레지스트리에는 없다. 설치 전에 프로젝트의 `.npmrc`(없으면 새로 만든다)에 스코프 설정이 있어야 한다.

```ini
# .npmrc
@diligentp:registry=https://nexus.diligentp.com/repository/npm-public/
```

```sh
pnpm add -D @diligentp/boil@latest
pnpm boil lint check
```

`pnpm add -D`로 설치하면 `node_modules/.bin`에만 들어가서 `pnpm boil`로 실행한다(맨 `boil`은 PATH에 없어서 동작하지 않는다).
어디서든 맨 `boil`로 쓰려면 글로벌로 설치한다(`pnpm add -g @diligentp/boil@latest` 또는 아래 설치 스크립트). 이 경우 프로젝트별 버전 고정은 되지 않는다.

저장소가 private이라 바이너리로 직접 설치하려면 `gh auth login`이 필요하다.

```sh
# Windows (PowerShell)
gh api repos/DiligentP/Boilerplates/contents/scripts/install.ps1 -H "Accept: application/vnd.github.raw" | Out-String | iex

# macOS / Linux
gh api repos/DiligentP/Boilerplates/contents/scripts/install.sh -H "Accept: application/vnd.github.raw" | sh

# Go가 있다면
go env -w GOPRIVATE=github.com/DiligentP/*
go install github.com/DiligentP/Boilerplates/cmd/boil@latest
```

설치 위치는 `BOIL_INSTALL_DIR`로 바꿀 수 있다. 릴리즈는 `v*` 태그를 push하면 GitHub Actions가 빌드해서 올리고(바이너리),
내부망 self-hosted 러너가 이어서 Nexus npm에도 publish한다.

### boil lint

`@diligentp/ui` 사용 규약을 프로젝트의 oxlint 설정(`.oxlintrc.json`)으로 강제한다.
다른 UI 라이브러리(antd, @mui/*, @radix-ui/*, styled-components) import를 `no-restricted-imports`로 차단한다.

```sh
boil lint init             # .oxlintrc.json에 규칙 병합 (없으면 생성)
boil lint check            # 규약 적용 여부 검사, 미적용 시 exit 1 (CI용)
```

기존 설정과 사용자가 추가한 제한 항목은 보존하고 누락된 패키지만 추가한다. 단, 저장 시 `.oxlintrc.json` 안의 주석은 제거된다.
`check`는 `.oxlintrc.json` 규칙뿐 아니라 `package.json`의 dependencies/devDependencies에서도 금지 패키지를 탐지한다.

### boil react

리액트 프로젝트를 준비하고 `lint init`과 동일한 규약을 적용한다.

```sh
boil react init                    # 이미 리액트 프로젝트면 바로 규약 적용
boil react init --create           # 리액트 프로젝트가 아니면 vite로 새로 생성(대상 디렉터리가 비어있어야 함) 후 규약 적용
boil react init --create --pm pnpm # 생성에 쓸 패키지 매니저 지정 (npm/pnpm/yarn, 기본 npm)
```

`package.json`에 `react` 또는 `react-dom`이 없으면 리액트 프로젝트가 아닌 것으로 본다. 이 경우 `--create` 없이 실행하면
에러로 즉시 종료하고(프로젝트를 함부로 만들지 않음), `--create`를 줬는데 대상 디렉터리가 비어있지 않아도 에러로 종료한다.

### boil go

Go 프로젝트의 gofmt / go vet / golangci-lint 규약을 강제한다. golangci-lint v2 형식(`.golangci.yml`, `version: "2"`)만 지원한다.

```sh
boil go init     # .golangci.yml에 errcheck/staticcheck/revive 병합 (없으면 생성)
boil go check    # gofmt -l, go vet, golangci-lint를 실제 실행, 실패 시 exit 1 (CI용)
boil go doctor   # go/golangci-lint 설치·버전, 설정 파일 진단 (항상 exit 0)
```

세 명령 모두 대상 디렉터리에 `go.mod`가 없으면 에러로 종료한다. `check`는 `.golangci.yml`이 없거나 `go`/`gofmt`/`golangci-lint`가
PATH에 없으면 도구를 실행하지 않고 바로 FAIL하며, 실패 종류별로 해결 방법(`boil go init`, `gofmt -w`, 코드 직접 수정)을 안내한다.
`init`은 기존 설정/주석/사용자가 켠 린터를 보존하고 빠진 린터만 추가한다(`--enable <linter>`로 추가 린터 지정). v1 형식이나
한 줄(flow) 형식 설정은 망가뜨리지 않도록 에러로 종료한다.

### boil version

```sh
boil --version           # 현재 버전 (릴리즈 바이너리는 태그, 로컬 빌드는 dev)
boil version --check     # Nexus npm 레지스트리의 latest 태그와 비교해 새 버전 안내 (항상 exit 0)
```

다른 명령은 버전을 자동으로 확인하지 않는다(CI/에이전트가 stdout을 파싱하고, 내부망 밖이면 지연될 수 있어서).
`--check`는 내부망 레지스트리에 닿아야 하며 주소는 `BOIL_REGISTRY` 환경변수로 바꿀 수 있다. 프로젝트에서 `@diligentp/boil`을
devDependency로 쓴다면 Renovate/Dependabot에 Nexus 레지스트리를 붙이면 새 버전 PR을 자동으로 받을 수 있다.

### 공통 플래그

`-p, --path <dir>` 대상 프로젝트(기본 `.`), `--block <pkg>` 추가 차단 패키지(반복 가능).
