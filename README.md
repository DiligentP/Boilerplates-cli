# Boilerplates
자주 사용되는 코드 조각 모음

## boil

`@diligentp/ui` 사용 규약을 프로젝트의 oxlint 설정(`.oxlintrc.json`)으로 강제하는 CLI.
다른 UI 라이브러리(antd, @mui/*, @radix-ui/*, styled-components) import를 `no-restricted-imports`로 차단한다.

```sh
go install github.com/DiligentP/Boilerplates/cmd/boil@latest

boil guard init            # 대화형(huh?)으로 규칙 병합
boil guard init -y         # 대화형 없이 기본값 적용 (CI / AI 에이전트용)
boil guard check           # 규약 적용 여부 검사, 미적용 시 exit 1 (CI용)
```

공통 플래그: `-p, --path <dir>` 대상 프로젝트(기본 `.`), `--block <pkg>` 추가 차단 패키지(반복 가능).

기존 설정과 사용자가 추가한 제한 항목은 보존하고 누락된 패키지만 추가한다. 단, 저장 시 `.oxlintrc.json` 안의 주석은 제거된다.
