package lint

const lintLong = `@diligentp/ui 사용 규약을 oxlint 설정(.oxlintrc.json)으로 강제한다.

기본으로 차단하는 패키지: antd, @mui/*, @radix-ui/*, styled-components
(--block으로 추가 가능, 반복 사용 가능).`

const initLong = `.oxlintrc.json에 no-restricted-imports 규칙을 병합한다. 파일이 없으면 새로 만든다.

기존 설정과 사용자가 이미 추가해둔 차단 항목은 그대로 두고, 기본 차단
목록(+ --block으로 넘긴 것)에서 빠진 항목만 추가한다. 규칙이 이미
off/warn이면 error로 올린다. 변경사항이 없으면 그 사실만 출력하고
끝낸다(exit 0). 주의: .oxlintrc.json에 주석이 있으면 저장할 때 사라진다.`

const initExample = `  boil lint init
  boil lint init -p ./apps/web --block styled-jsx`

const checkLong = `규약이 적용돼 있는지 검사한다. CI/에이전트가 결과를 바로 분기할 수 있도록
통과하면 exit 0, 하나라도 어긋나면 exit 1이고 무엇이 왜 실패했는지
(규칙 없음/severity 문제/차단 목록 누락/package.json에서 금지 패키지 발견)
사람이 읽을 수 있는 메시지로 stdout에 출력한다.

검사 대상:
  - .oxlintrc.json의 no-restricted-imports 규칙 (존재 + severity=error + 차단 목록 전부 포함)
  - package.json의 dependencies/devDependencies에 금지 패키지가 있는지

참고: 이 명령은 oxlint로 소스 코드를 실제로 검사하지 않는다. 설정 파일과
package.json만 확인한다. oxlint 설치 여부 같은 진단성 정보는
boil lint doctor 참고.

실패했을 때 고치는 방법은 boil lint init 실행.`

const checkExample = `  boil lint check
  boil lint check -p ./apps/web`

const doctorLong = `oxlint 설정이 실제로 동작할 환경인지 진단한다. check와 달리 실패해도
exit 0이다 — CI 게이트가 아니라 사람이 참고할 경고만 출력한다.

현재는 package.json에 oxlint devDependency가 있는지만 본다. 없다고
해서 틀렸다고 단정하지는 않는다(모노레포에서 상위 패키지가 실행할
수도 있음) — 확인해보라는 신호일 뿐이다.`

const doctorExample = `  boil lint doctor
  boil lint doctor -p ./apps/web`
