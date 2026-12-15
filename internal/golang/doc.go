package golang

const goLong = `Go 프로젝트의 코드 스타일/규칙(gofmt, go vet, golangci-lint)을 강제한다.

기본으로 켜는 린터: errcheck, staticcheck, revive
(--enable로 추가 가능, boil go init에서 반복 사용 가능).
golangci-lint v2 형식(.golangci.yml, version: "2")만 지원한다.`

const initLong = `.golangci.yml의 linters.enable에 기본 린터를 병합한다. 파일이 없으면
version: "2" 형식으로 새로 만든다.

기존 설정, 주석, 사용자가 이미 켜둔 린터는 그대로 두고 빠진 린터만
추가한다. 변경사항이 없으면 그 사실만 출력하고 끝낸다(exit 0).
version이 "2"가 아닌 설정(v1 형식)이나 linters를 한 줄(flow) 형식으로
쓴 설정은 망가뜨리지 않도록 에러로 종료한다(exit 1). go.mod가 없는
디렉터리도 에러로 종료한다.`

const initExample = `  boil go init
  boil go init -p ./services/api --enable gocritic`

const checkLong = `gofmt, go vet, golangci-lint를 실제로 실행해 규약을 검사한다. CI/에이전트가
결과를 바로 분기할 수 있도록 모두 통과하면 exit 0, 하나라도 실패하면
exit 1이고 무엇이 왜 실패했는지 stdout에 출력한다.

실행 전 확인(하나라도 어긋나면 도구를 실행하지 않고 바로 FAIL):
  - go.mod가 없으면 에러로 종료 (Go 프로젝트가 아님)
  - .golangci.yml이 없으면 FAIL (해결: boil go init)
  - go, gofmt, golangci-lint가 PATH에 없으면 FAIL

이후 대상 디렉터리에서 gofmt -l ., go vet ./..., golangci-lint run ./...을
실행한다. 실패 종류마다 해결 방법이 다르게 안내된다
(포맷 깨짐: gofmt -w, vet/lint 위반: 코드를 직접 수정).
check는 파일을 수정하지 않는다.`

const checkExample = `  boil go check
  boil go check -p ./services/api`

const doctorLong = `Go 린트 환경을 진단한다. check와 달리 문제가 있어도 exit 0이다 —
CI 게이트가 아니라 사람이 참고할 경고만 출력한다.

진단 항목:
  - Go 툴체인 설치 여부와 버전
  - golangci-lint 설치 여부와 버전 (v2가 아니면 경고)
  - .golangci.yml 존재 여부와 version 필드 (없으면 boil go init 안내)

go.mod가 없는 디렉터리는 에러로 종료한다(exit 1).`

const doctorExample = `  boil go doctor
  boil go doctor -p ./services/api`
